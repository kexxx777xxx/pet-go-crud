package main

import (
	"go-tutorial/internal/user"

	"github.com/gin-gonic/gin"
)

func main() {
	store := user.NewStore()
	h := user.NewHandler(store)
	r := gin.Default()

	users := r.Group("/users")
	{
		users.POST("", h.Create)
		users.GET("", h.GetCollection)
		users.GET("/:id", h.Get)
		users.PUT("/:id", h.Update)
		users.DELETE("/:id", h.Delete)
	}

	r.Run(":8080")
}
