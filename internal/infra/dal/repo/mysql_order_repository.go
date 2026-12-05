// Package repo contains GORM/MySQL repository implementations.
package repo

import (
	"context"
	"errors"

	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleA"
	"gorm.io/gorm"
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

// Save creates a new order or updates every persisted field when the ID already exists.
func (r *GormOrderRepository) Save(ctx context.Context, order domain.Order) error {
	return r.db.WithContext(ctx).Save(orderRecordFromDomain(order)).Error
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

// orderRecord is the infrastructure persistence model. Keep it separate from the domain entity.
type orderRecord struct {
	ID     string `gorm:"column:id;primaryKey"`
	UserID string `gorm:"column:user_id"`
	Status string `gorm:"column:status"`
}

func (orderRecord) TableName() string { return "orders" }

func orderRecordFromDomain(order domain.Order) *orderRecord {
	return &orderRecord{ID: order.ID, UserID: order.UserID, Status: string(order.Status)}
}

func (r orderRecord) toDomain() domain.Order {
	return domain.Order{ID: r.ID, UserID: r.UserID, Status: domain.Status(r.Status)}
}
