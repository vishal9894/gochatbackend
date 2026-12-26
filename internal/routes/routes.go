package routes

import (
	"chat-backend/internal/config"
	"chat-backend/internal/handlers"
	"chat-backend/internal/middleware"
	"chat-backend/internal/services"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/mongo"
)

func Setup(cfg *config.Config, db *mongo.Database) *gin.Engine {
	r := gin.New()
	r.Use(gin.Logger())
	r.Use(gin.Recovery())

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{cfg.ClientURL},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	authSvc := services.NewAuthService(cfg)
	authH := handlers.NewAuthHandler(db, authSvc)
	userH := handlers.NewUserHandler(db)
	roomH := handlers.NewRoomHandler(db)
	msgH := handlers.NewMessageHandler(db)
	wsH := handlers.NewWSHandler(db, cfg)

	api := r.Group("/api/v1")
	{
		auth := api.Group("/auth")
		{
			auth.POST("/register", authH.Register)
			auth.POST("/login", authH.Login)
			auth.GET("/me", middleware.Auth(cfg), authH.Me)
			auth.PUT("/public-key", middleware.Auth(cfg), userH.UpdatePublicKey)
		}

		users := api.Group("/users", middleware.Auth(cfg))
		{
			users.GET("", userH.List)
			users.GET("/:id", userH.Get)
		}

		rooms := api.Group("/rooms", middleware.Auth(cfg))
		{
			rooms.POST("", roomH.Create)
			rooms.GET("", roomH.List)
			rooms.GET("/:roomId", roomH.Get)
		}

		messages := api.Group("/rooms/:roomId/messages", middleware.Auth(cfg))
		{
			messages.POST("", msgH.Send)
			messages.GET("", msgH.List)
			messages.DELETE("/:messageId", msgH.Delete)
		}

		api.GET("/ws", wsH.Handle)
	}

	return r
}
