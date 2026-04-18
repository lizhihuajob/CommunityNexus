package router

import (
	"community-nexus/internal/config"
	"community-nexus/internal/handler"
	"community-nexus/internal/middleware"
	"community-nexus/internal/repository"
	"community-nexus/internal/service"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func SetupRouter(cfg *config.Config) *gin.Engine {
	gin.SetMode(cfg.Server.Mode)
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	userRepo := repository.NewUserRepository()
	authService := service.NewAuthService(userRepo, cfg)
	userService := service.NewUserService(userRepo)
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)

	api := r.Group("/api")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
		}

		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			protected.GET("/profile", authHandler.GetProfile)

			protected.GET("/users/check-super-admin", userHandler.CheckSuperAdmin)
			protected.GET("/users/roles", userHandler.GetAllRoles)
			protected.PUT("/users/change-password", userHandler.UpdatePassword)

			admin := protected.Group("/users")
			admin.Use(middleware.RoleMiddleware("admin"))
			{
				admin.GET("", userHandler.GetAllUsers)
				admin.GET("/:id", userHandler.GetUserByID)
				admin.POST("", userHandler.CreateUser)
				admin.PUT("/:id", userHandler.UpdateUser)
				admin.DELETE("/:id", userHandler.DeleteUser)
				admin.PUT("/:id/reset-password", userHandler.ResetPassword)
			}
		}
	}

	return r
}
