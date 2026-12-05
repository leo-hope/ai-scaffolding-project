package repo

import (
	"context"
	"errors"
	"time"

	domain "github.com/your-org/ai-scaffolding-project/internal/domain/mymoduleA"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// GormProductRepository persists products in MySQL through GORM.
type GormProductRepository struct{ db *gorm.DB }

var _ domain.ProductRepository = (*GormProductRepository)(nil)

func NewGormProductRepository(db *gorm.DB) *GormProductRepository {
	return &GormProductRepository{db: db}
}

func AutoMigrateProduct(db *gorm.DB) error {
	return db.AutoMigrate(&productRecord{})
}

func (r *GormProductRepository) Save(ctx context.Context, product domain.Product) error {
	return r.db.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "price", "status", "updated_at"}),
	}).Create(productRecordFromDomain(product)).Error
}

func (r *GormProductRepository) FindByID(ctx context.Context, id string) (domain.Product, error) {
	var record productRecord
	err := r.db.WithContext(ctx).Where("id = ?", id).Take(&record).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return domain.Product{}, domain.ErrProductNotFound
	}
	if err != nil {
		return domain.Product{}, err
	}
	return record.toDomain(), nil
}

func (r *GormProductRepository) List(ctx context.Context, query domain.PageQuery) (domain.ProductPage, error) {
	db := r.db.WithContext(ctx).Model(&productRecord{})
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return domain.ProductPage{}, err
	}

	var records []productRecord
	offset := (query.Page - 1) * query.PageSize
	if err := db.Order("created_at DESC").Order("id DESC").Offset(offset).Limit(query.PageSize).Find(&records).Error; err != nil {
		return domain.ProductPage{}, err
	}
	items := make([]domain.Product, 0, len(records))
	for _, record := range records {
		items = append(items, record.toDomain())
	}
	return domain.ProductPage{Items: items, Total: total}, nil
}

type productRecord struct {
	ID        string    `gorm:"column:id;type:varchar(36);size:36;primaryKey"`
	Name      string    `gorm:"column:name;type:varchar(255);size:255"`
	Price     int64     `gorm:"column:price"`
	Status    string    `gorm:"column:status;type:varchar(16);size:16"`
	CreatedAt time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;type:datetime(3);autoUpdateTime"`
}

func (productRecord) TableName() string { return "products" }

func productRecordFromDomain(product domain.Product) *productRecord {
	return &productRecord{ID: product.ID, Name: product.Name, Price: product.Price, Status: string(product.Status), UpdatedAt: product.UpdatedAt}
}

func (r productRecord) toDomain() domain.Product {
	return domain.Product{ID: r.ID, Name: r.Name, Price: r.Price, Status: domain.ProductStatus(r.Status), UpdatedAt: r.UpdatedAt}
}
