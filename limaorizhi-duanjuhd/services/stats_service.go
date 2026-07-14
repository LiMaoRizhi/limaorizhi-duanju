package services

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"duanjuhouduan/config"
	"duanjuhouduan/database"
	"duanjuhouduan/dto"
	"duanjuhouduan/models"

	"github.com/shopspring/decimal"
)

// StatsService 统计服务
type StatsService struct{}

var statsService = &StatsService{}

func GetStatsService() *StatsService {
	return statsService
}

// statsCacheKey Redis 缓存 key
const statsCacheKey = "stats:dashboard"

// statsCacheTTL 缓存有效期
const statsCacheTTL = 30 * time.Second

// GetStats 获取全量统计数据
// 优先从 Redis 缓存读取（30秒TTL），缓存未命中时执行并行查询并写入缓存。
// Redis 不可用时自动回退为直接查询。
func (s *StatsService) GetStats() (*dto.StatsDTO, error) {
	// 1. 尝试从 Redis 缓存读取
	if database.RDB != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		cached, err := database.RDB.Get(ctx, statsCacheKey).Bytes()
		cancel()
		if err == nil && len(cached) > 0 {
			var stats dto.StatsDTO
			if json.Unmarshal(cached, &stats) == nil {
				return &stats, nil
			}
		}
		// Redis 出错或 JSON 解析失败，回退到直接查询
	}

	// 2. 缓存未命中，执行实际查询
	stats, err := s.queryStats()
	if err != nil {
		return nil, err
	}

	// 3. 异步写入缓存（不阻塞响应）
	if database.RDB != nil {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()
			if data, err := json.Marshal(stats); err == nil {
				database.RDB.Set(ctx, statsCacheKey, data, statsCacheTTL)
			}
		}()
	}

	return stats, nil
}

// queryStats 执行全量统计查询
// 使用 goroutine 并行查询，将 17 个串行查询优化为并行执行
func (s *StatsService) queryStats() (*dto.StatsDTO, error) {
	var stats dto.StatsDTO

	// 预计算时区相关时间（不需要查库）
	loc, err := time.LoadLocation(config.AppConf.DBTimezone)
	if err != nil {
		log.Printf("WARNING: failed to load timezone %s, falling back to Local: %v", config.AppConf.DBTimezone, err)
		loc = time.Local
	}
	today := time.Now().In(loc)
	todayStart := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, loc)
	weekday := int(today.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	weekStart := todayStart.AddDate(0, 0, -(weekday - 1))

	var wg sync.WaitGroup
	var firstErr error
	var mu sync.Mutex

	// countAndAssign：并行查询并将结果写入指定目标
	countAndAssign := func(model interface{}, target *int64, conds ...interface{}) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var count int64
			tx := database.DB.Model(model)
			for i := 0; i < len(conds); i += 2 {
				tx = tx.Where(conds[i].(string), conds[i+1])
			}
			if err := tx.Count(&count).Error; err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
				return
			}
			mu.Lock()
			*target = count
			mu.Unlock()
		}()
	}

	// 第 1 组：并行查询所有 Count
	countAndAssign(&models.User{}, &stats.UserCount)
	countAndAssign(&models.Drama{}, &stats.DramaCount)
	countAndAssign(&models.Category{}, &stats.CategoryCount)
	countAndAssign(&models.Episode{}, &stats.EpisodeCount)
	countAndAssign(&models.Media{}, &stats.MediaCount)
	countAndAssign(&models.Appeal{}, &stats.AppealCount)
	countAndAssign(&models.Appeal{}, &stats.PendingAppeal, "status = ?", 0)
	countAndAssign(&models.Drama{}, &stats.PublishedDrama, "status = ?", 1)
	countAndAssign(&models.User{}, &stats.NewUserToday, "created_at >= ?", todayStart)
	countAndAssign(&models.User{}, &stats.NewUserThisWeek, "created_at >= ?", weekStart)
	countAndAssign(&models.User{}, &stats.VipUserCount, "vip_expire_time > ?", time.Now())
	countAndAssign(&models.Order{}, &stats.OrderCount)
	countAndAssign(&models.Order{}, &stats.PaidOrderCount, "status = ?", 1)

	// 第 2 组：并行查询 3 个 SUM
	querySum := func(selectExpr string, target *int64) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			var sum int64
			if err := database.DB.Model(&models.Drama{}).Select(selectExpr).Scan(&sum).Error; err != nil {
				mu.Lock()
				if firstErr == nil {
					firstErr = err
				}
				mu.Unlock()
				return
			}
			mu.Lock()
			*target = sum
			mu.Unlock()
		}()
	}
	// PostgreSQL SUM(bigint) 返回 numeric 类型，pgx 驱动无法直接 Scan 到 int64，需 ::bigint 强转
	querySum("COALESCE(SUM(play_count), 0)::bigint", &stats.TotalPlayCount)
	querySum("COALESCE(SUM(like_count), 0)::bigint", &stats.TotalLikeCount)
	querySum("COALESCE(SUM(collect_count), 0)::bigint", &stats.TotalCollectCount)

	// 第 3 组：查询总收入（已支付订单金额之和）
	wg.Add(1)
	go func() {
		defer wg.Done()
		var revenue decimal.Decimal
		if err := database.DB.Model(&models.Order{}).
			Where("status = ?", 1).
			Select("COALESCE(SUM(amount), 0)").
			Scan(&revenue).Error; err != nil {
			mu.Lock()
			if firstErr == nil {
				firstErr = err
			}
			mu.Unlock()
			return
		}
		mu.Lock()
		stats.TotalRevenue = revenue.String()
		mu.Unlock()
	}()

	wg.Wait()

	if firstErr != nil {
		return nil, fmt.Errorf("统计查询失败: %w", firstErr)
	}

	return &stats, nil
}

// GetUserDetail 获取用户详情（含活动统计）
func (s *StatsService) GetUserDetail(userID int64) (*models.User, *dto.UserDetailDTO, error) {
	var user models.User
	err := database.DB.First(&user, userID).Error
	if err != nil {
		return nil, nil, err
	}

	detail := &dto.UserDetailDTO{}

	// 各维度计数，全部检查 error
	if err := database.DB.Model(&models.UserLike{}).Where("user_id = ?", userID).Count(&detail.LikeCount).Error; err != nil {
		return nil, nil, fmt.Errorf("统计点赞数失败: %w", err)
	}
	if err := database.DB.Model(&models.UserCollect{}).Where("user_id = ?", userID).Count(&detail.CollectCount).Error; err != nil {
		return nil, nil, fmt.Errorf("统计收藏数失败: %w", err)
	}
	if err := database.DB.Model(&models.PlayHistory{}).Where("user_id = ?", userID).Count(&detail.HistoryCount).Error; err != nil {
		return nil, nil, fmt.Errorf("统计播放历史失败: %w", err)
	}
	if err := database.DB.Model(&models.UserFollow{}).Where("user_id = ?", userID).Count(&detail.FollowCount).Error; err != nil {
		return nil, nil, fmt.Errorf("统计关注数失败: %w", err)
	}
	if err := database.DB.Model(&models.UserFollow{}).Where("follow_user_id = ?", userID).Count(&detail.FansCount).Error; err != nil {
		return nil, nil, fmt.Errorf("统计粉丝数失败: %w", err)
	}
	if err := database.DB.Model(&models.Appeal{}).Where("user_id = ?", userID).Count(&detail.AppealCount).Error; err != nil {
		return nil, nil, fmt.Errorf("统计申诉数失败: %w", err)
	}

	return &user, detail, nil
}
