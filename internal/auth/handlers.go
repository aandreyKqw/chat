package auth

import (
	"database/sql"
	register "gin-project/internal/service/func/authHandlers/register"
	"gin-project/internal/service/func/authHandlers/verification"
	middlewareAuth "gin-project/internal/service/middleware"

	"github.com/gin-gonic/gin"
)

func AuthHandlers(router *gin.Engine, db *sql.DB) {
	v1 := router.Group("v1")
	{
		v1.GET("/registration", func(ctx *gin.Context) {
			ctx.HTML(200, "registration.html", gin.H{
				"newauth": "true",
			})
		})

		v1.POST("/registration", func(ctx *gin.Context) {
			pass := ctx.PostForm("fpass")
			pass2 := ctx.PostForm("fpass2")
			email := ctx.PostForm("femail")
			if err := register.CheckDataFromUser(pass, pass2, email, db); err != nil {
				ctx.HTML(200, "registration.html", gin.H{
					"error": err.Error(),
				})
			} else {
				ctx.HTML(200, "registration.html", gin.H{
					"succses": "true"})
			}
		})

	}
	v1.GET("/start", func(ctx *gin.Context) {
		ctx.HTML(200, "verification.html", gin.H{
			"verification": "true",
		})
	})

	v1.POST("/start", func(ctx *gin.Context) {
		email := ctx.PostForm("fmailFromAuth")
		epass := ctx.PostForm("fpassFromAuth")
		if err := verification.VerificationOnService(email, epass, db); err != nil {
			ctx.HTML(200, "verification.html", gin.H{
				"verFalse": err.Error(),
			})
		} else {
			//TODO: потом добавить redis для хранения сессий + переделать значение куки добавить генерацию
			ctx.SetCookie("Session", "user_id_123", 3600, "/", "", false, true)
			ctx.HTML(200, "verification.html", gin.H{
				"succses": "true",
			})
		}
	})

	v1.GET("/", func(ctx *gin.Context) {
		ctx.Redirect(301, "/start")
	})

	v2 := router.Group("v2")
	v2.Use(middlewareAuth.AuthMiddleware())
	v2.GET("/startpage", func(ctx *gin.Context) {
		ctx.HTML(200, "startpage.html", gin.H{})
	})
}
