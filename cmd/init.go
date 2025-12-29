package cmd

import (
	"fmt"
	"log"
	"music/src/auth"
	"music/src/music"

	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func InitRoutes() {
	config := NewConfig()
	//fmt.Print(config.Database.Host) // TODO: Remove when has functinality
	db := NewDatbase(config.sql)

	_, err := auth.New(config.auth)
	if err != nil {
		fmt.Errorf("Error setting up auth", err)
	}

	deps := NewDependencies(db)

	// What's happening here?
	cookie.NewStore()

	r := gin.Default()

	// r.Use(sessions.Session(""))

	music.SetRouter(r, deps.GetMusic(), db)

	if err := r.Run(); err != nil {
		log.Fatalf("Error running gin router %w", err)
	}
}
