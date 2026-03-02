package handlers

import (
	"sso-service/internal/domain"

	"github.com/go-playground/validator/v10"
)

var UserRoleValidator validator.Func = func(fl validator.FieldLevel) bool {
	userRole := fl.Field().Interface().(domain.UserRole)

	switch userRole {
	case "admin", "client":
		return true
	default:
		return false
	}
}
