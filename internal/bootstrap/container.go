package bootstrap

import (
	"goAuth/internal/delivery/http/handler"
	"goAuth/internal/domain/repository"
	"goAuth/internal/domain/service"
	"goAuth/internal/infrastructure/cache"
)

type Container struct {
	PermissionCache *cache.PermissionCache

	AuthService       *service.AuthService
	PermissionHandler *handler.PermissionHandler
	RoleHandler       *handler.RoleHandler

	AuthHandler *handler.AuthHandler
	UserHandler *handler.UserHandler

	CategoryHandler *handler.CategoryHandler
	ProductHandler  *handler.ProductHandler
	VariantHandler  *handler.VariantHandler
	OrderHandler    *handler.OrderHandler
}

func NewContainer(permCache *cache.PermissionCache) *Container {
	// repos
	userRepo := repository.NewUserRepository()
	categoryRepo := repository.NewCategoryRepository()
	productRepo := repository.NewProductRepository()
	variantRepo := repository.NewVariantRepository()
	orderRepo := repository.NewOrderRepository()
	permissionRepo := repository.NewPermissionRepository()
	authRepo := repository.NewAuthRepository()
	roleRepo := repository.NewRoleRepository()

	// services
	authService := service.NewAuthService(userRepo, authRepo, roleRepo, permissionRepo)
	categoryService := service.NewCategoryService(categoryRepo)
	productService := service.NewProductService(productRepo, categoryRepo)
	variantService := service.NewVariantService(variantRepo, productRepo)
	orderService := service.NewOrderService(orderRepo, variantRepo)
	permissionService := service.NewPermissionService(permissionRepo)
	roleService := service.NewRoleService(roleRepo)
	return &Container{
		PermissionCache: permCache,

		AuthService:       authService,
		PermissionHandler: handler.NewPermissionHandler(permissionService),
		RoleHandler:       handler.NewRoleHandler(roleService),

		AuthHandler: handler.NewAuthHandler(authService),
		UserHandler: handler.NewUserHandler(),

		CategoryHandler: handler.NewCategoryHandler(categoryService),
		ProductHandler:  handler.NewProductHandler(productService),
		VariantHandler:  handler.NewVariantHandler(variantService),
		OrderHandler:    handler.NewOrderHandler(orderService),
	}
}
