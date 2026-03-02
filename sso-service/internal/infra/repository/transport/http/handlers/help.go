package handlers

import (
	"strconv"

	"sso-service/internal/domain"

	"github.com/gin-gonic/gin"
)

func stringToUint64(str string) (uint64, error) {
	num, err := strconv.ParseUint(str, 10, 64)

	return num, err
}

const ContextAuthPayloadKey = "auth_payload"

func GetAuthPayload(ctx *gin.Context) *domain.TokenPayload {
	v, ok := ctx.Get(ContextAuthPayloadKey)
	if !ok {
		return nil
	}
	p, _ := v.(*domain.TokenPayload)
	return p
}

func toMap(m meta, data any, key string) map[string]any {
	return map[string]any{
		"meta": m,
		key:    data,
	}
}
