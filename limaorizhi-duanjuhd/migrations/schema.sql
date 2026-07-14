-- 短剧 APP 数据库建表脚本 (PostgreSQL)
-- 使用前先创建数据库: CREATE DATABASE duanju_db;
-- 此脚本与 GORM AutoMigrate 产出保持一致；二者任选其一即可。

-- 启用扩展
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- 1. 分类表 (先创建,被其他表引用)
CREATE TABLE IF NOT EXISTS categories (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    icon VARCHAR(500),
    sort_order INT DEFAULT 0,
    status SMALLINT DEFAULT 1,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 2. 用户表
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    email VARCHAR(100) UNIQUE,                  -- 邮箱登录用，可空
    nickname VARCHAR(50),
    avatar VARCHAR(500),
    phone VARCHAR(20) UNIQUE,
    password VARCHAR(255) NOT NULL,
    gender SMALLINT DEFAULT 0,                  -- 0未知 1男 2女
    status SMALLINT DEFAULT 1,                  -- 0禁用 1正常
    vip_expire_time TIMESTAMP,                  -- VIP到期时间
    diamonds INT DEFAULT 0,                     -- 钻石余额（签到获取，可兑换VIP/解锁短剧）
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 3. 短剧表
CREATE TABLE IF NOT EXISTS dramas (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(100) NOT NULL,                -- 剧名
    cover_url VARCHAR(500),                     -- 封面图
    description TEXT,                           -- 简介
    category_id BIGINT REFERENCES categories(id),
    tags VARCHAR(255),                          -- 标签(逗号分隔)
    total_episodes INT DEFAULT 0,               -- 总集数
    play_count BIGINT DEFAULT 0,                -- 播放量
    like_count BIGINT DEFAULT 0,                -- 点赞数
    collect_count BIGINT DEFAULT 0,             -- 收藏数
    status SMALLINT DEFAULT 0,                  -- 0未发布 1已发布 2下架
    is_free SMALLINT DEFAULT 1,                 -- 0付费 1免费
    price DECIMAL(10,2) DEFAULT 0,              -- 价格
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 4. 集数表
CREATE TABLE IF NOT EXISTS episodes (
    id BIGSERIAL PRIMARY KEY,
    drama_id BIGINT NOT NULL REFERENCES dramas(id) ON DELETE CASCADE,
    episode_no INT NOT NULL,                    -- 集数编号
    title VARCHAR(100),                         -- 本集标题
    video_url VARCHAR(500),                     -- 视频地址
    duration INT,                               -- 时长(秒)
    is_free SMALLINT DEFAULT 1,                 -- 0付费 1免费
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(drama_id, episode_no)
);

-- 5. 用户关注表
CREATE TABLE IF NOT EXISTS user_follows (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    follow_user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, follow_user_id)
);

-- 6. 播放历史表
CREATE TABLE IF NOT EXISTS play_histories (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    drama_id BIGINT NOT NULL REFERENCES dramas(id) ON DELETE CASCADE,
    episode_id BIGINT NOT NULL REFERENCES episodes(id) ON DELETE CASCADE,
    play_position BIGINT DEFAULT 0,             -- 播放位置(毫秒)
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 7. 管理员表
CREATE TABLE IF NOT EXISTS admins (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(50) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    password_version INTEGER DEFAULT 0,
    role VARCHAR(20) DEFAULT 'admin',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 8. 用户点赞表
CREATE TABLE IF NOT EXISTS user_likes (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    drama_id BIGINT NOT NULL REFERENCES dramas(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, drama_id)
);

-- 9. 用户收藏表
CREATE TABLE IF NOT EXISTS user_collects (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    drama_id BIGINT NOT NULL REFERENCES dramas(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, drama_id)
);

-- 10. 媒体文件表
CREATE TABLE IF NOT EXISTS medias (
    id BIGSERIAL PRIMARY KEY,
    filename VARCHAR(255) NOT NULL,             -- 存储文件名
    original_name VARCHAR(255),                 -- 原始文件名
    url VARCHAR(500) NOT NULL,                  -- 访问URL
    type VARCHAR(10) NOT NULL,                  -- image / video
    size BIGINT NOT NULL,                       -- 文件大小(字节)
    mime_type VARCHAR(100),                     -- MIME类型
    sub_dir VARCHAR(50),                        -- 子目录 covers/videos
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 11. 用户申诉表
CREATE TABLE IF NOT EXISTS appeals (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    type VARCHAR(20) NOT NULL,                    -- ban/account/other
    content TEXT NOT NULL,                        -- 申诉内容
    contact VARCHAR(100) NOT NULL,                -- 联系方式
    status SMALLINT DEFAULT 0,                    -- 0待处理 1已通过 2已拒绝
    reply TEXT,                                   -- 管理员回复
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 微信 openid 列（微信手机号登录用）
ALTER TABLE users ADD COLUMN IF NOT EXISTS openid VARCHAR(64);
CREATE INDEX IF NOT EXISTS idx_users_openid ON users(openid);

-- 索引
CREATE INDEX IF NOT EXISTS idx_dramas_category ON dramas(category_id);
CREATE INDEX IF NOT EXISTS idx_dramas_status ON dramas(status);
CREATE INDEX IF NOT EXISTS idx_episodes_drama ON episodes(drama_id);
CREATE INDEX IF NOT EXISTS idx_play_histories_user ON play_histories(user_id);
CREATE INDEX IF NOT EXISTS idx_user_follows_user ON user_follows(user_id);
CREATE INDEX IF NOT EXISTS idx_medias_type ON medias(type);
CREATE INDEX IF NOT EXISTS idx_appeals_status ON appeals(status);
CREATE INDEX IF NOT EXISTS idx_appeals_user ON appeals(user_id);

-- 12. VIP套餐表
CREATE TABLE IF NOT EXISTS vip_plans (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,                    -- 套餐名称
    description VARCHAR(255),                    -- 套餐描述
    price DECIMAL(10,2) NOT NULL,                -- 价格(元)
    original_price DECIMAL(10,2),                -- 原价(划线展示)
    duration INT NOT NULL,                       -- 时长数值
    duration_type VARCHAR(10) NOT NULL,          -- day/month/year
    sort_order INT DEFAULT 0,                    -- 排序
    status SMALLINT DEFAULT 1,                   -- 0下架 1上架
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 13. 订单表
CREATE TABLE IF NOT EXISTS orders (
    order_no VARCHAR(64) PRIMARY KEY,            -- 订单号(唯一)
    user_id BIGINT NOT NULL,                     -- 用户ID
    subject_type VARCHAR(20) NOT NULL,           -- vip / drama
    subject_id BIGINT,                           -- VIPPlan.ID 或 Drama.ID
    subject_name VARCHAR(100),                   -- 商品名称快照
    amount DECIMAL(10,2) NOT NULL,               -- 支付金额(元)
    pay_method VARCHAR(20) DEFAULT 'alipay',     -- 支付方式
    status SMALLINT DEFAULT 0,                   -- 0待支付 1已支付 2已关闭 3已退款
    alipay_trade_no VARCHAR(64),                 -- 支付宝交易号
    paid_at TIMESTAMP,                           -- 支付时间
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 14. 用户解锁记录表
CREATE TABLE IF NOT EXISTS user_unlocks (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,                     -- 用户ID
    drama_id BIGINT NOT NULL,                    -- 短剧ID
    unlock_type VARCHAR(20) NOT NULL,            -- vip / drama
    order_no VARCHAR(64),                        -- 关联订单号
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, drama_id)
);

-- 额外索引
CREATE INDEX IF NOT EXISTS idx_orders_user ON orders(user_id);
CREATE INDEX IF NOT EXISTS idx_orders_status ON orders(status);
CREATE INDEX IF NOT EXISTS idx_orders_subject ON orders(subject_type, subject_id);
CREATE INDEX IF NOT EXISTS idx_user_unlocks_user ON user_unlocks(user_id);

-- 15. 用户签到记录表
CREATE TABLE IF NOT EXISTS check_ins (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,                        -- 用户ID
    sign_date VARCHAR(10) NOT NULL,               -- 签到日期 YYYY-MM-DD
    continuous INT DEFAULT 1,                      -- 连续签到天数
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE(user_id, sign_date)                     -- 每用户每天仅一条
);

CREATE INDEX IF NOT EXISTS idx_check_ins_user ON check_ins(user_id);

-- 16. 钻石变动记录表
CREATE TABLE IF NOT EXISTS diamond_transactions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    amount INT NOT NULL,                         -- 正=获取，负=消费
    type VARCHAR(20) NOT NULL,                   -- checkin/vip/drama/admin
    remark VARCHAR(100),                          -- 变动说明
    ref_id BIGINT,                                -- 关联ID（签到记录ID/VIPPlan.ID/Drama.ID）
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_diamond_transactions_user ON diamond_transactions(user_id);
CREATE INDEX IF NOT EXISTS idx_diamond_transactions_type ON diamond_transactions(type);

-- 统计查询优化索引（解决 Dashboard 慢 SQL 问题）
CREATE INDEX IF NOT EXISTS idx_users_created_at ON users(created_at);
CREATE INDEX IF NOT EXISTS idx_users_vip_expire ON users(vip_expire_time);
CREATE INDEX IF NOT EXISTS idx_users_status ON users(status);
CREATE INDEX IF NOT EXISTS idx_orders_paid_at ON orders(paid_at);
CREATE INDEX IF NOT EXISTS idx_orders_created_at ON orders(created_at);
CREATE INDEX IF NOT EXISTS idx_check_ins_sign_date ON check_ins(sign_date);
CREATE INDEX IF NOT EXISTS idx_diamond_transactions_created_at ON diamond_transactions(created_at);
CREATE INDEX IF NOT EXISTS idx_episodes_created_at ON episodes(created_at);
CREATE INDEX IF NOT EXISTS idx_dramas_created_at ON dramas(created_at);
CREATE INDEX IF NOT EXISTS idx_dramas_status_created ON dramas(status, created_at);
CREATE INDEX IF NOT EXISTS idx_appeals_created_at ON appeals(created_at);
CREATE INDEX IF NOT EXISTS idx_orders_status_paid_at ON orders(status, paid_at);

-- 插入默认VIP套餐
INSERT INTO vip_plans (name, description, price, original_price, duration, duration_type, sort_order, status) VALUES
('月度会员', '全站短剧免费看', 9.90, 19.90, 1, 'month', 1, 1),
('季度会员', '全站短剧免费看, 超值之选', 28.00, 59.70, 3, 'month', 2, 1),
('年度会员', '全站短剧免费看, 最划算', 98.00, 118.80, 1, 'year', 3, 1)
ON CONFLICT DO NOTHING;

-- 默认管理员请通过命令初始化（含 bcrypt 动态哈希，避免硬编码不匹配）:
--   ./duanju --migrate   或   ./duanju --seed
-- debug 模式默认账号 admin/nihao123 仅供本地调试，生产环境务必通过 ADMIN_PASSWORD 环境变量覆盖。

-- 插入默认分类
INSERT INTO categories (name, sort_order, status) VALUES
('都市', 1, 1),
('甜宠', 2, 1),
('复仇', 3, 1),
('穿越', 4, 1),
('古装', 5, 1),
('悬疑', 6, 1),
('喜剧', 7, 1)
ON CONFLICT DO NOTHING;
