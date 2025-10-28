package main

import (
	"log"

	"github.com/go_auth_service/src/internal/adapter/http/handler"
	"github.com/go_auth_service/src/internal/adapter/http/router"
	"github.com/go_auth_service/src/internal/infrastructure/database"
	"github.com/go_auth_service/src/internal/infrastructure/postgresql"
	"github.com/go_auth_service/src/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

func main() {
	db, err := database.NewPostgreSQL()
	if err != nil {
		log.Fatalf("❌ Cannot connect to database: %v", err)
	}
	defer db.Close()

	authRepository := postgresql.NewRolePGRepository(db)
	authUseCase := usecase.NewAuthUseCase(authRepository)
	authHandler := handler.NewAuthHandler(authUseCase)

	app := fiber.New()

	router.AuthRouters(app, authHandler)

	log.Fatal(app.Listen(":3002"))
}
