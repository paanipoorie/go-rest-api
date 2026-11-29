package routes

import (
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)    //waiting for req
	server.GET("/events/:id", getEvent) //fetches dynamic eventIDs (changes)
	server.POST("/events", createEvent)
	server.PUT("/events/:id", updateEvents) //updates
	server.DELETE("/events/:id", deleteEvent)
	server.POST("/signup", signup)
	server.POST("/login", login)
}
