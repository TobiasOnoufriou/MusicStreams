package music

import (
	"context"
	"io"
	"mime/multipart"
	"music/src/database"
	"music/src/models"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	uuid "github.com/jackc/pgx/pgtype/ext/gofrs-uuid"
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

func (s *Service) UploadMusicFile(ctx context.Context, f *multipart.FileHeader) bool {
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

	// Do an os.Stat so file doesn't get overwritten.

	err = os.WriteFile(f.Filename, byteData, 0644)
	if err != nil {
		return false
	}

	m := &models.Music{
		UserID:         uuid.UUID{},
		MusicReference: f.Filename,
	}

	s.db.InsertMusic(m)

	// The filename will probably want written to the database, with real name and serverside name.
	// So far this should save locally I think

	return true
}
