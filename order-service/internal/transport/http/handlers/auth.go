package handlers

import (
	"order-service/internal/service"

	"github.com/gin-gonic/gin"
)

const (
	ContextAuthUserIDKey = "auth_user_id"
	ContextAuthRoleKey   = "auth_role"
	RoleAdmin            = "admin"
	RoleClient           = "client"
)

func GetAuthUserID(ctx *gin.Context) uint64 {
	v, ok := ctx.Get(ContextAuthUserIDKey)
	if !ok {
		return 0
	}
	id, _ := v.(uint64)
	return id
}

func GetAuthRole(ctx *gin.Context) string {
	v, ok := ctx.Get(ContextAuthRoleKey)
	if !ok {
		return ""
	}
	role, _ := v.(string)
	return role
}

func RequireAdmin(ctx *gin.Context) bool {
	if GetAuthRole(ctx) != RoleAdmin {
		handleAbort(ctx, service.ErrForbidden)
		return false
	}
	return true
}
