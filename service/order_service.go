package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"logitrack/dto"
	"logitrack/model"
	"logitrack/repository"
	"logitrack/utils"
)

// ErrInvalidOrderData 表示订单业务参数无效。
var ErrInvalidOrderData = errors.New("invalid order data")

// ErrOrderNotFound 表示订单不存在。
var ErrOrderNotFound = errors.New("order not found")

// ErrInvalidOrderFilter 表示订单列表筛选条件无效。
var ErrInvalidOrderFilter = errors.New("invalid order filter")

// ErrInvalidOrderStatus 表示目标订单状态不合法。
var ErrInvalidOrderStatus = errors.New("invalid order status")

// ErrInvalidStatusTransition 表示订单状态流转不被允许。
var ErrInvalidStatusTransition = errors.New(
	"invalid order status transition",
)

// ErrOrderStatusConflict 表示订单状态被其他请求修改。
var ErrOrderStatusConflict = errors.New(
	"order status conflict",
)

// OrderRepositoryPort 定义 OrderService 使用的订单持久化能力。
type OrderRepositoryPort interface {
	CreateWithInitialEvent(
		ctx context.Context,
		order *model.Order,
		event *model.TrackingEvent,
	) error
	GetByID(ctx context.Context, id uint) (*model.Order, error)
	GetByTrackingNo(
		ctx context.Context,
		trackingNo string,
	) (*model.Order, error)
	List(
		ctx context.Context,
		filter repository.OrderListFilter,
	) ([]model.Order, int64, error)
	UpdateStatusWithEvent(
		ctx context.Context,
		orderID uint,
		currentStatus string,
		nextStatus string,
		event *model.TrackingEvent,
	) error
}

// WarehouseRepositoryPort 定义 OrderService 使用的仓库查询能力。
type WarehouseRepositoryPort interface {
	GetByID(ctx context.Context, id uint) (*model.Warehouse, error)
}

// TrackingRepositoryPort 定义 OrderService 使用的物流轨迹查询能力。
type TrackingRepositoryPort interface {
	ListByOrderID(
		ctx context.Context,
		orderID uint,
	) ([]model.TrackingEvent, error)
}

// OrderService 负责订单相关业务逻辑。
type OrderService struct {
	orderRepository     OrderRepositoryPort
	warehouseRepository WarehouseRepositoryPort
	trackingRepository  TrackingRepositoryPort
}

// NewOrderService 创建 OrderService。
func NewOrderService(
	orderRepository OrderRepositoryPort,
	warehouseRepository WarehouseRepositoryPort,
	trackingRepository TrackingRepositoryPort,
) *OrderService {
	return &OrderService{
		orderRepository:     orderRepository,
		warehouseRepository: warehouseRepository,
		trackingRepository:  trackingRepository,
	}
}

// CreateOrder 创建物流订单。
func (s *OrderService) CreateOrder(
	ctx context.Context,
	req dto.CreateOrderRequest,
) (*dto.CreateOrderResponse, error) {
	senderName := strings.TrimSpace(req.SenderName)
	receiverName := strings.TrimSpace(req.ReceiverName)
	receiverPhone := strings.TrimSpace(req.ReceiverPhone)
	receiverAddress := strings.TrimSpace(req.ReceiverAddress)

	if req.WarehouseID == 0 ||
		senderName == "" ||
		receiverName == "" ||
		receiverPhone == "" ||
		receiverAddress == "" {
		return nil, ErrInvalidOrderData
	}

	warehouse, err := s.warehouseRepository.GetByID(
		ctx,
		req.WarehouseID,
	)
	if errors.Is(err, repository.ErrWarehouseNotFound) {
		return nil, ErrWarehouseNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("check warehouse: %w", err)
	}

	trackingNo, err := utils.GenerateTrackingNo()
	if err != nil {
		return nil, fmt.Errorf("generate tracking number: %w", err)
	}

	order := &model.Order{
		TrackingNo:      trackingNo,
		WarehouseID:     warehouse.ID,
		Status:          model.StatusCreated,
		SenderName:      senderName,
		ReceiverName:    receiverName,
		ReceiverPhone:   receiverPhone,
		ReceiverAddress: receiverAddress,
	}

	initialEvent := &model.TrackingEvent{
		Status:      model.StatusCreated,
		Location:    warehouse.Name,
		Description: "物流订单已创建",
	}

	if err := s.orderRepository.CreateWithInitialEvent(
		ctx,
		order,
		initialEvent,
	); err != nil {
		return nil, fmt.Errorf("create order: %w", err)
	}

	return &dto.CreateOrderResponse{
		ID:         order.ID,
		TrackingNo: order.TrackingNo,
		Status:     order.Status,
	}, nil
}

// GetOrderByID 根据订单 ID 查询订单详情。
func (s *OrderService) GetOrderByID(
	ctx context.Context,
	id uint,
) (*dto.OrderDetailResponse, error) {
	order, err := s.orderRepository.GetByID(ctx, id)

	if errors.Is(err, repository.ErrOrderNotFound) {
		return nil, ErrOrderNotFound
	}

	if err != nil {
		return nil, fmt.Errorf("get order by id: %w", err)
	}

	return toOrderDetailResponse(order), nil
}

// GetOrderByTrackingNo 根据物流单号查询订单详情。
func (s *OrderService) GetOrderByTrackingNo(
	ctx context.Context,
	trackingNo string,
) (*dto.OrderDetailResponse, error) {
	trackingNo = strings.TrimSpace(trackingNo)

	if trackingNo == "" || len(trackingNo) > 32 {
		return nil, ErrInvalidOrderData
	}

	order, err := s.orderRepository.GetByTrackingNo(
		ctx,
		trackingNo,
	)

	if errors.Is(err, repository.ErrOrderNotFound) {
		return nil, ErrOrderNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"get order by tracking number: %w",
			err,
		)
	}

	return toOrderDetailResponse(order), nil
}

// toOrderDetailResponse 将数据库模型转换为接口响应 DTO。
func toOrderDetailResponse(
	order *model.Order,
) *dto.OrderDetailResponse {
	return &dto.OrderDetailResponse{
		ID:              order.ID,
		TrackingNo:      order.TrackingNo,
		WarehouseID:     order.WarehouseID,
		Status:          order.Status,
		SenderName:      order.SenderName,
		ReceiverName:    order.ReceiverName,
		ReceiverPhone:   order.ReceiverPhone,
		ReceiverAddress: order.ReceiverAddress,
		CreatedAt:       order.CreatedAt,
		UpdatedAt:       order.UpdatedAt,
	}
}

// ListOrders 分页查询订单。
func (s *OrderService) ListOrders(
	ctx context.Context,
	req dto.ListOrdersQuery,
) (*dto.OrderListResponse, error) {
	page := req.Page
	pageSize := req.PageSize

	if page == 0 {
		page = 1
	}

	if pageSize == 0 {
		pageSize = 10
	}

	if page < 1 || pageSize < 1 || pageSize > 100 {
		return nil, ErrInvalidOrderFilter
	}

	status := strings.ToUpper(
		strings.TrimSpace(req.Status),
	)

	if status != "" && !model.IsValidOrderStatus(status) {
		return nil, ErrInvalidOrderFilter
	}

	offset := (page - 1) * pageSize

	orders, total, err := s.orderRepository.List(
		ctx,
		repository.OrderListFilter{
			Status:      status,
			WarehouseID: req.WarehouseID,
			Offset:      offset,
			Limit:       pageSize,
		},
	)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}

	items := make(
		[]dto.OrderListItemResponse,
		0,
		len(orders),
	)

	for _, order := range orders {
		items = append(items, dto.OrderListItemResponse{
			ID:           order.ID,
			TrackingNo:   order.TrackingNo,
			WarehouseID:  order.WarehouseID,
			Status:       order.Status,
			ReceiverName: order.ReceiverName,
			CreatedAt:    order.CreatedAt,
		})
	}

	return &dto.OrderListResponse{
		Items:    items,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
	}, nil
}

// UpdateOrderStatus 更新订单状态并新增物流轨迹。
func (s *OrderService) UpdateOrderStatus(
	ctx context.Context,
	orderID uint,
	req dto.UpdateOrderStatusRequest,
) (*dto.UpdateOrderStatusResponse, error) {
	nextStatus := strings.ToUpper(
		strings.TrimSpace(req.Status),
	)
	location := strings.TrimSpace(req.Location)
	description := strings.TrimSpace(req.Description)

	if orderID == 0 || location == "" {
		return nil, ErrInvalidOrderData
	}

	if !model.IsValidOrderStatus(nextStatus) {
		return nil, ErrInvalidOrderStatus
	}

	order, err := s.orderRepository.GetByID(ctx, orderID)
	if errors.Is(err, repository.ErrOrderNotFound) {
		return nil, ErrOrderNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"get order before status update: %w",
			err,
		)
	}

	if !model.CanTransitionOrderStatus(
		order.Status,
		nextStatus,
	) {
		return nil, ErrInvalidStatusTransition
	}

	event := &model.TrackingEvent{
		Status:      nextStatus,
		Location:    location,
		Description: description,
	}

	err = s.orderRepository.UpdateStatusWithEvent(
		ctx,
		order.ID,
		order.Status,
		nextStatus,
		event,
	)

	if errors.Is(err, repository.ErrOrderStatusChanged) {
		return nil, ErrOrderStatusConflict
	}

	if err != nil {
		return nil, fmt.Errorf(
			"update order status: %w",
			err,
		)
	}

	return &dto.UpdateOrderStatusResponse{
		ID:             order.ID,
		TrackingNo:     order.TrackingNo,
		PreviousStatus: order.Status,
		Status:         nextStatus,
	}, nil
}

// ListTrackingEvents 查询订单的完整物流轨迹。
func (s *OrderService) ListTrackingEvents(
	ctx context.Context,
	orderID uint,
) ([]dto.TrackingEventResponse, error) {
	// 先确认订单真实存在。
	_, err := s.orderRepository.GetByID(ctx, orderID)

	if errors.Is(err, repository.ErrOrderNotFound) {
		return nil, ErrOrderNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"check order before listing tracking events: %w",
			err,
		)
	}

	events, err := s.trackingRepository.ListByOrderID(
		ctx,
		orderID,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"list tracking events: %w",
			err,
		)
	}

	result := make(
		[]dto.TrackingEventResponse,
		0,
		len(events),
	)

	for _, event := range events {
		result = append(result, dto.TrackingEventResponse{
			Status:      event.Status,
			Location:    event.Location,
			Description: event.Description,
			CreatedAt:   event.CreatedAt,
		})
	}

	return result, nil
}

// ListOrdersByWarehouse 查询指定仓库下的订单。
func (s *OrderService) ListOrdersByWarehouse(
	ctx context.Context,
	warehouseID uint,
	req dto.ListWarehouseOrdersQuery,
) (*dto.OrderListResponse, error) {
	if warehouseID == 0 {
		return nil, ErrInvalidOrderFilter
	}

	// 先确认仓库存在。
	_, err := s.warehouseRepository.GetByID(
		ctx,
		warehouseID,
	)

	if errors.Is(err, repository.ErrWarehouseNotFound) {
		return nil, ErrWarehouseNotFound
	}

	if err != nil {
		return nil, fmt.Errorf(
			"check warehouse before listing orders: %w",
			err,
		)
	}

	// 复用已有的通用订单列表逻辑。
	return s.ListOrders(
		ctx,
		dto.ListOrdersQuery{
			Page:        req.Page,
			PageSize:    req.PageSize,
			Status:      req.Status,
			WarehouseID: warehouseID,
		},
	)
}
