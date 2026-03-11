package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/adapter/config"
	"github.com/yehezkiel1086/go-grpc-inventory-microservices/services/user-service/internal/core/domain"
)

type Router struct {
	r *gin.Engine
}

func NewRouter(
	conf *config.HTTP,
	jwtConf *config.JWT,
	userHandler *UserHandler,
	authHandler *AuthHandler,
	productHandler *ProductHandler,
) *Router {
	r := gin.New()

	pb := r.Group("/api/v1")
	us := pb.Group("/", AuthMiddleware(jwtConf), RoleMiddleware(domain.UserRole, domain.AdminRole))
	ad := pb.Group("/", AuthMiddleware(jwtConf), RoleMiddleware(domain.AdminRole))

	// public routes
	pb.POST("/register", userHandler.RegisterUser)
	pb.POST("/login", authHandler.Login)
	pb.GET("/confirm-email", userHandler.ConfirmEmail)

	// authenticated user routes — read-only product access
	us.GET("/products", productHandler.ListProducts)
	us.GET("/products/:id", productHandler.GetProduct)

	// admin routes
	ad.GET("/users", userHandler.GetUsers)
	ad.POST("/products", productHandler.CreateProduct)
	ad.PUT("/products/:id", productHandler.UpdateProduct)
	ad.DELETE("/products/:id", productHandler.DeleteProduct)

	return &Router{r}
}

func (r *Router) Serve(conf *config.HTTP) error {
	return r.r.Run(conf.Host + ":" + conf.Port)
}
