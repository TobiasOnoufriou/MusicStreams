package music

import (
	"github.com/gin-gonic/gin"
)

type Controller struct {
	s *Service
}

func NewController(s *Service) *Controller {
	return &Controller{
		s: s,
	}
}

// Create this will create a new music file to be uploaded to the
func (c Controller) Create(ctx *gin.Context) {
	c.s.UploadMusicFile()
	// In here we want to implement uploading a music file. to an S3 bucket and then pulling it out.
}

// Stream ...
func (c Controller) Stream(ctx *gin.Context) {

}
