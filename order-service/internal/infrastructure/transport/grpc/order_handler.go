package grpc

import (
	"context"
	"errors"
	"order-service/internal/application/command"
	"order-service/internal/application/query"
	"order-service/internal/domain/order"
	postgresrepo "order-service/internal/infrastructure/persistence/postgres"
	orderv1 "order-service/proto/order/v1"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type OrderHandler struct {
	orderv1.UnimplementedOrderServiceServer

	createOrder        *command.CreateOrderHandler
	advanceOrderStatus *command.AdvanceOrderStatusHandler
	getOrder           *query.GetOrderHandler
	listByCustomer     *query.ListOrdersByCustomerHandler
	listHistory        *query.ListOrderStatusHistoryHandler
}

func NewOrderHandler(
	createOrder *command.CreateOrderHandler,
	advanceOrderStatus *command.AdvanceOrderStatusHandler,
	getOrder *query.GetOrderHandler,
	listByCustomer *query.ListOrdersByCustomerHandler,
	listHistory *query.ListOrderStatusHistoryHandler,
) *OrderHandler {
	return &OrderHandler{
		createOrder:        createOrder,
		advanceOrderStatus: advanceOrderStatus,
		getOrder:           getOrder,
		listByCustomer:     listByCustomer,
		listHistory:        listHistory,
	}
}

func (h *OrderHandler) CreateOrder(ctx context.Context, req *orderv1.CreateOrderRequest) (*orderv1.CreateOrderResponse, error) {
	customerID, err := parseUUID(req.GetCustomerId(), "customer_id")
	if err != nil {
		return nil, err
	}
	providerID, err := parseUUID(req.GetProviderId(), "provider_id")
	if err != nil {
		return nil, err
	}
	offeringID, err := parseUUID(req.GetOfferingId(), "offering_id")
	if err != nil {
		return nil, err
	}

	workflow := make([]order.WorkflowStatus, 0, len(req.GetWorkflowStatuses()))
	for _, s := range req.GetWorkflowStatuses() {
		workflow = append(workflow, order.WorkflowStatus{
			Position: s.GetPosition(),
			Code:     s.GetCode(),
			Name:     s.GetName(),
		})
	}

	o, err := h.createOrder.Execute(ctx, customerID, providerID, offeringID, workflow)
	if err != nil {
		return nil, mapError(err)
	}

	return &orderv1.CreateOrderResponse{Order: orderToProto(o)}, nil
}

func (h *OrderHandler) GetOrder(ctx context.Context, req *orderv1.GetOrderRequest) (*orderv1.GetOrderResponse, error) {
	id, err := parseUUID(req.GetId(), "id")
	if err != nil {
		return nil, err
	}

	o, err := h.getOrder.Execute(ctx, id)
	if err != nil {
		return nil, mapError(err)
	}

	return &orderv1.GetOrderResponse{Order: orderToProto(o)}, nil
}

func (h *OrderHandler) ListOrdersByCustomer(ctx context.Context, req *orderv1.ListOrdersByCustomerRequest) (*orderv1.ListOrdersByCustomerResponse, error) {
	customerID, err := parseUUID(req.GetCustomerId(), "customer_id")
	if err != nil {
		return nil, err
	}

	orders, err := h.listByCustomer.Execute(ctx, customerID)
	if err != nil {
		return nil, mapError(err)
	}

	items := make([]*orderv1.Order, 0, len(orders))
	for _, o := range orders {
		items = append(items, orderToProto(o))
	}

	return &orderv1.ListOrdersByCustomerResponse{Orders: items}, nil
}

func (h *OrderHandler) AdvanceOrderStatus(ctx context.Context, req *orderv1.AdvanceOrderStatusRequest) (*orderv1.AdvanceOrderStatusResponse, error) {
	orderID, err := parseUUID(req.GetOrderId(), "order_id")
	if err != nil {
		return nil, err
	}

	o, err := h.advanceOrderStatus.Execute(ctx, orderID)
	if err != nil {
		return nil, mapError(err)
	}

	return &orderv1.AdvanceOrderStatusResponse{Order: orderToProto(o)}, nil
}

func (h *OrderHandler) ListOrderStatusHistory(ctx context.Context, req *orderv1.ListOrderStatusHistoryRequest) (*orderv1.ListOrderStatusHistoryResponse, error) {
	orderID, err := parseUUID(req.GetOrderId(), "order_id")
	if err != nil {
		return nil, err
	}

	history, err := h.listHistory.Execute(ctx, orderID)
	if err != nil {
		return nil, mapError(err)
	}

	items := make([]*orderv1.OrderStatusHistoryItem, 0, len(history))
	for _, item := range history {
		items = append(items, &orderv1.OrderStatusHistoryItem{
			Position:  item.Position,
			Code:      item.Code,
			Name:      item.Name,
			ChangedAt: timestamppb.New(item.ChangedAt),
		})
	}

	return &orderv1.ListOrderStatusHistoryResponse{Items: items}, nil
}

func mapError(err error) error {
	switch {
	case errors.Is(err, order.ErrEmptyWorkflow),
		errors.Is(err, order.ErrDuplicateStatusPosition),
		errors.Is(err, order.ErrNonSequentialWorkflow),
		errors.Is(err, order.ErrEmptyStatusCode),
		errors.Is(err, order.ErrEmptyStatusName),
		errors.Is(err, order.ErrAlreadyAtFinalStatus):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, postgresrepo.ErrOrderNotFound):
		return status.Error(codes.NotFound, err.Error())
	default:
		return status.Error(codes.Internal, "internal error")
	}
}

func parseUUID(raw, field string) (uuid.UUID, error) {
	id, err := uuid.Parse(raw)
	if err != nil {
		return uuid.Nil, status.Errorf(codes.InvalidArgument, "invalid %s", field)
	}
	return id, nil
}

func orderToProto(o *order.Order) *orderv1.Order {
	workflow := make([]*orderv1.WorkflowStatus, 0, len(o.Workflow))
	for _, step := range o.Workflow {
		workflow = append(workflow, &orderv1.WorkflowStatus{
			Position: step.Position,
			Code:     step.Code,
			Name:     step.Name,
		})
	}

	current := o.CurrentStatus()

	return &orderv1.Order{
		Id:              o.ID.String(),
		CustomerId:      o.CustomerID.String(),
		ProviderId:      o.ProviderID.String(),
		OfferingId:      o.OfferingID.String(),
		CurrentPosition: o.CurrentPosition,
		CurrentStatus: &orderv1.WorkflowStatus{
			Position: current.Position,
			Code:     current.Code,
			Name:     current.Name,
		},
		WorkflowStatuses: workflow,
		CreatedAt:        timestamppb.New(o.CreatedAt),
		UpdatedAt:        timestamppb.New(o.UpdatedAt),
	}
}
