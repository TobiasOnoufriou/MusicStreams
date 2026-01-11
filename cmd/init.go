package cmd

import (
	"fmt"
	"log"
	"music/src/auth"
	"music/src/login"
	"music/src/music"
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func InitRoutes() {
	config := NewConfig()
	//fmt.Print(config.Database.Host) // TODO: Remove when has functinality
	db := NewDatbase(config.Database)

	auth, err := auth.New(config.Auth)
	if err != nil {
		fmt.Errorf("Error setting up auth %v", err)
	}

	deps := NewDependencies(db, auth)

	store := cookie.NewStore([]byte(""))
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400 * 7,
		Secure:   false, // Set to true in prod
		SameSite: http.SameSiteLaxMode,
	})

	r := gin.Default()
	r.Use(sessions.Sessions("music-store", store))

	r.GET("/check", func(c *gin.Context) {
		session := sessions.Default(c)
		if profile := session.Get("profile"); profile == nil {
			c.JSON(401, gin.H{"error": "not authenticated"})
			return
		}
	})

	music.SetRouter(r, deps.GetMusic(), db)
	login.SetRouter(r, deps.GetLogin(), db)

	if err := r.Run(); err != nil {
		log.Fatalf("Error running gin router %w", err)
	}
}
