package handlers

import (
	"order-service/internal/service/items"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type ItemHandler struct {
	items *items.Service
}

func NewItemHandler(items *items.Service) *ItemHandler {
	return &ItemHandler{items: items}
}

type listItemsQuery struct {
	Offset int `form:"offset" binding:"min=0"`
	Limit  int `form:"limit" binding:"omitempty,min=1,max=100"`
}

func (h *ItemHandler) List(ctx *gin.Context) {
	if !RequireAdmin(ctx) {
		return
	}

	var req listItemsQuery
	if err := ctx.ShouldBindQuery(&req); err != nil {
		validationError(ctx, err)
		return
	}

	if req.Limit == 0 {
		req.Limit = 50
	}

	items, err := h.items.ListItems(ctx, req.Offset, req.Limit)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, toListResponse(req.Offset, req.Limit, items, "items"))
}

type createItemRequest struct {
	CategoryID  uint64          `json:"category_id" binding:"required,min=1"`
	Name        string          `json:"name" binding:"required"`
	Description string          `json:"description"`
	Price       decimal.Decimal `json:"price" binding:"required"`
	IsActive    bool            `json:"is_active"`
	PrepTimeSec int64           `json:"prep_time_sec" binding:"min=0"`
}

func (h *ItemHandler) Create(ctx *gin.Context) {
	if !RequireAdmin(ctx) {
		return
	}

	var req createItemRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	id, err := h.items.CreateItem(ctx, items.CreateItemCmd{
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		IsActive:    req.IsActive,
		PrepTimeSec: req.PrepTimeSec,
	})
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, gin.H{"id": id})
}

type itemByIDURI struct {
	ID uint64 `uri:"id" binding:"required,min=1"`
}

type updateItemRequest struct {
	CategoryID  *uint64          `json:"category_id"`
	Name        *string          `json:"name"`
	Description *string          `json:"description"`
	Price       *decimal.Decimal `json:"price"`
	IsActive    *bool            `json:"is_active"`
	PrepTimeSec *int64           `json:"prep_time_sec"`
}

// Update godoc
//
//	@Summary		Update item
//	@Description	Updates an existing item. Admin access only.
//	@Tags		Items
//	@Accept		json
//	@Produce	json
//	@Param		id path int true "Item ID"
//	@Param		request body updateItemRequest true "Update item request"
//	@Success		200 {object} response
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/admin/items/{id} [patch]
func (h *ItemHandler) Update(ctx *gin.Context) {
	if !RequireAdmin(ctx) {
		return
	}

	var uri itemByIDURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		validationError(ctx, err)
		return
	}

	var req updateItemRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	if err := h.items.UpdateItem(ctx, uri.ID, items.UpdateItemPatch{
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		IsActive:    req.IsActive,
		PrepTimeSec: req.PrepTimeSec,
	}); err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, nil)
}
