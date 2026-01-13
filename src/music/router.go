package music

import (
	"music/src/database"

	"github.com/gin-gonic/gin"
)

func SetRouter(r *gin.RouterGroup, service *Service, db *database.Database) {
	c := NewController(service, db)
	r.POST("music", c.Create)
	r.GET("music", c.GetAll)
	r.GET("music/:id", c.Stream)

}
