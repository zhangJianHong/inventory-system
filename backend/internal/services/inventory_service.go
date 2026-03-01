package services

import (
	"fmt"
	"inventory-system/internal/models"
	"time"

	"gorm.io/gorm"
)

type InventoryService struct {
	db *gorm.DB
}

func NewInventoryService(db *gorm.DB) *InventoryService {
	return &InventoryService{db: db}
}

func generateTransactionNo() string {
	return fmt.Sprintf("TXN%d", time.Now().UnixNano())
}

// 入库
func (s *InventoryService) StockIn(tx *gorm.DB, productID, warehouseID uint, quantity int, referenceNo string, supplierID *uint, remark string, createdBy uint) error {
	var inventory models.Inventory
	err := tx.Where("product_id = ? AND warehouse_id = ?", productID, warehouseID).First(&inventory).Error

	if err == gorm.ErrRecordNotFound {
		inventory = models.Inventory{
			ProductID:   productID,
			WarehouseID: warehouseID,
			Quantity:    0,
		}
	}

	beforeQuantity := inventory.Quantity
	inventory.Quantity += quantity

	if err == gorm.ErrRecordNotFound {
		err = tx.Create(&inventory).Error
	} else {
		err = tx.Save(&inventory).Error
	}

	if err != nil {
		return err
	}

	// 记录流水
	transaction := models.InventoryTransaction{
		TransactionNo:   generateTransactionNo(),
		ProductID:       productID,
		WarehouseID:     warehouseID,
		TransactionType: "in",
		Quantity:        quantity,
		BeforeQuantity:  beforeQuantity,
		AfterQuantity:   inventory.Quantity,
		ReferenceNo:     referenceNo,
		SupplierID:      supplierID,
		Remark:          remark,
		CreatedBy:       createdBy,
	}

	return tx.Create(&transaction).Error
}

// 出库
func (s *InventoryService) StockOut(tx *gorm.DB, productID, warehouseID uint, quantity int, referenceNo, remark string, createdBy uint) error {
	var inventory models.Inventory
	err := tx.Where("product_id = ? AND warehouse_id = ?", productID, warehouseID).First(&inventory).Error

	if err != nil {
		return fmt.Errorf("inventory not found")
	}

	if inventory.Quantity < quantity {
		return fmt.Errorf("insufficient stock")
	}

	beforeQuantity := inventory.Quantity
	inventory.Quantity -= quantity

	err = tx.Save(&inventory).Error
	if err != nil {
		return err
	}

	transaction := models.InventoryTransaction{
		TransactionNo:   generateTransactionNo(),
		ProductID:       productID,
		WarehouseID:     warehouseID,
		TransactionType: "out",
		Quantity:        quantity,
		BeforeQuantity:  beforeQuantity,
		AfterQuantity:   inventory.Quantity,
		ReferenceNo:     referenceNo,
		Remark:          remark,
		CreatedBy:       createdBy,
	}

	return tx.Create(&transaction).Error
}

// 库存调整
func (s *InventoryService) AdjustStock(tx *gorm.DB, productID, warehouseID uint, newQuantity int, remark string, createdBy uint) error {
	var inventory models.Inventory
	err := tx.Where("product_id = ? AND warehouse_id = ?", productID, warehouseID).First(&inventory).Error

	if err == gorm.ErrRecordNotFound {
		inventory = models.Inventory{
			ProductID:   productID,
			WarehouseID: warehouseID,
			Quantity:    0,
		}
	}

	beforeQuantity := inventory.Quantity
	inventory.Quantity = newQuantity

	if err == gorm.ErrRecordNotFound {
		err = tx.Create(&inventory).Error
	} else {
		err = tx.Save(&inventory).Error
	}

	if err != nil {
		return err
	}

	transaction := models.InventoryTransaction{
		TransactionNo:   generateTransactionNo(),
		ProductID:       productID,
		WarehouseID:     warehouseID,
		TransactionType: "adjust",
		Quantity:        newQuantity - beforeQuantity,
		BeforeQuantity:  beforeQuantity,
		AfterQuantity:   inventory.Quantity,
		Remark:          remark,
		CreatedBy:       createdBy,
	}

	return tx.Create(&transaction).Error
}

// 库存调拨
func (s *InventoryService) TransferStock(tx *gorm.DB, productID, fromWarehouseID, toWarehouseID uint, quantity int, remark string, createdBy uint) error {
	// 从源仓库出库
	err := s.StockOut(tx, productID, fromWarehouseID, quantity, "", fmt.Sprintf("调拨到仓库%d", toWarehouseID), createdBy)
	if err != nil {
		return err
	}

	// 入库到目标仓库
	err = s.StockIn(tx, productID, toWarehouseID, quantity, "", nil, fmt.Sprintf("从仓库%d调拨", fromWarehouseID), createdBy)
	if err != nil {
		return err
	}

	return nil
}

// 获取库存列表
func (s *InventoryService) GetInventoryList(warehouseID uint) ([]models.Inventory, error) {
	var inventories []models.Inventory
	query := s.db.Preload("Product").Preload("Warehouse")

	if warehouseID > 0 {
		query = query.Where("warehouse_id = ?", warehouseID)
	}

	err := query.Find(&inventories).Error
	return inventories, err
}

// 获取库存流水
func (s *InventoryService) GetTransactions(productID, warehouseID uint, page, pageSize int) ([]models.InventoryTransaction, int64, error) {
	var transactions []models.InventoryTransaction
	var total int64

	query := s.db.Model(&models.InventoryTransaction{}).Preload("Product").Preload("Warehouse").Preload("Supplier")

	if productID > 0 {
		query = query.Where("product_id = ?", productID)
	}
	if warehouseID > 0 {
		query = query.Where("warehouse_id = ?", warehouseID)
	}

	query.Count(&total)

	err := query.Order("created_at DESC").Limit(pageSize).Offset((page - 1) * pageSize).Find(&transactions).Error
	return transactions, total, err
}
