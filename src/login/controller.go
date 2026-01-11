package login

import (
	"music/src/database"
	"music/src/viewmodels"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Controller struct {
	db *database.Database
	s  *Service
}

func NewController(s *Service, db *database.Database) *Controller {
	return &Controller{
		s:  s,
		db: db,
	}
}

func (c Controller) Login(ctx *gin.Context) {
	var req viewmodels.User

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request formation",
			"details": err.Error(),
		})
		return
	}

	c.s.Login(ctx, req)
	//return // Success
}

func (c Controller) Create(ctx *gin.Context) {
	var req viewmodels.User

	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid request formation",
			"details": err.Error(),
		})
		return
	}

	c.s.Register(ctx, req)

}
