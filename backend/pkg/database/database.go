package database

import (
	"fmt"
	"inventory-system/internal/models"
	"log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB(dsn string) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}

	// 设置连接池
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	return db, nil
}

func AutoMigrate(db *gorm.DB) {
	err := db.AutoMigrate(
		&models.User{},
		&models.Category{},
		&models.Supplier{},
		&models.Warehouse{},
		&models.Product{},
		&models.Inventory{},
		&models.InventoryTransaction{},
	)
	if err != nil {
		log.Fatal("Migration failed:", err)
	}
}

func CreateDatabase(dsn, dbName string) error {
	// 连接到默认postgres数据库创建新数据库
	defaultDSN := "postgresql://postgres:admin!postgres123@localhost:5432/postgres"
	db, err := gorm.Open(postgres.Open(defaultDSN), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("failed to connect to postgres: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	// 检查数据库是否存在
	var exists bool
	db.Raw("SELECT EXISTS(SELECT datname FROM pg_database WHERE datname = ?)", dbName).Scan(&exists)

	if !exists {
		// 创建数据库
		err = db.Exec(fmt.Sprintf("CREATE DATABASE %s", dbName)).Error
		if err != nil {
			return fmt.Errorf("failed to create database: %w", err)
		}
		log.Printf("Database '%s' created successfully", dbName)
	} else {
		log.Printf("Database '%s' already exists", dbName)
	}

	return nil
}
