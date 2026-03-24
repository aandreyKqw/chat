package middlewareAuth

import (
	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		_, err := ctx.Cookie("Session")
		if err != nil {
			ctx.Redirect(302, "/v1/start")
			ctx.Abort()
			return
		} else {
			ctx.Next()
		}
	}
}
