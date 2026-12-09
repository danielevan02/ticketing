package router

import (
	"net/http"

	"ticketing-api/internal/ticket"

	"github.com/gin-gonic/gin"
)

func New(ticketHandler *ticket.Handler) *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context){
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	{
		tickets := v1.Group("/tickets")
		{
			tickets.GET("", ticketHandler.List)
			tickets.GET("/:id", ticketHandler.GetById)
			tickets.POST("", ticketHandler.Create)
			tickets.PATCH("/:id", ticketHandler.Update)
			tickets.DELETE("/:id", ticketHandler.Delete)
		}
	}

	return r
}