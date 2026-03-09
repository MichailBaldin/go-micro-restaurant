package router

type registerRequest struct {
	Name     string `json:"name" example:"John Doe"`
	Email    string `json:"email" example:"john@example.com"`
	Password string `json:"password" example:"password123"`
}

type loginRequest struct {
	Email    string `json:"email" example:"john@example.com"`
	Password string `json:"password" example:"password123"`
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" example:"v4.local..."`
}

type tokenPairData struct {
	AccessToken  string `json:"access_token" example:"v4.local..."`
	RefreshToken string `json:"refresh_token,omitempty" example:"v4.local..."`
}

type accessTokenData struct {
	AccessToken string `json:"access_token" example:"v4.local..."`
}

type userData struct {
	ID        uint64 `json:"id" example:"1"`
	Name      string `json:"name" example:"John Doe"`
	Email     string `json:"email" example:"john@example.com"`
	CreatedAt string `json:"created_at" example:"2026-03-09T10:00:00Z"`
	UpdatedAt string `json:"updated_at" example:"2026-03-09T10:00:00Z"`
}

type successResponse struct {
	Success bool   `json:"success" example:"true"`
	Message string `json:"message" example:"Success"`
	Data    any    `json:"data,omitempty"`
}

type errorResponse struct {
	Success  bool     `json:"success" example:"false"`
	Messages []string `json:"messages" example:"validation error"`
}

type idData struct {
	ID uint64 `json:"id" example:"1"`
}

type createMenuRequest struct {
	Kind    string `json:"kind" example:"main"`
	Subkind string `json:"subkind" example:"default"`
	Name    string `json:"name" example:"Lunch menu"`
}

type updateMenuRequest struct {
	Kind    string `json:"kind,omitempty" example:"main"`
	Subkind string `json:"subkind,omitempty" example:"default"`
	Name    string `json:"name,omitempty" example:"Updated lunch menu"`
}

type createItemRequest struct {
	CategoryID  uint64 `json:"category_id" example:"1"`
	Name        string `json:"name" example:"Margherita"`
	Description string `json:"description" example:"Classic pizza"`
	Price       string `json:"price" example:"12.50"`
	IsActive    bool   `json:"is_active" example:"true"`
	PrepTimeSec int64  `json:"prep_time_sec" example:"300"`
}

type updateItemRequest struct {
	CategoryID  *uint64 `json:"category_id,omitempty" example:"1"`
	Name        *string `json:"name,omitempty" example:"Margherita"`
	Description *string `json:"description,omitempty" example:"Classic pizza"`
	Price       *string `json:"price,omitempty" example:"12.50"`
	IsActive    *bool   `json:"is_active,omitempty" example:"true"`
	PrepTimeSec *int64  `json:"prep_time_sec,omitempty" example:"300"`
}

type createOrderItem struct {
	ItemID   uint64 `json:"item_id" example:"1"`
	Quantity uint64 `json:"quantity" example:"2"`
}

type createOrderRequest struct {
	MenuID uint64            `json:"menu_id" example:"1"`
	Items  []createOrderItem `json:"items"`
}

// Register godoc
//
//	@Summary		Register a new user
//	@Description	Proxy endpoint exposed by the gateway for user registration.
//	@Tags		SSO
//	@Accept		json
//	@Produce	json
//	@Param		request body registerRequest true "Register request"
//	@Success		200 {object} successResponse{data=tokenPairData}
//	@Failure		400 {object} errorResponse
//	@Failure		409 {object} errorResponse
//	@Failure		500 {object} errorResponse
//	@Router		/api/v1/sso/v1/auth/register [post]
func registerDoc() {}

// Login godoc
//
//	@Summary		Login user
//	@Description	Proxy endpoint exposed by the gateway for user login.
//	@Tags		SSO
//	@Accept		json
//	@Produce	json
//	@Param		request body loginRequest true "Login request"
//	@Success		200 {object} successResponse{data=tokenPairData}
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		500 {object} errorResponse
//	@Router		/api/v1/sso/v1/auth/login [post]
func loginDoc() {}

// Refresh godoc
//
//	@Summary		Refresh access token
//	@Description	Proxy endpoint exposed by the gateway for access token refresh.
//	@Tags		SSO
//	@Accept		json
//	@Produce	json
//	@Param		request body refreshRequest true "Refresh request"
//	@Success		200 {object} successResponse{data=accessTokenData}
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		500 {object} errorResponse
//	@Router		/api/v1/sso/v1/auth/refresh [post]
func refreshDoc() {}

// ListUsers godoc
//
//	@Summary		List users
//	@Tags		Users
//	@Produce	json
//	@Security	BearerAuth
//	@Param		skip query int true "Skip"
//	@Param		limit query int true "Limit"
//	@Success		200 {object} successResponse
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Router		/api/v1/sso/v1/users [get]
func listUsersDoc() {}

// GetUser godoc
//
//	@Summary		Get user by id
//	@Tags		Users
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id path int true "User ID"
//	@Success		200 {object} successResponse{data=userData}
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/api/v1/sso/v1/users/{id} [get]
func getUserDoc() {}

// UpdateUser godoc
//
//	@Summary		Update user
//	@Tags		Users
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id path int true "User ID"
//	@Param		request body map[string]any true "Update request"
//	@Success		200 {object} successResponse{data=userData}
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/api/v1/sso/v1/users/{id} [patch]
func updateUserDoc() {}

// DeleteUser godoc
//
//	@Summary		Delete user
//	@Tags		Users
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id path int true "User ID"
//	@Success		200 {object} successResponse
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/api/v1/sso/v1/users/{id} [delete]
func deleteUserDoc() {}

// GetActiveMenu godoc
//
//	@Summary		Get active menu
//	@Tags		Menu
//	@Produce	json
//	@Param		kind query string false "Menu kind"
//	@Param		subkind query string false "Menu subkind"
//	@Success		200 {object} successResponse
//	@Failure		400 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/api/v1/order/menu [get]
func getActiveMenuDoc() {}

// CreateOrder godoc
//
//	@Summary		Create order
//	@Tags		Orders
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		request body createOrderRequest true "Create order request"
//	@Success		200 {object} successResponse{data=idData}
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/api/v1/order/orders [post]
func createOrderDoc() {}

// GetOrder godoc
//
//	@Summary		Get order by id
//	@Tags		Orders
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id path int true "Order ID"
//	@Success		200 {object} successResponse
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/api/v1/order/orders/{id} [get]
func getOrderDoc() {}

// ListMyOrders godoc
//
//	@Summary		List my orders
//	@Tags		Orders
//	@Produce	json
//	@Security	BearerAuth
//	@Param		offset query int false "Offset"
//	@Param		limit query int false "Limit"
//	@Success		200 {object} successResponse
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Router		/api/v1/order/orders [get]
func listMyOrdersDoc() {}

// ListMenus godoc
//
//	@Summary		List menus
//	@Tags		Admin Menu
//	@Produce	json
//	@Security	BearerAuth
//	@Param		offset query int false "Offset"
//	@Param		limit query int false "Limit"
//	@Success		200 {object} successResponse
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Router		/api/v1/order/admin/menus [get]
func listMenusDoc() {}

// GetMenuByID godoc
//
//	@Summary		Get menu by id
//	@Tags		Admin Menu
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id path int true "Menu ID"
//	@Success		200 {object} successResponse
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/api/v1/order/admin/menus/{id} [get]
func getMenuByIDDoc() {}

// CreateMenu godoc
//
//	@Summary		Create menu
//	@Tags		Admin Menu
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		request body createMenuRequest true "Create menu request"
//	@Success		200 {object} successResponse{data=idData}
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Router		/api/v1/order/admin/menus [post]
func createMenuDoc() {}

// UpdateMenu godoc
//
//	@Summary		Update menu
//	@Tags		Admin Menu
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id path int true "Menu ID"
//	@Param		request body updateMenuRequest true "Update menu request"
//	@Success		200 {object} successResponse
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/api/v1/order/admin/menus/{id} [patch]
func updateMenuDoc() {}

// ActivateMenu godoc
//
//	@Summary		Activate menu
//	@Tags		Admin Menu
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id path int true "Menu ID"
//	@Success		200 {object} successResponse
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/api/v1/order/admin/menus/{id}/activate [post]
func activateMenuDoc() {}

// UpsertMenuItem godoc
//
//	@Summary		Attach or update menu item
//	@Tags		Admin Menu
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		menu_id path int true "Menu ID"
//	@Param		item_id path int true "Item ID"
//	@Param		request body map[string]any true "Menu item payload"
//	@Success		200 {object} successResponse
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/api/v1/order/admin/menus/{menu_id}/items/{item_id} [put]
func upsertMenuItemDoc() {}

// ListItems godoc
//
//	@Summary		List items
//	@Tags		Admin Items
//	@Produce	json
//	@Security	BearerAuth
//	@Param		offset query int false "Offset"
//	@Param		limit query int false "Limit"
//	@Success		200 {object} successResponse
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Router		/api/v1/order/admin/items [get]
func listItemsDoc() {}

// CreateItem godoc
//
//	@Summary		Create item
//	@Tags		Admin Items
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		request body createItemRequest true "Create item request"
//	@Success		200 {object} successResponse{data=idData}
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/api/v1/order/admin/items [post]
func createItemDoc() {}

// UpdateItem godoc
//
//	@Summary		Update item
//	@Tags		Admin Items
//	@Accept		json
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id path int true "Item ID"
//	@Param		request body updateItemRequest true "Update item request"
//	@Success		200 {object} successResponse
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/api/v1/order/admin/items/{id} [patch]
func updateItemDoc() {}
