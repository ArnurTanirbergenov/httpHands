package handler

import (
	_ "httphands/docs"
	"httphands/internal/middleware"
	"httphands/internal/usecase/subscriptionusecase"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Handler struct {
	us *subscriptionusecase.SubscriptionUseCase
}

func NewHandler(us *subscriptionusecase.SubscriptionUseCase) *Handler {
	return &Handler{
		us: us,
	}
}

func (h *Handler) InitRoutes() *gin.Engine {

	router := gin.New()
	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
	router.Use(gin.Recovery())
	router.Use(middleware.RequestLogger())
	api := router.Group("/api")
	{
		v1 := api.Group("/v1")
		{
			subscriptions := v1.Group("/subscriptions")
			{
				subscriptions.POST("/create", h.CreateSubscription)
				subscriptions.GET("/total", h.GetByPeriod)
				subscriptions.PUT("/:id", h.Update)
				subscriptions.DELETE("/:id", h.Delete)
			}
		}

	}
	return router
}
