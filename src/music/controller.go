package music

import (
	"music/src/database"
	"net/http"

	"github.com/gin-contrib/sessions"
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

// Create this will create a new music file to be uploaded to the
func (c Controller) Create(ctx *gin.Context) {
	sessions := sessions.Default(ctx)

	if sessions.Get("profile") == nil {
		ctx.Redirect(http.StatusSeeOther, "/")
		return
	}

	file, err := ctx.FormFile("audio-file")
	if err != nil {
		// Do some ctx. error shit.
	}

	status := c.s.UploadMusicFile(ctx, file)
	// In here we want to implement uploading a music file. to an S3 bucket and then pulling it out.
	if !status {
		ctx.String(http.StatusBadRequest, "File Failed Uploading")
		return
	}
	ctx.String(http.StatusOK, "File Uploaded")
	return
}

// Stream ...
func (c Controller) Stream(ctx *gin.Context) {

}
