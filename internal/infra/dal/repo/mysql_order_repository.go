// Package repo contains GORM/MySQL repository implementations.
package repo

import (
	"context"
	"errors"
	"time"

	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleA"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GormOrderRepository persists module-A orders in MySQL through GORM.
// It implements the domain-owned Repository port without exposing GORM to callers.
type GormOrderRepository struct {
	db *gorm.DB
}

var _ domain.Repository = (*GormOrderRepository)(nil)

func NewGormOrderRepository(db *gorm.DB) *GormOrderRepository {
	return &GormOrderRepository{db: db}
}

// AutoMigrateOrder creates or updates the orders table used by this repository.
// Call it only in environments where automatic schema changes are permitted.
func AutoMigrateOrder(db *gorm.DB) error {
	return db.AutoMigrate(&orderRecord{})
}

// Save creates a new order or updates mutable fields when the ID already exists.
func (r *GormOrderRepository) Save(ctx context.Context, order domain.Order) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"user_id", "product_id", "status", "updated_at"}),
	}).Create(orderRecordFromDomain(order)).Error
}

func (r *GormOrderRepository) FindByID(ctx context.Context, id string) (domain.Order, error) {
	var record orderRecord
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Order{}, domain.ErrOrderNotFound
	}
	if err != nil {
		return domain.Order{}, err
	}
	return record.toDomain(), nil
}

func (r *GormOrderRepository) List(ctx context.Context, query domain.PageQuery) (domain.OrderPage, error) {
	db := r.db.WithContext(ctx).Model(&orderRecord{})
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return domain.OrderPage{}, err
	}

	var records []orderRecord
	offset := (query.Page - 1) * query.PageSize
	if err := db.Order("created_at DESC").Order("id DESC").Offset(offset).Limit(query.PageSize).Find(&records).Error; err != nil {
		return domain.OrderPage{}, err
	}
	items := make([]domain.Order, 0, len(records))
	for _, record := range records {
		items = append(items, record.toDomain())
	}
	return domain.OrderPage{Items: items, Total: total}, nil
}

// orderRecord is the infrastructure persistence model. Keep it separate from the domain entity.
type orderRecord struct {
	ID        string    `gorm:"column:id;type:varchar(36);size:36;primaryKey"`
	UserID    string    `gorm:"column:user_id;type:varchar(36);size:36"`
	ProductID string    `gorm:"column:product_id;type:varchar(36);size:36;index:idx_orders_product_id"`
	Status    string    `gorm:"column:status;type:varchar(16);size:16"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:datetime(3);autoUpdateTime"`
}

func (orderRecord) TableName() string { return "orders" }

func orderRecordFromDomain(order domain.Order) *orderRecord {
	return &orderRecord{ID: order.ID, UserID: order.UserID, ProductID: order.ProductID, Status: string(order.Status), UpdatedAt: order.UpdatedAt}
}

func (r orderRecord) toDomain() domain.Order {
	return domain.Order{ID: r.ID, UserID: r.UserID, ProductID: r.ProductID, Status: domain.Status(r.Status), UpdatedAt: r.UpdatedAt}
}
