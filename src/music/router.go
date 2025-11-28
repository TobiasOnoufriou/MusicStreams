package music

import "github.com/gin-gonic/gin"

func SetRouter(r *gin.Engine, service *Service) {
	c := NewController(service)
	r.POST("/api/v1/music", c.Create)
	r.GET("/api/v1/music/", c.Stream)
}
