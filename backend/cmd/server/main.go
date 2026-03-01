package main

import (
	"inventory-system/internal/handlers"
	"inventory-system/internal/middleware"
	"inventory-system/internal/models"
	"inventory-system/internal/services"
	"inventory-system/pkg/database"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var (
	db  *gorm.DB
	err error
)

func initDB() {
	dsn := "postgresql://postgres:admin!postgres123@localhost:5432/inventory_system?sslmode=disable"

	// 创建数据库
	err = database.CreateDatabase(dsn, "inventory_system")
	if err != nil {
		log.Println("Warning:", err)
	}

	// 连接数据库
	db, err = database.InitDB(dsn)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// 自动迁移
	database.AutoMigrate(db)

	// 初始化默认数据
	initDefaultData()
}

func initDefaultData() {
	// 检查是否已有用户
	var count int64
	db.Model(&models.User{}).Count(&count)
	if count == 0 {
		// 创建默认管理员账号
		hashedPassword := "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy" // admin123
		user := models.User{
			Username:     "admin",
			PasswordHash: hashedPassword,
			Email:        "admin@example.com",
			Role:         "admin",
		}
		db.Create(&user)
		log.Println("Default admin user created: username=admin, password=admin123")
	}

	// 检查是否已有仓库
	db.Model(&models.Warehouse{}).Count(&count)
	if count == 0 {
		warehouse := models.Warehouse{
			Name:    "主仓库",
			Code:    "WH001",
			Address: "默认地址",
			Manager: "管理员",
			Status:  "active",
		}
		db.Create(&warehouse)
		log.Println("Default warehouse created")
	}
}

func main() {
	// 初始化数据库
	initDB()

	// 创建服务
	inventoryService := services.NewInventoryService(db)

	// 创建处理器
	authHandler := handlers.NewAuthHandler(db)
	productHandler := handlers.NewProductHandler(db)
	inventoryHandler := handlers.NewInventoryHandler(inventoryService, db)
	warehouseHandler := handlers.NewWarehouseHandler(db)
	supplierHandler := handlers.NewSupplierHandler(db)

	// 设置路由
	r := gin.Default()

	// 中间件
	r.Use(middleware.CORS())
	r.Use(middleware.Logger())

	// API路由
	api := r.Group("/api/v1")
	{
		// 认证
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
			auth.POST("/register", authHandler.Register)
		}

		// 需要认证的路由
		protected := api.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			// 用户管理（仅管理员）
			users := protected.Group("/users")
			users.Use(middleware.RequireAdmin())
			{
				users.GET("", authHandler.GetUsers)
				users.GET("/:id", authHandler.GetUser)
				users.POST("", authHandler.CreateUser)
				users.PUT("/:id", authHandler.UpdateUser)
				users.PUT("/:id/password", authHandler.UpdateUserPassword)
				users.DELETE("/:id", authHandler.DeleteUser)
			}

			// 商品管理
			products := protected.Group("/products")
			{
				products.GET("", productHandler.GetProducts)           // 所有用户
				products.GET("/:id", productHandler.GetProduct)         // 所有用户
				products.POST("", middleware.RequireAdmin(), productHandler.CreateProduct)    // 管理员
				products.PUT("/:id", middleware.RequireAdmin(), productHandler.UpdateProduct)  // 管理员
				products.DELETE("/:id", middleware.RequireAdmin(), productHandler.DeleteProduct) // 管理员
			}

			// 库存管理
			inventory := protected.Group("/inventory")
			{
				inventory.GET("", inventoryHandler.GetInventory)                    // 所有用户
				inventory.GET("/transactions", inventoryHandler.GetTransactions)    // 所有用户
				inventory.POST("/in", inventoryHandler.StockIn)                     // 所有用户
				inventory.POST("/out", inventoryHandler.StockOut)                   // 所有用户
				inventory.POST("/adjust", middleware.RequireAdmin(), inventoryHandler.AdjustStock)   // 管理员
				inventory.POST("/transfer", middleware.RequireAdmin(), inventoryHandler.TransferStock) // 管理员
			}

			// 仓库管理（仅管理员）
			warehouses := protected.Group("/warehouses")
			warehouses.Use(middleware.RequireAdmin())
			{
				warehouses.GET("", warehouseHandler.GetWarehouses)
				warehouses.POST("", warehouseHandler.CreateWarehouse)
				warehouses.PUT("/:id", warehouseHandler.UpdateWarehouse)
				warehouses.DELETE("/:id", warehouseHandler.DeleteWarehouse)
			}

			// 供应商管理（仅管理员）
			suppliers := protected.Group("/suppliers")
			suppliers.Use(middleware.RequireAdmin())
			{
				suppliers.GET("", supplierHandler.GetSuppliers)
				suppliers.POST("", supplierHandler.CreateSupplier)
				suppliers.PUT("/:id", supplierHandler.UpdateSupplier)
				suppliers.DELETE("/:id", supplierHandler.DeleteSupplier)
			}
		}
	}

	log.Println("🚀 Server starting on :8080")
	log.Println("📝 Default admin: username=admin, password=admin123")
	r.Run(":8080")
}
