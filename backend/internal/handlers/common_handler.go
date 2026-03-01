package handlers

import (
	"inventory-system/internal/models"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type WarehouseHandler struct {
	db *gorm.DB
}

func NewWarehouseHandler(db *gorm.DB) *WarehouseHandler {
	return &WarehouseHandler{db: db}
}

type WarehouseRequest struct {
	Name    string `json:"name" binding:"required"`
	Code    string `json:"code"`
	Address string `json:"address"`
	Manager string `json:"manager"`
	Status  string `json:"status"`
}

// 获取仓库列表
func (h *WarehouseHandler) GetWarehouses(c *gin.Context) {
	var warehouses []models.Warehouse
	err := h.db.Find(&warehouses).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": warehouses,
	})
}

// 创建仓库
func (h *WarehouseHandler) CreateWarehouse(c *gin.Context) {
	var req WarehouseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	warehouse := models.Warehouse{
		Name:    req.Name,
		Code:    req.Code,
		Address: req.Address,
		Manager: req.Manager,
		Status:  req.Status,
	}

	if warehouse.Status == "" {
		warehouse.Status = "active"
	}

	err := h.db.Create(&warehouse).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "创建成功",
		"data":    warehouse,
	})
}

// 更新仓库
func (h *WarehouseHandler) UpdateWarehouse(c *gin.Context) {
	id := c.Param("id")
	var warehouse models.Warehouse
	if err := h.db.First(&warehouse, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "仓库不存在"})
		return
	}

	var req WarehouseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	warehouse.Name = req.Name
	warehouse.Code = req.Code
	warehouse.Address = req.Address
	warehouse.Manager = req.Manager
	warehouse.Status = req.Status

	if warehouse.Status == "" {
		warehouse.Status = "active"
	}

	err := h.db.Save(&warehouse).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "更新成功",
		"data":    warehouse,
	})
}

// 删除仓库
func (h *WarehouseHandler) DeleteWarehouse(c *gin.Context) {
	id := c.Param("id")

	// 检查是否有关联的库存记录
	var count int64
	h.db.Model(&models.Inventory{}).Where("warehouse_id = ?", id).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该仓库存在库存记录，无法删除"})
		return
	}

	err := h.db.Delete(&models.Warehouse{}, id).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "删除成功",
	})
}

type SupplierHandler struct {
	db *gorm.DB
}

func NewSupplierHandler(db *gorm.DB) *SupplierHandler {
	return &SupplierHandler{db: db}
}

type SupplierRequest struct {
	Name          string `json:"name" binding:"required"`
	Code          string `json:"code"`
	ContactPerson string `json:"contact_person"`
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	Address       string `json:"address"`
	Status        string `json:"status"`
}

// 获取供应商列表
func (h *SupplierHandler) GetSuppliers(c *gin.Context) {
	var suppliers []models.Supplier
	err := h.db.Find(&suppliers).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": suppliers,
	})
}

// 创建供应商
func (h *SupplierHandler) CreateSupplier(c *gin.Context) {
	var req SupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	supplier := models.Supplier{
		Name:          req.Name,
		Code:          req.Code,
		ContactPerson: req.ContactPerson,
		Phone:         req.Phone,
		Email:         req.Email,
		Address:       req.Address,
		Status:        req.Status,
	}

	if supplier.Status == "" {
		supplier.Status = "active"
	}

	err := h.db.Create(&supplier).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "创建成功",
		"data":    supplier,
	})
}

// 更新供应商
func (h *SupplierHandler) UpdateSupplier(c *gin.Context) {
	id := c.Param("id")
	var supplier models.Supplier
	if err := h.db.First(&supplier, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "供应商不存在"})
		return
	}

	var req SupplierRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	supplier.Name = req.Name
	supplier.Code = req.Code
	supplier.ContactPerson = req.ContactPerson
	supplier.Phone = req.Phone
	supplier.Email = req.Email
	supplier.Address = req.Address
	supplier.Status = req.Status

	if supplier.Status == "" {
		supplier.Status = "active"
	}

	err := h.db.Save(&supplier).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "更新成功",
		"data":    supplier,
	})
}

// 删除供应商
func (h *SupplierHandler) DeleteSupplier(c *gin.Context) {
	id := c.Param("id")

	// 检查是否有关联的入库记录
	var count int64
	h.db.Model(&models.InventoryTransaction{}).Where("supplier_id = ?", id).Count(&count)
	if count > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "该供应商存在入库记录，无法删除"})
		return
	}

	err := h.db.Delete(&models.Supplier{}, id).Error
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "删除成功",
	})
}
