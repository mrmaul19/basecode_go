package main

import (
	"log"

	"go-fiber-crud/configs"
	"go-fiber-crud/internal/delivery/http"
	"go-fiber-crud/internal/infrastructure"
	"go-fiber-crud/internal/middleware"
	"go-fiber-crud/internal/repository"
	"go-fiber-crud/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

func main() {
	cfg := configs.LoadConfig()

	db, _ := infrastructure.NewPostgres(cfg)

	repo := repository.NewUserRepository(db)
	uc := usecase.NewUserUsecase(repo)
	handler := http.NewUserHandler(uc)

	app := fiber.New()

	app.Post("/register", handler.Register)
	app.Post("/login", handler.Login)
	app.Post("/refresh", handler.Refresh)

	// protected
	api := app.Group("/api", middleware.AuthMiddleware)
	api.Get("/me", handler.Me)

	log.Fatal(app.Listen(":" + cfg.AppPort))
}
