package handlers

import (
	"inventory-system/internal/services"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type InventoryHandler struct {
	service *services.InventoryService
	db      *gorm.DB
}

func NewInventoryHandler(service *services.InventoryService, db *gorm.DB) *InventoryHandler {
	return &InventoryHandler{
		service: service,
		db:      db,
	}
}

type StockInRequest struct {
	ProductID   uint    `json:"product_id" binding:"required"`
	WarehouseID uint    `json:"warehouse_id" binding:"required"`
	Quantity    int     `json:"quantity" binding:"required,min=1"`
	ReferenceNo string  `json:"reference_no"`
	SupplierID  *uint   `json:"supplier_id"`
	Remark      string  `json:"remark"`
}

type StockOutRequest struct {
	ProductID   uint   `json:"product_id" binding:"required"`
	WarehouseID uint   `json:"warehouse_id" binding:"required"`
	Quantity    int    `json:"quantity" binding:"required,min=1"`
	ReferenceNo string `json:"reference_no"`
	Remark      string `json:"remark"`
}

type AdjustStockRequest struct {
	ProductID   uint   `json:"product_id" binding:"required"`
	WarehouseID uint   `json:"warehouse_id" binding:"required"`
	Quantity    int    `json:"quantity" binding:"required"`
	Remark      string `json:"remark"`
}

type TransferStockRequest struct {
	ProductID       uint `json:"product_id" binding:"required"`
	FromWarehouseID uint `json:"from_warehouse_id" binding:"required"`
	ToWarehouseID   uint `json:"to_warehouse_id" binding:"required"`
	Quantity        int  `json:"quantity" binding:"required,min=1"`
	Remark          string `json:"remark"`
}

// 获取库存列表
func (h *InventoryHandler) GetInventory(c *gin.Context) {
	warehouseID, _ := strconv.ParseUint(c.Query("warehouse_id"), 10, 32)

	inventories, err := h.service.GetInventoryList(uint(warehouseID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": inventories,
	})
}

// 获取库存流水
func (h *InventoryHandler) GetTransactions(c *gin.Context) {
	productID, _ := strconv.ParseUint(c.Query("product_id"), 10, 32)
	warehouseID, _ := strconv.ParseUint(c.Query("warehouse_id"), 10, 32)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	transactions, total, err := h.service.GetTransactions(uint(productID), uint(warehouseID), page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code": 0,
		"data": gin.H{
			"list":      transactions,
			"total":     total,
			"page":      page,
			"page_size": pageSize,
		},
	})
}

// 入库
func (h *InventoryHandler) StockIn(c *gin.Context) {
	var req StockInRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 从上下文获取用户ID
	userID := c.GetUint("user_id")

	err := h.service.StockIn(h.db, req.ProductID, req.WarehouseID, req.Quantity, req.ReferenceNo, req.SupplierID, req.Remark, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "入库成功",
	})
}

// 出库
func (h *InventoryHandler) StockOut(c *gin.Context) {
	var req StockOutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("user_id")

	err := h.service.StockOut(h.db, req.ProductID, req.WarehouseID, req.Quantity, req.ReferenceNo, req.Remark, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "出库成功",
	})
}

// 库存调整
func (h *InventoryHandler) AdjustStock(c *gin.Context) {
	var req AdjustStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("user_id")

	err := h.service.AdjustStock(h.db, req.ProductID, req.WarehouseID, req.Quantity, req.Remark, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "调整成功",
	})
}

// 库存调拨
func (h *InventoryHandler) TransferStock(c *gin.Context) {
	var req TransferStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID := c.GetUint("user_id")

	err := h.service.TransferStock(h.db, req.ProductID, req.FromWarehouseID, req.ToWarehouseID, req.Quantity, req.Remark, userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":    0,
		"message": "调拨成功",
	})
}
