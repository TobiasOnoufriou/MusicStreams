package music

import (
	"music/src/database"

	"github.com/gin-gonic/gin"
)

func SetRouter(r *gin.Engine, service *Service, db *database.Database) {
	c := NewController(service, db)
	r.POST("/api/v1/music", c.Create)
	r.GET("/api/v1/music/", c.Stream)
}
