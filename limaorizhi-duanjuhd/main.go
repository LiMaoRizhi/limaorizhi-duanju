package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"duanjuhouduan/config"
	"duanjuhouduan/database"
	"duanjuhouduan/middleware"
	"duanjuhouduan/models"
	"duanjuhouduan/routes"
	"duanjuhouduan/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	config.Load()

	// 设置 Gin 模式
	gin.SetMode(config.AppConf.GinMode)

	// 创建上传目录
	ensureUploadDirs()

	// 解析命令行参数（需在 database.Init 之前，避免无谓的 DB 连接）
	migrateFlag := flag.Bool("migrate", false, "Auto migrate database tables")
	seedFlag := flag.Bool("seed", false, "Seed test data")
	flag.Parse()

	// 初始化限流器（依赖 config，需在 config.Load 之后）
	middleware.InitLimiters()

	// 初始化数据库
	database.Init()

	if *migrateFlag {
		AutoMigrate()
		log.Println("Database migration completed. Run without flags to start server.")
		return
	}

	// 启动时自动迁移：GORM AutoMigrate 是幂等的，仅创建缺失的表/列，不删不改
	// 避免因遗漏 --migrate 导致表缺失、API 500 错误
	AutoMigrate()

	if *seedFlag {
		SeedData()
		log.Println("Test data seeded")
		return
	}

	// 设置路由
	r := routes.Setup()

	// 使用 http.Server 支持优雅停机
	srv := &http.Server{
		Addr:    ":" + config.AppConf.ServerPort,
		Handler: r,
	}

	// 启动服务（非阻塞）
	go func() {
		log.Printf("Server starting on port %s...", config.AppConf.ServerPort)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down server...")

	// 给正在处理的请求 10 秒优雅退出
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server forced to shutdown: %v", err)
	}
	// 停止限流器后台 goroutine，避免泄漏
	middleware.StopLimiters()

	// 关闭数据库连接
	if sqlDB, err := database.DB.DB(); err == nil {
		_ = sqlDB.Close()
	}
	log.Println("Server exited")
}

// AutoMigrate 自动迁移表结构
func AutoMigrate() {
	db := database.DB
	if err := db.AutoMigrate(
		&models.Category{},
		&models.User{},
		&models.Drama{},
		&models.Episode{},
		&models.UserFollow{},
		&models.PlayHistory{},
		&models.Admin{},
		&models.UserLike{},
		&models.UserCollect{},
		&models.Media{},
		&models.Appeal{},
		&models.VIPPlan{},
		&models.Order{},
		&models.UserUnlock{},
		&models.CheckIn{},
		&models.DiamondTransaction{},
		&models.SystemConfig{},
	); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}

	// 创建默认管理员
	seedAdmin()
	seedCategories()
	seedVIPPlans()

	// 从数据库加载系统配置（覆盖 .env 默认值）
	(&services.SystemConfigService{}).ReloadIntoAppConf()
}

// ensureUploadDirs 创建上传所需的目录
func ensureUploadDirs() {
	dirs := []string{
		config.AppConf.UploadDir,
		filepath.Join(config.AppConf.UploadDir, "covers"),
		filepath.Join(config.AppConf.UploadDir, "videos"),
		filepath.Join(config.AppConf.UploadDir, "avatars"),
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0755); err != nil {
			log.Printf("Failed to create upload dir %s: %v", d, err)
		} else {
			log.Printf("Upload dir ready: %s", d)
		}
	}
}
