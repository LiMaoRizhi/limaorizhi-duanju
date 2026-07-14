package main

import (
	"errors"
	"log"
	"os"
	"strconv"

	"duanjuhouduan/config"
	"duanjuhouduan/database"
	"duanjuhouduan/models"
	"duanjuhouduan/services"

	"github.com/shopspring/decimal"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// seedAdmin 创建默认管理员
func seedAdmin() {
	// 管理员密码优先从 ADMIN_PASSWORD 环境变量读取，默认 nihao123（仅开发）
	// 生产环境请务必在 .env 中设置 ADMIN_PASSWORD 为强密码
	adminPassword := os.Getenv("ADMIN_PASSWORD")
	if adminPassword == "" {
		if config.AppConf.GinMode == "release" {
			log.Fatalf("FATAL: ADMIN_PASSWORD not set in production. Set a strong password in .env")
		}
		adminPassword = "nihao123"
	}

	// release 模式拒绝弱密码，防止 admin123 等已知默认值用于生产
	if config.AppConf.GinMode == "release" {
		if err := services.ValidatePasswordComplexity(adminPassword); err != nil {
			log.Fatalf("FATAL: ADMIN_PASSWORD does not meet complexity requirements in production: %v", err)
		}
		if adminPassword == "nihao123" || len(adminPassword) < 12 {
			log.Fatalf("FATAL: ADMIN_PASSWORD too weak for production. Use at least 12 chars with letters and digits.")
		}
	}

	hashed, err := services.HashPassword(adminPassword)
	if err != nil {
		log.Fatalf("Failed to hash admin password: %v", err)
	}

	db := database.DB
	var existing models.Admin
	result := db.Where("username = ?", "admin").First(&existing)

	if errors.Is(result.Error, gorm.ErrRecordNotFound) {
		// 不存在 → 创建
		if err := db.Create(&models.Admin{
			Username: "admin",
			Password: hashed,
			Role:     "admin",
		}).Error; err != nil {
			log.Fatalf("Failed to create admin: %v", err)
		}
		log.Println("Admin user created (username: admin)")
		if adminPassword == "nihao123" {
			log.Println("WARNING: Using default admin password 'nihao123'. Change ADMIN_PASSWORD in .env for production!")
		}
	} else if result.Error != nil {
		// 真实 DB 错误，而非 ErrRecordNotFound
		log.Fatalf("Failed to query admin: %v", result.Error)
	} else {
		// 已存在 → 若密码与当前环境变量不一致，则更新（保证管理员能登录）
		// 同时递增 password_version，使旧 token 失效（与 AdminAuth 中间件的密码版本校验配合）
		if err := bcrypt.CompareHashAndPassword([]byte(existing.Password), []byte(adminPassword)); err != nil {
			if err := db.Model(&existing).Updates(map[string]interface{}{
				"password":         hashed,
				"password_version": existing.PasswordVersion + 1,
			}).Error; err != nil {
				log.Printf("Warning: failed to update admin password: %v", err)
			} else {
				log.Println("Admin password updated to match ADMIN_PASSWORD env var (password_version incremented)")
			}
		}
	}
}

func seedCategories() {
	categories := []models.Category{
		{Name: "都市", SortOrder: 1, Status: 1},
		{Name: "甜宠", SortOrder: 2, Status: 1},
		{Name: "复仇", SortOrder: 3, Status: 1},
		{Name: "穿越", SortOrder: 4, Status: 1},
		{Name: "古装", SortOrder: 5, Status: 1},
		{Name: "悬疑", SortOrder: 6, Status: 1},
		{Name: "喜剧", SortOrder: 7, Status: 1},
	}
	for _, cat := range categories {
		if err := database.DB.Where("name = ?", cat.Name).
			Assign(models.Category{SortOrder: cat.SortOrder, Status: cat.Status, Icon: cat.Icon}).
			FirstOrCreate(&cat).Error; err != nil {
			log.Printf("Warning: failed to seed category %s: %v", cat.Name, err)
		}
	}
	log.Println("Categories seeded")
}

func seedDramas() {
	var categories []models.Category
	database.DB.Find(&categories)

	catMap := make(map[string]int64)
	for _, c := range categories {
		catMap[c.Name] = c.ID
	}

	// Go 不允许对 map 值取地址，需先存入局部变量
	catDushi := catMap["都市"]
	catTianchong := catMap["甜宠"]
	catFuchou := catMap["复仇"]
	catChuanyue := catMap["穿越"]
	catGuzhuang := catMap["古装"]
	catXuanyi := catMap["悬疑"]
	catXiju := catMap["喜剧"]

	dramas := []models.Drama{
		{
			Title:         "重生之都市修仙",
			CoverURL:      "https://picsum.photos/seed/drama1/400/600",
			Description:   "都市青年意外获得修仙传承，从此走上人生巅峰。看他如何在都市中纵横捭阖，成就无上大道。",
			CategoryID:    &catDushi,
			Tags:          "重生,修仙,都市,爽文",
			TotalEpisodes: 20,
			PlayCount:     1280000,
			LikeCount:     89000,
			CollectCount:  45000,
			Status:        1,
			IsFree:        1,
		},
		{
			Title:         "顾少的掌心宠",
			CoverURL:      "https://picsum.photos/seed/drama2/400/600",
			Description:   "她是落魄千金，他是冷酷总裁。一场意外让两人纠缠在一起，从契约婚姻到真心相爱。",
			CategoryID:    &catTianchong,
			Tags:          "甜宠,总裁,契约婚姻",
			TotalEpisodes: 15,
			PlayCount:     890000,
			LikeCount:     67000,
			CollectCount:  32000,
			Status:        1,
			IsFree:        1,
		},
		{
			Title:         "千金归来复仇记",
			CoverURL:      "https://picsum.photos/seed/drama3/400/600",
			Description:   "前世被害惨死，重生归来誓要报仇雪恨。看她如何步步为营，将仇人一一击溃。",
			CategoryID:    &catFuchou,
			Tags:          "重生,复仇,千金,爽文",
			TotalEpisodes: 25,
			PlayCount:     2100000,
			LikeCount:     156000,
			CollectCount:  89000,
			Status:        1,
			IsFree:        1,
		},
		{
			Title:         "穿越古代当王妃",
			CoverURL:      "https://picsum.photos/seed/drama4/400/600",
			Description:   "现代白领意外穿越到古代，成为不受宠的王妃。凭借现代知识，她将如何逆袭？",
			CategoryID:    &catChuanyue,
			Tags:          "穿越,古代,王妃,逆袭",
			TotalEpisodes: 18,
			PlayCount:     670000,
			LikeCount:     45000,
			CollectCount:  21000,
			Status:        1,
			IsFree:        1,
		},
		{
			Title:         "锦绣山河录",
			CoverURL:      "https://picsum.photos/seed/drama5/400/600",
			Description:   "乱世之中，一个弱女子如何凭借智慧与勇气，在朝堂之上翻云覆雨，守护家国天下。",
			CategoryID:    &catGuzhuang,
			Tags:          "古装,权谋,女性,大女主",
			TotalEpisodes: 30,
			PlayCount:     1800000,
			LikeCount:     123000,
			CollectCount:  67000,
			Status:        1,
			IsFree:        1,
		},
		{
			Title:         "午夜诡事录",
			CoverURL:      "https://picsum.photos/seed/drama6/400/600",
			Description:   "每到午夜十二点，诡异的事情接连发生。真相到底是什么？带你揭开层层迷雾。",
			CategoryID:    &catXuanyi,
			Tags:          "悬疑,推理,惊悚",
			TotalEpisodes: 12,
			PlayCount:     560000,
			LikeCount:     34000,
			CollectCount:  18000,
			Status:        1,
			IsFree:        1,
		},
		{
			Title:         "我家大佬太搞笑",
			CoverURL:      "https://picsum.photos/seed/drama7/400/600",
			Description:   "社恐少女遇上沙雕大佬，两人碰撞出无限笑料。笑到停不下来的欢乐短剧。",
			CategoryID:    &catXiju,
			Tags:          "喜剧,搞笑,日常",
			TotalEpisodes: 10,
			PlayCount:     980000,
			LikeCount:     78000,
			CollectCount:  41000,
			Status:        1,
			IsFree:        1,
		},
		{
			Title:         "隐龙在世",
			CoverURL:      "https://picsum.photos/seed/drama8/400/600",
			Description:   "他本是隐世高手，为寻找失踪的妹妹重返都市。掀起一场腥风血雨，揭露惊天阴谋。",
			CategoryID:    &catDushi,
			Tags:          "都市,高手,热血,爽文",
			TotalEpisodes: 22,
			PlayCount:     1500000,
			LikeCount:     102000,
			CollectCount:  56000,
			Status:        1,
			IsFree:        1,
		},
		{
			Title:         "锁爱成瘾: 付费专享",
			CoverURL:      "https://picsum.photos/seed/drama9/400/600",
			Description:   "他是冷酷霸总，她是替身新娘。一场阴谋让两人纠缠不清，真相揭开时谁才是真正的赢家？整剧付费，开通VIP或购买本剧解锁全部集数。",
			CategoryID:    &catTianchong,
			Tags:          "甜宠,付费,霸总,虐恋",
			TotalEpisodes: 16,
			PlayCount:     680000,
			LikeCount:     52000,
			CollectCount:  28000,
			Status:        1,
			IsFree:        0,
			Price:         decimal.NewFromFloat(9.90),
		},
	}

	for i := range dramas {
		if err := database.DB.Where("title = ?", dramas[i].Title).FirstOrCreate(&dramas[i]).Error; err != nil {
			log.Printf("Warning: failed to seed drama %s: %v", dramas[i].Title, err)
			continue
		}

		// 为每个短剧创建集数
		for ep := 1; ep <= dramas[i].TotalEpisodes; ep++ {
			episode := models.Episode{
				DramaID:   dramas[i].ID,
				EpisodeNo: ep,
				Title:     "第" + strconv.Itoa(ep) + "集",
				VideoURL:  "https://test-streams.mux.dev/x36xhzz/x36xhzz.m3u8",
				Duration:  300, // 5分钟
				IsFree:    freeFlag(ep),
			}
			if err := database.DB.Where("drama_id = ? AND episode_no = ?", dramas[i].ID, ep).FirstOrCreate(&episode).Error; err != nil {
				log.Printf("Warning: failed to seed episode %d of %s: %v", ep, dramas[i].Title, err)
			}
		}
	}

	// 给免费短剧设置默认整剧购买价格（用于解锁付费集：前3集免费后续付费的场景）
	// 仅更新 price=0 的记录，不影响已手动设置价格的短剧
	database.DB.Model(&models.Drama{}).
		Where("is_free = 1 AND price = 0").
		Update("price", decimal.NewFromFloat(6.66))

	log.Printf("Seeded %d dramas with episodes", len(dramas))
}

// freeFlag 前 3 集免费，其余付费
func freeFlag(episodeNo int) int8 {
	if episodeNo <= 3 {
		return 1
	}
	return 0
}

// seedTestUser 创建测试用户（App 端登录用，仅开发环境）
// release 模式下拒绝创建测试账号，防止已知密码账号被用于生产环境攻击
func seedTestUser() {
	if config.AppConf.GinMode == "release" {
		log.Println("SKIP: seedTestUser is disabled in release mode (test user with known password is a security risk)")
		return
	}

	email := "test@duanju.com"
	var existing models.User
	if err := database.DB.Where("email = ?", email).First(&existing).Error; err == nil {
		// 已存在，确保密码正确
		if err := bcrypt.CompareHashAndPassword([]byte(existing.Password), []byte("nihao123456")); err != nil {
			if hashed, e := services.HashPassword("nihao123456"); e == nil {
				database.DB.Model(&existing).Update("password", hashed)
				log.Println("Test user password reset to nihao123456")
			}
		}
		return
	}

	hashed, e := services.HashPassword("nihao123456")
	if e != nil {
		log.Printf("Warning: failed to hash test user password: %v", e)
		return
	}
	user := models.User{
		Username: "testuser",
		Email:    &email,
		Password: hashed,
		Nickname: "测试用户",
		Status:   1,
	}
	if err := database.DB.Create(&user).Error; err != nil {
		log.Printf("Warning: failed to create test user: %v", err)
		return
	}
	log.Println("Test user created (email: test@duanju.com, password: nihao123456)")
}

// SeedData 插入测试数据
func SeedData() {
	seedAdmin()
	seedCategories()
	seedVIPPlans()
	seedDramas()
	seedTestUser()
}

func seedVIPPlans() {
	plans := []models.VIPPlan{
		{Name: "月度会员", Description: "全站短剧免费看", Price: decimal.NewFromFloat(9.90), OriginalPrice: decimal.NewFromFloat(19.90), Duration: 1, DurationType: "month", SortOrder: 1, Status: 1},
		{Name: "季度会员", Description: "全站短剧免费看, 超值之选", Price: decimal.NewFromFloat(28.00), OriginalPrice: decimal.NewFromFloat(59.70), Duration: 3, DurationType: "month", SortOrder: 2, Status: 1},
		{Name: "年度会员", Description: "全站短剧免费看, 最划算", Price: decimal.NewFromFloat(98.00), OriginalPrice: decimal.NewFromFloat(118.80), Duration: 1, DurationType: "year", SortOrder: 3, Status: 1},
	}
	for _, p := range plans {
		if err := database.DB.Where("name = ?", p.Name).FirstOrCreate(&p).Error; err != nil {
			log.Printf("Warning: failed to seed VIP plan %s: %v", p.Name, err)
		}
	}
	log.Println("VIP plans seeded")
}
