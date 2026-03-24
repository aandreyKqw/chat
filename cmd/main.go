package main

import (
	"gin-project/internal/auth"
	"gin-project/internal/db"
	"net/http"

	"github.com/gin-gonic/gin"
)

func main() {
	router := gin.Default()
	router.LoadHTMLGlob("../web/templates/*")
	db := db.Connect()
	auth.AuthHandlers(router, db)
	server := http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	server.ListenAndServe()
}
