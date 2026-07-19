package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"logitrack/dto"
	"logitrack/model"
	"logitrack/repository"
)

// ErrInvalidWarehouseData 表示仓库参数在业务层校验失败。
var ErrInvalidWarehouseData = errors.New("invalid warehouse data")
var ErrWarehouseNotFound = errors.New("warehouse not found")

// WarehouseService 负责仓库相关的业务逻辑。
type WarehouseService struct {
	warehouseRepository *repository.WarehouseRepository
}

// NewWarehouseService 创建 WarehouseService。
func NewWarehouseService(
	warehouseRepository *repository.WarehouseRepository,
) *WarehouseService {
	return &WarehouseService{
		warehouseRepository: warehouseRepository,
	}
}

// CreateWarehouse 创建仓库。
func (s *WarehouseService) CreateWarehouse(
	ctx context.Context,
	req dto.CreateWarehouseRequest,
) (*model.Warehouse, error) {
	name := strings.TrimSpace(req.Name)
	address := strings.TrimSpace(req.Address)
	city := strings.TrimSpace(req.City)

	// Gin 的 required 校验无法拦截只包含空格的字符串，
	// 因此业务层需要再次校验。
	if name == "" || address == "" || city == "" {
		return nil, ErrInvalidWarehouseData
	}

	warehouse := &model.Warehouse{
		Name:    name,
		Address: address,
		City:    city,
	}

	if err := s.warehouseRepository.Create(ctx, warehouse); err != nil {
		return nil, fmt.Errorf("create warehouse: %w", err)
	}

	return warehouse, nil
}

// ListWarehouses 查询仓库列表。
func (s *WarehouseService) ListWarehouses(
	ctx context.Context,
) ([]model.Warehouse, error) {
	warehouses, err := s.warehouseRepository.List(ctx)
	if err != nil {
		return nil, fmt.Errorf("list warehouses: %w", err)
	}

	return warehouses, nil
}

// GetWarehouse 根据 ID 查询仓库。
func (s *WarehouseService) GetWarehouse(
	ctx context.Context,
	id uint,
) (*model.Warehouse, error) {
	warehouse, err := s.warehouseRepository.GetByID(ctx, id)

	if errors.Is(err, repository.ErrWarehouseNotFound) {
		return nil, ErrWarehouseNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get warehouse: %w", err)
	}

	return warehouse, nil
}
