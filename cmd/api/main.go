package main

import (
	"database/sql"
	"fmt"
	"log"
	"rest-api-events/internal/database"
	"rest-api-events/internal/env"

	_ "github.com/go-sql-driver/mysql"
	_ "github.com/joho/godotenv/autoload"
)

type application struct {
	port      int
	jwtSecret string
	models    database.Models
}

func main() {
	dbUrl := env.GetEnvString("DB_URL", "root:@tcp(localhost:3306)/rest_api_events")

	fmt.Println(dbUrl)

	db, err := sql.Open("mysql", dbUrl)

	if err != nil {
		log.Fatal(err)
	}

	defer db.Close()

	models := database.NewModels(db)
	app := &application{
		port:      env.GetEnvInt("PORT", 8080),
		jwtSecret: env.GetEnvString("JWT_SECRET", "some-secret-123456"),
		models:    models,
	}

	if err := app.serve(); err != nil {
		log.Fatal(err)
	}
}
