package repo

import (
	"context"
	"errors"
	"time"

	productdomain "github.com/your-org/ai-scaffolding-project/internal/domain/product"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GormProductRepository persists products in MySQL through GORM.
type GormProductRepository struct{ db *gorm.DB }

var _ productdomain.Repository = (*GormProductRepository)(nil)

func NewGormProductRepository(db *gorm.DB) *GormProductRepository {
	return &GormProductRepository{db: db}
}

func AutoMigrateProduct(db *gorm.DB) error {
	return db.AutoMigrate(&productRecord{})
}

func (r *GormProductRepository) Save(ctx context.Context, product productdomain.Product) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "price", "status", "updated_at"}),
	}).Create(productRecordFromDomain(product)).Error
}

func (r *GormProductRepository) FindByID(ctx context.Context, id string) (productdomain.Product, error) {
	var record productRecord
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return productdomain.Product{}, productdomain.ErrProductNotFound
	}
	if err != nil {
		return productdomain.Product{}, err
	}
	return record.toDomain(), nil
}

func (r *GormProductRepository) List(ctx context.Context, query productdomain.PageQuery) (productdomain.Page, error) {
	db := r.db.WithContext(ctx).Model(&productRecord{})
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return productdomain.Page{}, err
	}

	var records []productRecord
	offset := (query.Page - 1) * query.PageSize
	if err := db.Order("created_at DESC").Order("id DESC").Offset(offset).Limit(query.PageSize).Find(&records).Error; err != nil {
		return productdomain.Page{}, err
	}
	items := make([]productdomain.Product, 0, len(records))
	for _, record := range records {
		items = append(items, record.toDomain())
	}
	return productdomain.Page{Items: items, Total: total}, nil
}

type productRecord struct {
	ID        string    `gorm:"column:id;type:varchar(36);size:36;primaryKey"`
	ShopID    string    `gorm:"column:shop_id;type:varchar(36);size:36"`
	Name      string    `gorm:"column:name;type:varchar(255);size:255"`
	Price     int64     `gorm:"column:price"`
	Status    string    `gorm:"column:status;type:varchar(16);size:16"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:datetime(3);autoUpdateTime"`
}

func (productRecord) TableName() string { return "products" }

func productRecordFromDomain(product productdomain.Product) *productRecord {
	return &productRecord{ID: product.ID, ShopID: product.ShopID, Name: product.Name, Price: product.Price, Status: string(product.Status), CreatedAt: product.CreatedAt, UpdatedAt: product.UpdatedAt}
}

func (r productRecord) toDomain() productdomain.Product {
	return productdomain.Product{ID: r.ID, ShopID: r.ShopID, Name: r.Name, Price: r.Price, Status: productdomain.Status(r.Status), CreatedAt: r.CreatedAt, UpdatedAt: r.UpdatedAt}
}
