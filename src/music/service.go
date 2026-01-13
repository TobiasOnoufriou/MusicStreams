package music

import (
	"io"
	"mime/multipart"
	"music/src/database"
	"music/src/models"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
)

type Service struct {
	db *database.Database
	// TODO: Add database handler.
}

func NewService(db *database.Database) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) UploadMusicFile(ctx *gin.Context, f *multipart.FileHeader) bool {
	file, err := f.Open()
	if err != nil {
		return false
	}

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("eu-west-1"))
	if err != nil {
		return false
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
		o.BaseEndpoint = aws.String("http://localhost:4566")
	})

	byteData, err := io.ReadAll(file)
	if err != nil {
		return false
	}

	// Generate a random key to parse into the database
	defer file.Close()
	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String("music-storage"),
		Key:    aws.String(f.Filename),
		Body:   file,
	})

	if err != nil {
		return false
	}

	err = os.WriteFile(f.Filename, byteData, 0644)
	if err != nil {
		return false
	}

	userID := ctx.GetString("user_id")
	user := s.db.GetUserByAuthID(userID)
	// TODO: Handle no user being returned

	m := &models.Music{
		UserID:         user.UserID,
		MusicReference: f.Filename,
	}

	s.db.InsertMusic(m)

	return true
}
