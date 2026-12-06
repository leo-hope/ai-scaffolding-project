// Package repo contains GORM/MySQL repository implementations.
package repo

import (
	"context"
	"errors"
	"time"

	orderdomain "github.com/your-org/ai-scaffolding-project/internal/domain/order"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GormOrderRepository persists module-A orders in MySQL through GORM.
// It implements the domain-owned Repository port without exposing GORM to callers.
type GormOrderRepository struct {
	db *gorm.DB
}

var _ orderdomain.Repository = (*GormOrderRepository)(nil)

func NewGormOrderRepository(db *gorm.DB) *GormOrderRepository {
	return &GormOrderRepository{db: db}
}

// AutoMigrateOrder creates or updates the orders and order_items tables used by this repository.
// Call it only in environments where automatic schema changes are permitted.
func AutoMigrateOrder(db *gorm.DB) error {
	return db.AutoMigrate(&orderRecord{}, &orderItemRecord{})
}

// Save creates a new order or updates mutable fields when the ID already exists.
func (r *GormOrderRepository) Save(ctx context.Context, order orderdomain.Order) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "id"}},
			DoUpdates: clause.AssignmentColumns([]string{"user_id", "title", "shop_id", "total_amount", "status", "updated_at"}),
		}).Create(orderRecordFromDomain(order)).Error; err != nil {
			return err
		}
		if err := tx.Where("order_id = ?", order.ID).Delete(&orderItemRecord{}).Error; err != nil {
			return err
		}
		if len(order.Items) == 0 {
			return nil
		}
		return tx.Create(orderItemRecordsFromDomain(order.ID, order.Items)).Error
	})
}

func (r *GormOrderRepository) FindByID(ctx context.Context, id string) (orderdomain.Order, error) {
	var record orderRecord
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return orderdomain.Order{}, orderdomain.ErrOrderNotFound
	}
	if err != nil {
		return orderdomain.Order{}, err
	}
	items, err := r.findItems(ctx, []string{id})
	if err != nil {
		return orderdomain.Order{}, err
	}
	return record.toDomain(items[id]), nil
}

func (r *GormOrderRepository) List(ctx context.Context, query orderdomain.PageQuery) (orderdomain.Page, error) {
	db := r.db.WithContext(ctx).Model(&orderRecord{})
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return orderdomain.Page{}, err
	}

	var records []orderRecord
	offset := (query.Page - 1) * query.PageSize
	if err := db.Order("created_at DESC").Order("id DESC").Offset(offset).Limit(query.PageSize).Find(&records).Error; err != nil {
		return orderdomain.Page{}, err
	}
	ids := make([]string, 0, len(records))
	for _, record := range records {
		ids = append(ids, record.ID)
	}
	itemsByOrderID, err := r.findItems(ctx, ids)
	if err != nil {
		return orderdomain.Page{}, err
	}
	items := make([]orderdomain.Order, 0, len(records))
	for _, record := range records {
		items = append(items, record.toDomain(itemsByOrderID[record.ID]))
	}
	return orderdomain.Page{Items: items, Total: total}, nil
}

func (r *GormOrderRepository) findItems(ctx context.Context, orderIDs []string) (map[string][]orderdomain.OrderItem, error) {
	itemsByOrderID := make(map[string][]orderdomain.OrderItem, len(orderIDs))
	if len(orderIDs) == 0 {
		return itemsByOrderID, nil
	}
	var records []orderItemRecord
	if err := r.db.WithContext(ctx).Where("order_id IN ?", orderIDs).Order("order_id ASC").Order("id ASC").Find(&records).Error; err != nil {
		return nil, err
	}
	for _, record := range records {
		itemsByOrderID[record.OrderID] = append(itemsByOrderID[record.OrderID], record.toDomain())
	}
	return itemsByOrderID, nil
}

// orderRecord is the infrastructure persistence model. Keep it separate from the domain entity.
type orderRecord struct {
	ID          string    `gorm:"column:id;type:varchar(36);size:36;primaryKey"`
	UserID      string    `gorm:"column:user_id;type:varchar(36);size:36"`
	Title       string    `gorm:"column:title;type:varchar(255);size:255"`
	ShopID      string    `gorm:"column:shop_id;type:varchar(36);size:36"`
	TotalAmount int64     `gorm:"column:total_amount;type:bigint;not null;default:0"`
	Status      string    `gorm:"column:status;type:varchar(16);size:16"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;type:datetime(3);autoUpdateTime"`
}

func (orderRecord) TableName() string { return "orders" }

func orderRecordFromDomain(order orderdomain.Order) *orderRecord {
	return &orderRecord{ID: order.ID, UserID: order.UserID, Title: order.Title, ShopID: order.ShopID, TotalAmount: order.TotalAmount, Status: string(order.Status), CreatedAt: order.CreatedAt, UpdatedAt: order.UpdatedAt}
}

func (r orderRecord) toDomain(items []orderdomain.OrderItem) orderdomain.Order {
	return orderdomain.Order{ID: r.ID, UserID: r.UserID, Title: r.Title, ShopID: r.ShopID, TotalAmount: r.TotalAmount, Status: orderdomain.Status(r.Status), Items: items, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}

// orderItemRecord is the persistence representation of a single order line.
type orderItemRecord struct {
	ID          int64     `gorm:"column:id;type:bigint;primaryKey;autoIncrement"`
	OrderID     string    `gorm:"column:order_id;type:varchar(36);size:36;index:idx_order_items_order_id"`
	ProductID   string    `gorm:"column:product_id;type:varchar(36);size:36;index:idx_order_items_product_id"`
	Title       string    `gorm:"column:title;type:varchar(255);size:255"`
	ShopID      string    `gorm:"column:shop_id;type:varchar(36);size:36"`
	UnitPrice   int64     `gorm:"column:unit_price;type:bigint;not null"`
	Quantity    int64     `gorm:"column:quantity;type:bigint unsigned;not null"`
	TotalAmount int64     `gorm:"column:total_amount;type:bigint;not null"`
	CreatedAt   time.Time `gorm:"column:created_at;type:datetime(3);autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;type:datetime(3);autoUpdateTime"`
}

func (orderItemRecord) TableName() string { return "order_items" }

func orderItemRecordsFromDomain(orderID string, items []orderdomain.OrderItem) []orderItemRecord {
	records := make([]orderItemRecord, 0, len(items))
	for _, item := range items {
		records = append(records, orderItemRecord{OrderID: orderID, ProductID: item.ProductID, Title: item.Title, ShopID: item.ShopID, UnitPrice: item.UnitPrice, Quantity: item.Quantity, TotalAmount: item.TotalAmount, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt})
	}
	return records
}

func (r orderItemRecord) toDomain() orderdomain.OrderItem {
	return orderdomain.OrderItem{ID: r.ID, ProductID: r.ProductID, Title: r.Title, ShopID: r.ShopID, UnitPrice: r.UnitPrice, Quantity: r.Quantity, TotalAmount: r.TotalAmount, CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}
