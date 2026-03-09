package handlers

import (
	"sso-service/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	auth *service.AuthService
}

func NewAuthHandler(auth *service.AuthService) *AuthHandler {
	return &AuthHandler{auth: auth}
}

type registerRequest struct {
	Name     string `json:"name" binding:"required" example:"John Doe"`
	Email    string `json:"email" binding:"required,email" example:"test@example.com"`
	Password string `json:"password" binding:"required,min=8" example:"12345678" minLength:"8"`
}

func (ah *AuthHandler) Register(ctx *gin.Context) {
	var req registerRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	access, refresh, err := ah.auth.Register(ctx, req.Name, req.Email, req.Password)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, newTokenPairResponse(access, refresh))
}

type loginRequest struct {
	Email    string `json:"email" binding:"required,email" example:"test@example.com"`
	Password string `json:"password" binding:"required,min=8" example:"12345678" minLength:"8"`
}

func (ah *AuthHandler) Login(ctx *gin.Context) {
	var req loginRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	access, refresh, err := ah.auth.Login(ctx, req.Email, req.Password)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, newTokenPairResponse(access, refresh))
}

type refreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// Refresh godoc
//
//	@Summary		Refresh access token
//	@Description	Exchanges a valid refresh token for a new access token.
//	@Tags		Auth
//	@Accept		json
//	@Produce	json
//	@Param		request body refreshRequest true "Refresh request"
//	@Success		200 {object} response{data=authResponse}
//	@Failure		400 {object} errorResponse
//	@Failure		401 {object} errorResponse
//	@Failure		500 {object} errorResponse
//	@Router		/v1/auth/refresh [post]
func (ah *AuthHandler) Refresh(ctx *gin.Context) {
	var req refreshRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		validationError(ctx, err)
		return
	}

	access, err := ah.auth.RefreshAccess(ctx, req.RefreshToken)
	if err != nil {
		handleError(ctx, err)
		return
	}

	handleSuccess(ctx, newAccessResponse(access))
}
