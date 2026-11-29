package routes

import (
	"example.com/rest-api/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)    //waiting for req
	server.GET("/events/:id", getEvent) //fetches dynamic eventIDs (changes)

	authenticated := server.Group("/")          //grouping important funcs
	authenticated.Use(middlewares.Authenticate) //now middleware is checked first before below 3
	authenticated.POST("/events", middlewares.Authenticate, createEvent)
	authenticated.PUT("/events/:id", updateEvents) //updates
	authenticated.DELETE("/events/:id", deleteEvent)
	authenticated.POST("/events/:id/register", registerForEvent)
	authenticated.DELETE("/events/:id/register", cancelRegistration)

	server.POST("/signup", signup)
	server.POST("/login", login)
}
