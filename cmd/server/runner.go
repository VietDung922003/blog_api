package main

import (
	"blog-api/internal/infra/app"
	"blog-api/internal/infra/config"
	"blog-api/internal/infra/db"
	"log"

	"github.com/joho/godotenv"
)



func main() {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("file env not found")
	}

	if err:= db.InitDB(); err != nil {
		log.Fatal("unable to connect to db")
	}
	log.Println("Connect to database successful")

	application := app.NewApplication()
	cfg := config.NewConfig()
	log.Printf("Server running on port %s\n", cfg.Server.Port)
	if err := application.Run(":" + cfg.Server.Port); err !=nil {
		log.Fatal(err)
	}
}