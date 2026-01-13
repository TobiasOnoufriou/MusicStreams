package music

import (
	"io"
	"mime/multipart"
	"music/src/database"
	"music/src/models"
	"music/src/viewmodels"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Service struct {
	db *database.Database
}

func NewService(db *database.Database) *Service {
	return &Service{
		db: db,
	}
}

func (s *Service) GetMany(ctx *gin.Context) []*viewmodels.Music {
	var musicVm []*viewmodels.Music
	userID := ctx.GetString("user_id")
	user := s.db.GetUserByAuthID(userID)

	music := s.db.GetMusicByUserID(user.UserID)

	for _, m := range music {
		mv := &viewmodels.Music{
			MusicReference: m.MusicReference,
		}

		musicVm = append(musicVm, mv)
	}

	return musicVm
}

func (s *Service) Stream(ctx *gin.Context, musicID uuid.UUID) string {
	m := s.db.GetMusicByMusicID(musicID)
	if m == nil {
		return ""
	}

	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion("eu-west-1"))
	if err != nil {
		return ""
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.UsePathStyle = true
		o.BaseEndpoint = aws.String("http://localhost:4566")
	})

	presignClient := s3.NewPresignClient(client)
	presignedUrl, err := presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String("music-storage"),
		Key:    aws.String(m.MusicReference),
	})
	s3.WithPresignExpires(time.Minute * 15)

	if err != nil {
		return ""
	}

	return presignedUrl.URL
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
