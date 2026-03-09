package handlers

import (
	"order-service/internal/service"
	"order-service/internal/service/orders"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orders *orders.Service
}

func NewOrderHandler(orders *orders.Service) *OrderHandler {
	return &OrderHandler{orders: orders}
}

type createOrderRequest struct {
	MenuID uint64 `json:"menu_id" binding:"required,min=1"`
	Items  []struct {
		ItemID   uint64 `json:"item_id" binding:"required,min=1"`
		Quantity uint64 `json:"quantity" binding:"required,min=1"`
	} `json:"items" binding:"required,min=1,dive"`
}

func (h *OrderHandler) Create(ctx *gin.Context) {
	userID := GetAuthUserID(ctx)
	if userID == 0 {
		handleAbort(ctx, service.ErrUnauthorized)
		return
	}

	var req createOrderRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	cmd := orders.CreateOrderCmd{MenuID: req.MenuID, Items: make([]orders.CreateOrderItemCmd, 0, len(req.Items))}
	for _, item := range req.Items {
		cmd.Items = append(cmd.Items, orders.CreateOrderItemCmd{ItemID: item.ItemID, Quantity: item.Quantity})
	}

	id, err := h.orders.CreateOrder(ctx, userID, cmd)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, gin.H{"id": id})
}

type orderByIDURI struct {
	ID uint64 `uri:"id" binding:"required,min=1"`
}

func (h *OrderHandler) Get(ctx *gin.Context) {
	userID := GetAuthUserID(ctx)
	if userID == 0 {
		handleAbort(ctx, service.ErrUnauthorized)
		return
	}

	var req orderByIDURI
	if err := ctx.ShouldBindUri(&req); err != nil {
		validationError(ctx, err)
		return
	}

	order, err := h.orders.GetOrder(ctx, userID, req.ID)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, order)
}

type listOrdersQuery struct {
	Offset int `form:"offset" binding:"min=0"`
	Limit  int `form:"limit" binding:"omitempty,min=1,max=100"`
}

// ListMy godoc
//
//	@Summary		List my orders
//	@Description	Returns a paginated list of orders for the authenticated user.
//	@Tags		Orders
//	@Produce	json
//	@Param		offset query int false "Offset"
//	@Param		limit query int false "Limit"
//	@Success		200 {object} response
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Router		/orders [get]
func (h *OrderHandler) ListMy(ctx *gin.Context) {
	userID := GetAuthUserID(ctx)
	if userID == 0 {
		handleAbort(ctx, service.ErrUnauthorized)
		return
	}

	var req listOrdersQuery
	if err := ctx.ShouldBindQuery(&req); err != nil {
		validationError(ctx, err)
		return
	}

	if req.Limit == 0 {
		req.Limit = 50
	}

	orders, err := h.orders.ListMyOrders(ctx, userID, orders.ListOrdersQuery{Offset: req.Offset, Limit: req.Limit})
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, toListResponse(req.Offset, req.Limit, orders, "orders"))
}
