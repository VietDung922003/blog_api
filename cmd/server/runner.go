package main

import (
	"blog-api/internal/infra/app"
	"blog-api/internal/infra/db"
	"log"

	"github.com/joho/godotenv"
)



func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("file env not found")
	}

	if err:= db.InitDB(); err != nil {
		log.Fatal("unable to connect to db")
	}
	log.Println(db.DB)

	application := app.NewApplication()
	if err := application.Run(":8080"); err !=nil {
		log.Fatal(err)
	}
}