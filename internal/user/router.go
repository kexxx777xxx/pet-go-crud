package user

import "github.com/gin-gonic/gin"

func SetupRouter(engine *gin.Engine, h *Handler) {
	users := engine.Group("/users")
	{
		users.POST("", h.Create)
		users.GET("", h.GetCollection)
		users.GET("/:id", h.Get)
		users.PUT("/:id", h.Update)
		users.DELETE("/:id", h.Delete)
	}
}
