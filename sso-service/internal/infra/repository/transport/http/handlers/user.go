package handlers

import (
	"sso-service/internal/domain"
	"sso-service/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	users *service.UserService
}

func NewUserHandler(users *service.UserService) *UserHandler {
	return &UserHandler{users: users}
}

type listUsersRequest struct {
	Skip  uint64 `form:"skip" binding:"required,min=0" example:"0"`
	Limit uint64 `form:"limit" binding:"required,min=1" example:"10"`
}

func (uh *UserHandler) ListUsers(ctx *gin.Context) {
	p := GetAuthPayload(ctx)
	if p == nil || p.Role != domain.Admin {
		handleAbort(ctx, domain.ErrForbidden)
		return
	}

	var req listUsersRequest
	var usersList []userResponse

	if err := ctx.ShouldBindQuery(&req); err != nil {
		validationError(ctx, err)
		return
	}

	users, err := uh.users.ListUsers(ctx, req.Skip, req.Limit)
	if err != nil {
		handleError(ctx, err)
		return
	}

	for _, user := range users {
		usersList = append(usersList, newUserResponse(&user))
	}

	total := uint64(len(usersList))
	meta := newMeta(total, req.Limit, req.Skip)
	rsp := toMap(meta, usersList, "users")

	handleSuccess(ctx, rsp)
}

type getUserRequest struct {
	ID uint64 `uri:"id" binding:"required,min=1" example:"1"`
}

func (uh *UserHandler) GetUser(ctx *gin.Context) {
	var req getUserRequest
	if err := ctx.ShouldBindUri(&req); err != nil {
		validationError(ctx, err)
		return
	}

	if !canAccessUser(ctx, req.ID) {
		handleAbort(ctx, domain.ErrForbidden)
		return
	}

	user, err := uh.users.GetUserByID(ctx, req.ID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	rsp := newUserResponse(user)

	handleSuccess(ctx, rsp)
}

type updateUserRequest struct {
	Name     string          `json:"name" binding:"omitempty,required" example:"John Doe"`
	Email    string          `json:"email" binding:"omitempty,required,email" example:"test@example.com"`
	Password string          `json:"password" binding:"omitempty,required,min=8" example:"12345678"`
	Role     domain.UserRole `json:"role" binding:"omitempty,required,user_role" example:"admin"`
}

func (uh *UserHandler) UpdateUser(ctx *gin.Context) {
	var req updateUserRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	idStr := ctx.Param("id")
	id, err := stringToUint64(idStr)
	if err != nil {
		validationError(ctx, err)
		return
	}

	if !canAccessUser(ctx, id) {
		handleAbort(ctx, domain.ErrForbidden)
		return
	}

	user := domain.User{
		ID:       id,
		Name:     req.Name,
		Email:    req.Email,
		Password: req.Password,
		Role:     req.Role,
	}

	updated, err := uh.users.UpdateUser(ctx, &user)
	if err != nil {
		handleError(ctx, err)
		return
	}

	rsp := newUserResponse(updated)

	handleSuccess(ctx, rsp)
}

type deleteUserRequest struct {
	ID uint64 `uri:"id" binding:"required,min=1" example:"1"`
}

// DeleteUser godoc
//
//	@Summary		Delete user
//	@Description	Deletes a user. Users can delete themselves, admins can delete any user.
//	@Tags		Users
//	@Produce	json
//	@Security	BearerAuth
//	@Param		id path int true "User ID"
//	@Success		200 {object} response
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		403 {object} errorResponse
//	@Failure		404 {object} errorResponse
//	@Router		/v1/users/{id} [delete]
func (uh *UserHandler) DeleteUser(ctx *gin.Context) {
	var req deleteUserRequest
	if err := ctx.ShouldBindUri(&req); err != nil {
		validationError(ctx, err)
		return
	}

	if !canAccessUser(ctx, req.ID) {
		handleAbort(ctx, domain.ErrForbidden)
		return
	}

	err := uh.users.DeleteUser(ctx, req.ID)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, nil)
}

func canAccessUser(ctx *gin.Context, userID uint64) bool {
	p := GetAuthPayload(ctx)
	if p == nil {
		return false
	}

	if p.Role == domain.Admin {
		return true
	}

	return p.UserID == userID
}
