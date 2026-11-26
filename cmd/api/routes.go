package main

import (
	"github.com/gin-gonic/gin"
	"github.com/ndemco/fantasy-draft-assistant/internal/auth"
)

func newRouter(authService *auth.Service, p pages) *gin.Engine {
	router := gin.Default()

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	router.GET("/", func(c *gin.Context) {
		p.render(c, 200, "signup", nil)
	})

	v1 := router.Group("/v1")
	v1.POST("/signup", authService.SignUpHandler)
	v1.POST("/login", authService.LoginHandler)
	v1.POST("/logout", authService.LogoutHandler)

	authorized := v1.Group("/")
	authorized.Use(authService.RequireAuth())
	authorized.GET("/me", authService.MeHandler)

	webAuthorized := router.Group("/")
	webAuthorized.Use(authService.RequireAuth())
	webAuthorized.GET("/home", func(c *gin.Context) {
		account := auth.AccountFromContext(c)
		p.render(c, 200, "home", account)
	})

	return router
}
