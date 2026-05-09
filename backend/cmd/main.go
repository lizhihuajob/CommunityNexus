package main

import (
	"log"

	"community-nexus/internal/config"
	"community-nexus/internal/repository"
	"community-nexus/internal/router"
	"community-nexus/internal/service"
	"community-nexus/pkg/database"
	"community-nexus/pkg/jwt"

	"github.com/joho/godotenv"
)

func main() {
	_ = godotenv.Load()

	cfg := config.Load()

	jwt.Init(&cfg.JWT)

	log.Println("正在连接数据库...")
	if err := database.Init(&cfg.Database); err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	defer database.Close()
	log.Println("数据库连接成功")

	userRepo := repository.NewUserRepository()
	if err := service.InitSuperAdmin(userRepo); err != nil {
		log.Printf("超级管理员初始化警告: %v", err)
	}

	r := router.SetupRouter(cfg)

	log.Printf("服务器启动在端口 %s...", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
