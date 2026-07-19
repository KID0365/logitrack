package repository

import (
	"context"
	"errors"
	"fmt"

	"logitrack/model"

	"gorm.io/gorm"
)

// ErrWarehouseNotFound 表示数据库中没有对应仓库。
var ErrWarehouseNotFound = errors.New("warehouse not found")

// WarehouseRepository 负责仓库相关的数据库操作。
type WarehouseRepository struct {
	db *gorm.DB
}

// NewWarehouseRepository 创建 WarehouseRepository。
func NewWarehouseRepository(db *gorm.DB) *WarehouseRepository {
	return &WarehouseRepository{
		db: db,
	}
}

// Create 将仓库写入数据库。
func (r *WarehouseRepository) Create(
	ctx context.Context,
	warehouse *model.Warehouse,
) error {
	if err := r.db.
		WithContext(ctx).
		Create(warehouse).
		Error; err != nil {
		return fmt.Errorf("create warehouse: %w", err)
	}

	return nil
}

// List 查询全部仓库。
func (r *WarehouseRepository) List(
	ctx context.Context,
) ([]model.Warehouse, error) {
	warehouses := make([]model.Warehouse, 0)

	if err := r.db.
		WithContext(ctx).
		Order("id DESC").
		Find(&warehouses).
		Error; err != nil {
		return nil, fmt.Errorf("list warehouses: %w", err)
	}

	return warehouses, nil
}

// GetByID 根据主键查询仓库。
func (r *WarehouseRepository) GetByID(
	ctx context.Context,
	id uint,
) (*model.Warehouse, error) {
	var warehouse model.Warehouse

	err := r.db.
		WithContext(ctx).
		First(&warehouse, id).
		Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, ErrWarehouseNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get warehouse by id: %w", err)
	}

	return &warehouse, nil
}
