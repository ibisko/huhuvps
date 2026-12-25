// Package middleware 提供 HTTP 中间件：鉴权和跨域。
package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/gin-gonic/gin"
)

// Auth 要求请求头 Authorization: Bearer <token>，token 为空时不鉴权。
func Auth(token string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		header, want := ctx.GetHeader("Authorization"), "Bearer "+token
		if token != "" && subtle.ConstantTimeCompare([]byte(header), []byte(want)) != 1 {
			ctx.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		}
	}
}
