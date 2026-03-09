package handlers

import (
	"order-service/internal/domain"
	"order-service/internal/service/menu"

	"github.com/gin-gonic/gin"
	"github.com/shopspring/decimal"
)

type MenuHandler struct {
	menus *menu.Service
}

func NewMenuHandler(menus *menu.Service) *MenuHandler {
	return &MenuHandler{menus: menus}
}

type getMenuQuery struct {
	Kind    domain.MenuKind `form:"kind"`
	Subkind string          `form:"subkind"`
}

func (h *MenuHandler) GetActive(ctx *gin.Context) {
	var req getMenuQuery
	if err := ctx.ShouldBindQuery(&req); err != nil {
		validationError(ctx, err)
		return
	}
	if req.Kind == "" {
		req.Kind = domain.MenuKindMain
	}

	menu, err := h.menus.GetActiveMenu(ctx, req.Kind, req.Subkind)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, menu)
}

type listMenusQuery struct {
	Offset int `form:"offset" binding:"min=0"`
	Limit  int `form:"limit" binding:"omitempty,min=1,max=100"`
}

func (h *MenuHandler) List(ctx *gin.Context) {
	if !RequireAdmin(ctx) {
		return
	}

	var req listMenusQuery
	if err := ctx.ShouldBindQuery(&req); err != nil {
		validationError(ctx, err)
		return
	}

	if req.Limit == 0 {
		req.Limit = 50
	}

	menus, err := h.menus.ListMenus(ctx, req.Offset, req.Limit)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, toListResponse(req.Offset, req.Limit, menus, "menus"))
}

type menuByIDURI struct {
	ID uint64 `uri:"id" binding:"required,min=1"`
}

func (h *MenuHandler) GetByID(ctx *gin.Context) {
	if !RequireAdmin(ctx) {
		return
	}

	var req menuByIDURI
	if err := ctx.ShouldBindUri(&req); err != nil {
		validationError(ctx, err)
		return
	}

	menu, err := h.menus.GetMenuByID(ctx, req.ID)
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, menu)
}

type createMenuRequest struct {
	Kind    domain.MenuKind `json:"kind" binding:"required"`
	Subkind string          `json:"subkind"`
	Name    string          `json:"name" binding:"required"`
}

func (h *MenuHandler) Create(ctx *gin.Context) {
	if !RequireAdmin(ctx) {
		return
	}

	var req createMenuRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	id, err := h.menus.CreateMenu(ctx, menu.CreateMenuCmd{Kind: req.Kind, Subkind: req.Subkind, Name: req.Name})
	if err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, gin.H{"id": id})
}

type updateMenuRequest struct {
	Kind    *domain.MenuKind `json:"kind"`
	Subkind *string          `json:"subkind"`
	Name    *string          `json:"name"`
}

func (h *MenuHandler) Update(ctx *gin.Context) {
	if !RequireAdmin(ctx) {
		return
	}

	var uri menuByIDURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		validationError(ctx, err)
		return
	}

	var req updateMenuRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	patch := menu.UpdateMenuPatch{Kind: req.Kind, Subkind: req.Subkind, Name: req.Name}
	if err := h.menus.UpdateMenu(ctx, uri.ID, patch); err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, nil)
}

func (h *MenuHandler) Activate(ctx *gin.Context) {
	if !RequireAdmin(ctx) {
		return
	}

	var uri menuByIDURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		validationError(ctx, err)
		return
	}

	if err := h.menus.ActivateMenu(ctx, uri.ID); err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, nil)
}

type upsertMenuItemURI struct {
	MenuID uint64 `uri:"menu_id" binding:"required,min=1"`
	ItemID uint64 `uri:"item_id" binding:"required,min=1"`
}

type upsertMenuItemRequest struct {
	Price       decimal.Decimal `json:"price" binding:"required"`
	IsAvailable bool            `json:"is_available"`
}

// UpsertItem godoc
//
//	@Summary		Attach or update menu item
//	@Description	Creates or updates a menu item binding. Admin access only.
//	@Tags		Menu
//	@Accept		json
//	@Produce	json
//	@Param		menu_id path int true "Menu ID"
//	@Param		item_id path int true "Item ID"
//	@Param		request body upsertMenuItemRequest true "Menu item request"
//	@Success		200 {object} response
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/admin/menus/{menu_id}/items/{item_id} [put]
func (h *MenuHandler) UpsertItem(ctx *gin.Context) {
	if !RequireAdmin(ctx) {
		return
	}

	var uri upsertMenuItemURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		validationError(ctx, err)
		return
	}

	var req upsertMenuItemRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	if err := h.menus.UpsertMenuItem(ctx, uri.MenuID, uri.ItemID, req.Price, req.IsAvailable); err != nil {
		handleError(ctx, err)
		return
	}
	handleSuccess(ctx, nil)
}
