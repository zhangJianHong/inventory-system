package models

import "time"

type User struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Username     string    `json:"username" gorm:"uniqueIndex;size:50;not null"`
	PasswordHash string    `json:"-" gorm:"size:255;not null"`
	Email        string    `json:"email" gorm:"size:100"`
	Role         string    `json:"role" gorm:"size:20;default:user"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type Category struct {
	ID          uint       `json:"id" gorm:"primaryKey"`
	Name        string     `json:"name" gorm:"size:100;not null"`
	Code        string     `json:"code" gorm:"uniqueIndex;size:50"`
	Description string     `json:"description" gorm:"type:text"`
	ParentID    *uint      `json:"parent_id"`
	Parent      *Category  `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
	Children    []Category `json:"children,omitempty" gorm:"foreignKey:ParentID"`
	CreatedAt   time.Time  `json:"created_at"`
}

type Supplier struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	Name          string    `json:"name" gorm:"size:100;not null"`
	Code          string    `json:"code" gorm:"uniqueIndex;size:50"`
	ContactPerson string    `json:"contact_person" gorm:"size:50"`
	Phone         string    `json:"phone" gorm:"size:20"`
	Email         string    `json:"email" gorm:"size:100"`
	Address       string    `json:"address" gorm:"type:text"`
	Status        string    `json:"status" gorm:"size:20;default:active"`
	CreatedAt     time.Time `json:"created_at"`
}

type Warehouse struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"size:100;not null"`
	Code      string    `json:"code" gorm:"uniqueIndex;size:50"`
	Address   string    `json:"address" gorm:"type:text"`
	Manager   string    `json:"manager" gorm:"size:50"`
	Status    string    `json:"status" gorm:"size:20;default:active"`
	CreatedAt time.Time `json:"created_at"`
}

type Product struct {
	ID            uint      `json:"id" gorm:"primaryKey"`
	SKU           string    `json:"sku" gorm:"uniqueIndex;size:50;not null"`
	Name          string    `json:"name" gorm:"size:200;not null"`
	CategoryID    *uint     `json:"category_id"`
	Category      *Category `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
	Unit          string    `json:"unit" gorm:"size:20;not null"`
	Specification string    `json:"specification" gorm:"type:text"`
	PurchasePrice float64   `json:"purchase_price" gorm:"type:decimal(10,2)"`
	SalePrice     float64   `json:"sale_price" gorm:"type:decimal(10,2)"`
	MinStock      int       `json:"min_stock" gorm:"default:0"`
	MaxStock      *int      `json:"max_stock"`
	Status        string    `json:"status" gorm:"size:20;default:active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Inventory struct {
	ID             uint       `json:"id" gorm:"primaryKey"`
	ProductID      uint       `json:"product_id" gorm:"not null"`
	Product        *Product   `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	WarehouseID    uint       `json:"warehouse_id" gorm:"not null"`
	Warehouse      *Warehouse `json:"warehouse,omitempty" gorm:"foreignKey:WarehouseID"`
	Quantity       int        `json:"quantity" gorm:"default:0"`
	LockedQuantity int        `json:"locked_quantity" gorm:"default:0"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type InventoryTransaction struct {
	ID              uint      `json:"id" gorm:"primaryKey"`
	TransactionNo   string    `json:"transaction_no" gorm:"uniqueIndex;size:50;not null"`
	ProductID       uint      `json:"product_id" gorm:"not null"`
	Product         *Product  `json:"product,omitempty" gorm:"foreignKey:ProductID"`
	WarehouseID     uint      `json:"warehouse_id" gorm:"not null"`
	Warehouse       *Warehouse `json:"warehouse,omitempty" gorm:"foreignKey:WarehouseID"`
	TransactionType string    `json:"transaction_type" gorm:"size:20;not null"`
	Quantity        int       `json:"quantity" gorm:"not null"`
	BeforeQuantity  int       `json:"before_quantity" gorm:"not null"`
	AfterQuantity   int       `json:"after_quantity" gorm:"not null"`
	ReferenceNo     string    `json:"reference_no" gorm:"size:50"`
	SupplierID      *uint     `json:"supplier_id"`
	Supplier        *Supplier `json:"supplier,omitempty" gorm:"foreignKey:SupplierID"`
	Remark          string    `json:"remark" gorm:"type:text"`
	CreatedBy       uint      `json:"created_by"`
	User            *User     `json:"user,omitempty" gorm:"foreignKey:CreatedBy"`
	CreatedAt       time.Time `json:"created_at"`
}
