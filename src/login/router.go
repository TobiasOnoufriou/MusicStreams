package login

import (
	"music/src/database"

	"github.com/gin-gonic/gin"
)

func SetRouter(r *gin.Engine, service *Service, db *database.Database) {
	c := NewController(service, db)

	r.POST("api/v1/login", c.Login)
	r.POST("api/v1/register", c.Create)
}
