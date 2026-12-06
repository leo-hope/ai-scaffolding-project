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

// AutoMigrateOrder creates or updates the orders table used by this repository.
// Call it only in environments where automatic schema changes are permitted.
func AutoMigrateOrder(db *gorm.DB) error {
	return db.AutoMigrate(&orderRecord{})
}

// Save creates a new order or updates mutable fields when the ID already exists.
func (r *GormOrderRepository) Save(ctx context.Context, order orderdomain.Order) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"user_id", "product_id", "title", "shop_id", "total_amount", "status", "updated_at"}),
	}).Create(orderRecordFromDomain(order)).Error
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
	return record.toDomain(), nil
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
	items := make([]orderdomain.Order, 0, len(records))
	for _, record := range records {
		items = append(items, record.toDomain())
	}
	return orderdomain.Page{Items: items, Total: total}, nil
}

// orderRecord is the infrastructure persistence model. Keep it separate from the domain entity.
type orderRecord struct {
	ID          string    `gorm:"column:id;type:varchar(36);size:36;primaryKey"`
	UserID      string    `gorm:"column:user_id;type:varchar(36);size:36"`
	ProductID   string    `gorm:"column:product_id;type:varchar(36);size:36;index:idx_orders_product_id"`
	Title       string    `gorm:"column:title;type:varchar(255);size:255"`
	ShopID      string    `gorm:"column:shop_id;type:varchar(36);size:36"`
	TotalAmount int64     `gorm:"column:total_amount;type:bigint;not null;default:0"`
	Status      string    `gorm:"column:status;type:varchar(16);size:16"`
	CreatedAt   time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt   time.Time `gorm:"column:updated_at;type:datetime(3);autoUpdateTime"`
}

func (orderRecord) TableName() string { return "orders" }

func orderRecordFromDomain(order orderdomain.Order) *orderRecord {
	return &orderRecord{ID: order.ID, UserID: order.UserID, ProductID: order.ProductID, Title: order.Title, ShopID: order.ShopID, TotalAmount: order.TotalAmount, Status: string(order.Status), CreatedAt: order.CreatedAt, UpdatedAt: order.UpdatedAt}
}

func (r orderRecord) toDomain() orderdomain.Order {
	return orderdomain.Order{ID: r.ID, UserID: r.UserID, ProductID: r.ProductID, Title: r.Title, ShopID: r.ShopID, TotalAmount: r.TotalAmount, Status: orderdomain.Status(r.Status), CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}
