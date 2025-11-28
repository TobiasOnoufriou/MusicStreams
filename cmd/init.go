package cmd

import (
	"log"
	"music/src/music"

	"github.com/gin-gonic/gin"
)

func InitRoutes() {
	config := NewConfig()
	//fmt.Print(config.Database.Host) // TODO: Remove when has functinality
	db := NewDatbase(config.Config)

	deps := NewDependencies(db)

	r := gin.Default()

	music.SetRouter(r, deps.GetMusic())

	if err := r.Run(); err != nil {
		log.Fatalf("Error running gin router %w", err)
	}
}
