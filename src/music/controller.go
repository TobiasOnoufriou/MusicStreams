package music

import (
	"music/src/database"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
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

// Create this will create a new music file to be uploaded to the
func (c Controller) Create(ctx *gin.Context) {
	file, err := ctx.FormFile("audio-file")
	if err != nil {
		ctx.AbortWithStatus(http.StatusInternalServerError)
	}

	status := c.s.UploadMusicFile(ctx, file)
	if !status {
		ctx.String(http.StatusBadRequest, "File Failed Uploading")
		return
	}
	ctx.String(http.StatusOK, "File Uploaded")
}

func (c Controller) GetAll(ctx *gin.Context) {
	music := c.s.GetMany(ctx)
	ctx.JSON(http.StatusOK, music)
}

// Stream ...
func (c Controller) Stream(ctx *gin.Context) {
	id := ctx.Param("id")
	musicID, err := uuid.Parse(id)
	if err != nil {
		ctx.AbortWithStatus(http.StatusBadRequest)
	}

	url := c.s.Stream(ctx, musicID)
	ctx.JSON(http.StatusOK, gin.H{
		"url": url,
	})
}
