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
	communityRepo := repository.NewCommunityRepository()

	authService := service.NewAuthService(userRepo, cfg)
	userService := service.NewUserService(userRepo)

	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	communityHandler := handler.NewCommunityHandler(communityRepo)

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

			owners := protected.Group("/owners")
			{
				owners.GET("", communityHandler.GetAllOwners)
				owners.POST("", communityHandler.CreateOwner)
				owners.PUT("/:id", communityHandler.UpdateOwner)
				owners.DELETE("/:id", communityHandler.DeleteOwner)
			}

			fees := protected.Group("/property-fees")
			{
				fees.GET("", communityHandler.GetAllPropertyFees)
				fees.POST("", communityHandler.CreatePropertyFee)
				fees.PUT("/:id", communityHandler.UpdatePropertyFee)
				fees.DELETE("/:id", communityHandler.DeletePropertyFee)
			}

			repairs := protected.Group("/repairs")
			{
				repairs.GET("", communityHandler.GetAllRepairs)
				repairs.POST("", communityHandler.CreateRepair)
				repairs.PUT("/:id", communityHandler.UpdateRepair)
				repairs.DELETE("/:id", communityHandler.DeleteRepair)
			}

			complaints := protected.Group("/complaints")
			{
				complaints.GET("", communityHandler.GetAllComplaints)
				complaints.POST("", communityHandler.CreateComplaint)
				complaints.PUT("/:id", communityHandler.UpdateComplaint)
				complaints.DELETE("/:id", communityHandler.DeleteComplaint)
			}

			visitors := protected.Group("/visitors")
			{
				visitors.GET("", communityHandler.GetAllVisitors)
				visitors.POST("", communityHandler.CreateVisitor)
				visitors.PUT("/:id", communityHandler.UpdateVisitor)
				visitors.DELETE("/:id", communityHandler.DeleteVisitor)
			}

			parking := protected.Group("/parking-spaces")
			{
				parking.GET("", communityHandler.GetAllParkingSpaces)
				parking.POST("", communityHandler.CreateParkingSpace)
				parking.PUT("/:id", communityHandler.UpdateParkingSpace)
				parking.DELETE("/:id", communityHandler.DeleteParkingSpace)
			}

			notices := protected.Group("/notices")
			{
				notices.GET("", communityHandler.GetAllNotices)
				notices.POST("", communityHandler.CreateNotice)
				notices.PUT("/:id", communityHandler.UpdateNotice)
				notices.DELETE("/:id", communityHandler.DeleteNotice)
			}

			protected.GET("/buildings", communityHandler.GetAllBuildings)
			protected.GET("/houses", communityHandler.GetAllHouses)
		}
	}

	return r
}
