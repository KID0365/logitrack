package service

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"logitrack/dto"
	"logitrack/model"
	"logitrack/repository"
)

type fakeOrderRepository struct {
	createWithInitialEventFunc func(
		context.Context,
		*model.Order,
		*model.TrackingEvent,
	) error
	getByIDFunc func(
		context.Context,
		uint,
	) (*model.Order, error)
	getByTrackingNoFunc func(
		context.Context,
		string,
	) (*model.Order, error)
	listFunc func(
		context.Context,
		repository.OrderListFilter,
	) ([]model.Order, int64, error)
	updateStatusWithEventFunc func(
		context.Context,
		uint,
		string,
		string,
		*model.TrackingEvent,
	) error
}

func (f *fakeOrderRepository) CreateWithInitialEvent(
	ctx context.Context,
	order *model.Order,
	event *model.TrackingEvent,
) error {
	if f.createWithInitialEventFunc == nil {
		panic("unexpected call to CreateWithInitialEvent")
	}

	return f.createWithInitialEventFunc(ctx, order, event)
}

func (f *fakeOrderRepository) GetByID(
	ctx context.Context,
	id uint,
) (*model.Order, error) {
	if f.getByIDFunc == nil {
		panic("unexpected call to GetByID")
	}

	return f.getByIDFunc(ctx, id)
}

func (f *fakeOrderRepository) GetByTrackingNo(
	ctx context.Context,
	trackingNo string,
) (*model.Order, error) {
	if f.getByTrackingNoFunc == nil {
		panic("unexpected call to GetByTrackingNo")
	}

	return f.getByTrackingNoFunc(ctx, trackingNo)
}

func (f *fakeOrderRepository) List(
	ctx context.Context,
	filter repository.OrderListFilter,
) ([]model.Order, int64, error) {
	if f.listFunc == nil {
		panic("unexpected call to List")
	}

	return f.listFunc(ctx, filter)
}

func (f *fakeOrderRepository) UpdateStatusWithEvent(
	ctx context.Context,
	orderID uint,
	currentStatus string,
	nextStatus string,
	event *model.TrackingEvent,
) error {
	if f.updateStatusWithEventFunc == nil {
		panic("unexpected call to UpdateStatusWithEvent")
	}

	return f.updateStatusWithEventFunc(
		ctx,
		orderID,
		currentStatus,
		nextStatus,
		event,
	)
}

type fakeWarehouseRepository struct {
	getByIDFunc func(
		context.Context,
		uint,
	) (*model.Warehouse, error)
}

func (f *fakeWarehouseRepository) GetByID(
	ctx context.Context,
	id uint,
) (*model.Warehouse, error) {
	if f.getByIDFunc == nil {
		panic("unexpected call to GetByID")
	}

	return f.getByIDFunc(ctx, id)
}

type fakeTrackingRepository struct {
	listByOrderIDFunc func(
		context.Context,
		uint,
	) ([]model.TrackingEvent, error)
}

func (f *fakeTrackingRepository) ListByOrderID(
	ctx context.Context,
	orderID uint,
) ([]model.TrackingEvent, error) {
	if f.listByOrderIDFunc == nil {
		panic("unexpected call to ListByOrderID")
	}

	return f.listByOrderIDFunc(ctx, orderID)
}

var (
	_ OrderRepositoryPort     = (*fakeOrderRepository)(nil)
	_ WarehouseRepositoryPort = (*fakeWarehouseRepository)(nil)
	_ TrackingRepositoryPort  = (*fakeTrackingRepository)(nil)
)

func TestOrderServiceUpdateOrderStatusSuccess(t *testing.T) {
	ctx := context.Background()
	order := &model.Order{
		ID:         42,
		TrackingNo: "LT202607190001",
		Status:     model.StatusCreated,
	}

	var (
		gotOrderID       uint
		gotCurrentStatus string
		gotNextStatus    string
		gotEvent         model.TrackingEvent
	)

	orderRepository := &fakeOrderRepository{
		getByIDFunc: func(
			gotCtx context.Context,
			id uint,
		) (*model.Order, error) {
			if gotCtx != ctx {
				t.Fatal("GetByID received a different context")
			}
			if id != order.ID {
				t.Fatalf("GetByID id = %d, want %d", id, order.ID)
			}

			return order, nil
		},
		updateStatusWithEventFunc: func(
			gotCtx context.Context,
			orderID uint,
			currentStatus string,
			nextStatus string,
			event *model.TrackingEvent,
		) error {
			if gotCtx != ctx {
				t.Fatal("UpdateStatusWithEvent received a different context")
			}

			gotOrderID = orderID
			gotCurrentStatus = currentStatus
			gotNextStatus = nextStatus
			gotEvent = *event

			return nil
		},
	}

	service := NewOrderService(
		orderRepository,
		&fakeWarehouseRepository{},
		&fakeTrackingRepository{},
	)

	result, err := service.UpdateOrderStatus(
		ctx,
		order.ID,
		dto.UpdateOrderStatusRequest{
			Status:      " picked_up ",
			Location:    " Shanghai Hub ",
			Description: " Package collected ",
		},
	)
	if err != nil {
		t.Fatalf("UpdateOrderStatus() error = %v", err)
	}

	if gotOrderID != order.ID {
		t.Errorf("order ID = %d, want %d", gotOrderID, order.ID)
	}
	if gotCurrentStatus != model.StatusCreated {
		t.Errorf(
			"current status = %q, want %q",
			gotCurrentStatus,
			model.StatusCreated,
		)
	}
	if gotNextStatus != model.StatusPickedUp {
		t.Errorf(
			"next status = %q, want %q",
			gotNextStatus,
			model.StatusPickedUp,
		)
	}

	wantEvent := model.TrackingEvent{
		Status:      model.StatusPickedUp,
		Location:    "Shanghai Hub",
		Description: "Package collected",
	}
	if !reflect.DeepEqual(gotEvent, wantEvent) {
		t.Errorf("tracking event = %#v, want %#v", gotEvent, wantEvent)
	}

	if result.PreviousStatus != model.StatusCreated {
		t.Errorf(
			"previous_status = %q, want %q",
			result.PreviousStatus,
			model.StatusCreated,
		)
	}
	if result.Status != model.StatusPickedUp {
		t.Errorf(
			"status = %q, want %q",
			result.Status,
			model.StatusPickedUp,
		)
	}
}

func TestOrderServiceUpdateOrderStatusInvalidTransition(t *testing.T) {
	orderRepository := &fakeOrderRepository{
		getByIDFunc: func(
			context.Context,
			uint,
		) (*model.Order, error) {
			return &model.Order{
				ID:     42,
				Status: model.StatusCreated,
			}, nil
		},
	}

	service := NewOrderService(
		orderRepository,
		&fakeWarehouseRepository{},
		&fakeTrackingRepository{},
	)

	result, err := service.UpdateOrderStatus(
		context.Background(),
		42,
		dto.UpdateOrderStatusRequest{
			Status:   model.StatusDelivered,
			Location: "Shanghai Hub",
		},
	)
	if !errors.Is(err, ErrInvalidStatusTransition) {
		t.Fatalf(
			"UpdateOrderStatus() error = %v, want %v",
			err,
			ErrInvalidStatusTransition,
		)
	}
	if result != nil {
		t.Fatalf("UpdateOrderStatus() result = %#v, want nil", result)
	}
}

func TestOrderServiceUpdateOrderStatusOrderNotFound(t *testing.T) {
	orderRepository := &fakeOrderRepository{
		getByIDFunc: func(
			context.Context,
			uint,
		) (*model.Order, error) {
			return nil, repository.ErrOrderNotFound
		},
	}

	service := NewOrderService(
		orderRepository,
		&fakeWarehouseRepository{},
		&fakeTrackingRepository{},
	)

	result, err := service.UpdateOrderStatus(
		context.Background(),
		42,
		dto.UpdateOrderStatusRequest{
			Status:   model.StatusPickedUp,
			Location: "Shanghai Hub",
		},
	)
	if !errors.Is(err, ErrOrderNotFound) {
		t.Fatalf(
			"UpdateOrderStatus() error = %v, want %v",
			err,
			ErrOrderNotFound,
		)
	}
	if result != nil {
		t.Fatalf("UpdateOrderStatus() result = %#v, want nil", result)
	}
}

func TestOrderServiceUpdateOrderStatusConflict(t *testing.T) {
	orderRepository := &fakeOrderRepository{
		getByIDFunc: func(
			context.Context,
			uint,
		) (*model.Order, error) {
			return &model.Order{
				ID:     42,
				Status: model.StatusCreated,
			}, nil
		},
		updateStatusWithEventFunc: func(
			context.Context,
			uint,
			string,
			string,
			*model.TrackingEvent,
		) error {
			return repository.ErrOrderStatusChanged
		},
	}

	service := NewOrderService(
		orderRepository,
		&fakeWarehouseRepository{},
		&fakeTrackingRepository{},
	)

	result, err := service.UpdateOrderStatus(
		context.Background(),
		42,
		dto.UpdateOrderStatusRequest{
			Status:   model.StatusPickedUp,
			Location: "Shanghai Hub",
		},
	)
	if !errors.Is(err, ErrOrderStatusConflict) {
		t.Fatalf(
			"UpdateOrderStatus() error = %v, want %v",
			err,
			ErrOrderStatusConflict,
		)
	}
	if result != nil {
		t.Fatalf("UpdateOrderStatus() result = %#v, want nil", result)
	}
}

func TestOrderServiceListOrdersUsesDefaultsAndNormalizesStatus(
	t *testing.T,
) {
	createdAt := time.Date(
		2026,
		time.July,
		19,
		10,
		30,
		0,
		0,
		time.UTC,
	)
	orders := []model.Order{
		{
			ID:           1,
			TrackingNo:   "LT202607190001",
			WarehouseID:  9,
			Status:       model.StatusCreated,
			ReceiverName: "Alice",
			CreatedAt:    createdAt,
		},
		{
			ID:           2,
			TrackingNo:   "LT202607190002",
			WarehouseID:  9,
			Status:       model.StatusCreated,
			ReceiverName: "Bob",
			CreatedAt:    createdAt.Add(-time.Minute),
		},
	}

	var gotFilter repository.OrderListFilter
	orderRepository := &fakeOrderRepository{
		listFunc: func(
			_ context.Context,
			filter repository.OrderListFilter,
		) ([]model.Order, int64, error) {
			gotFilter = filter
			return orders, 27, nil
		},
	}

	service := NewOrderService(
		orderRepository,
		&fakeWarehouseRepository{},
		&fakeTrackingRepository{},
	)

	result, err := service.ListOrders(
		context.Background(),
		dto.ListOrdersQuery{
			Status:      " created ",
			WarehouseID: 9,
		},
	)
	if err != nil {
		t.Fatalf("ListOrders() error = %v", err)
	}

	wantFilter := repository.OrderListFilter{
		Status:      model.StatusCreated,
		WarehouseID: 9,
		Offset:      0,
		Limit:       10,
	}
	if gotFilter != wantFilter {
		t.Errorf("repository filter = %#v, want %#v", gotFilter, wantFilter)
	}

	wantItems := []dto.OrderListItemResponse{
		{
			ID:           orders[0].ID,
			TrackingNo:   orders[0].TrackingNo,
			WarehouseID:  orders[0].WarehouseID,
			Status:       orders[0].Status,
			ReceiverName: orders[0].ReceiverName,
			CreatedAt:    orders[0].CreatedAt,
		},
		{
			ID:           orders[1].ID,
			TrackingNo:   orders[1].TrackingNo,
			WarehouseID:  orders[1].WarehouseID,
			Status:       orders[1].Status,
			ReceiverName: orders[1].ReceiverName,
			CreatedAt:    orders[1].CreatedAt,
		},
	}
	if !reflect.DeepEqual(result.Items, wantItems) {
		t.Errorf("items = %#v, want %#v", result.Items, wantItems)
	}
	if result.Total != 27 {
		t.Errorf("total = %d, want 27", result.Total)
	}
	if result.Page != 1 {
		t.Errorf("page = %d, want 1", result.Page)
	}
	if result.PageSize != 10 {
		t.Errorf("page_size = %d, want 10", result.PageSize)
	}
}

func TestOrderServiceListOrdersRejectsInvalidStatus(t *testing.T) {
	service := NewOrderService(
		&fakeOrderRepository{},
		&fakeWarehouseRepository{},
		&fakeTrackingRepository{},
	)

	result, err := service.ListOrders(
		context.Background(),
		dto.ListOrdersQuery{Status: "FINISHED"},
	)
	if !errors.Is(err, ErrInvalidOrderFilter) {
		t.Fatalf(
			"ListOrders() error = %v, want %v",
			err,
			ErrInvalidOrderFilter,
		)
	}
	if result != nil {
		t.Fatalf("ListOrders() result = %#v, want nil", result)
	}
}
