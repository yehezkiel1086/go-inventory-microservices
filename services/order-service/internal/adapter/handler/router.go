package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/order-service/internal/adapter/config"
)

type Router struct {
	r *gin.Engine
}

func NewRouter(
	conf *config.HTTP,
	jwtConf *config.JWT,
	orderHandler *OrderHandler,
) *Router {
	r := gin.New()

	api := r.Group("/api/v1", AuthMiddleware(jwtConf))

	api.POST("/orders", orderHandler.CreateOrder)
	api.GET("/orders", orderHandler.GetUserOrders)
	api.GET("/orders/:id", orderHandler.GetOrder)
	api.PUT("/orders/:id/cancel", orderHandler.CancelOrder)

	return &Router{r}
}

func (r *Router) Serve(conf *config.HTTP) error {
	return r.r.Run(conf.Host + ":" + conf.Port)
}
