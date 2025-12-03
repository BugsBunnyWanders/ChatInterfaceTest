package http

import (
	"database/sql"

	"github.com/gin-gonic/gin"
	"github.com/saswat/ghltestround1/internal/http/handlers"
	"github.com/saswat/ghltestround1/internal/models"
	"github.com/saswat/ghltestround1/internal/repositories"
)

type Router struct {
	messageHandler handlers.MessageHandler
}

func NewRouter(db *sql.DB) *gin.Engine {
	messageHandler := handlers.NewMessageHandler(repositories.NewMessageRepository(db))
	r := gin.Default()

	r.POST("/messages", func(c *gin.Context) {
		var message models.Message
		if err := c.ShouldBindJSON(&message); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}

		if err := messageHandler.SaveMessage(c.Request.Context(), &message); err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}

		c.Status(204)
	})

	r.GET("/messages/:id", func(c *gin.Context) {
		id := c.Param("id")
		message, err := messageHandler.GetMessageByID(c.Request.Context(), id)
		if err != nil {
			c.JSON(500, gin.H{"error": err.Error()})
			return
		}
		c.JSON(200, message)
	})

	return r
}
