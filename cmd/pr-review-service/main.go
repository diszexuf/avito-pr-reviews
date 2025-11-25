package main

import (
	"avito-pr-reviews/internal/api"
	"avito-pr-reviews/internal/config"
	"avito-pr-reviews/internal/handlers"
	"avito-pr-reviews/internal/migrate"
	"avito-pr-reviews/internal/repository"
	"avito-pr-reviews/internal/service"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"log"
	"time"
)

func main() {
	cfg := config.Load()
	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		log.Fatalln(err)
	}

	db.SetMaxOpenConns(150)
	db.SetMaxIdleConns(30)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(10 * time.Minute)

	if err := migrate.RunMigrations(db.DB, "./migrations"); err != nil {
		log.Fatalln("Migration failed:", err)
	}

	defer func(db *sqlx.DB) {
		err := db.Close()
		if err != nil {
			log.Fatalln(err)
		}
	}(db)

	log.Println("Successfully connected to DB")

	teamRepository := repository.NewTeamRepository(db)
	userRepository := repository.NewUserRepository(db)
	prRepository := repository.NewPRRepository(db)

	teamService := service.NewTeamService(teamRepository)
	userService := service.NewUserService(userRepository, prRepository)
	prService := service.NewPRService(prRepository, userRepository)

	teamHandlers := handlers.NewTeamHandlers(teamService)
	userHandlers := handlers.NewUserHandlers(userService)
	prHandlers := handlers.NewPRHandlers(prService)

	router := handlers.NewRouter(teamHandlers, userHandlers, prHandlers)
	r := gin.Default()

	api.RegisterHandlers(r, api.NewStrictHandler(router, nil))
	log.Println("Server is running")
	log.Fatal(r.Run(":" + cfg.ServerPort))
}
