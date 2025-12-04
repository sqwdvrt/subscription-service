package main

import (
	"github.com/labstack/echo/v4"
	echoSwagger "github.com/swaggo/echo-swagger"
	"log"
	"proj2/config"
	"proj2/db"
	_ "proj2/docs" // нужный импорт для swagger
	"proj2/pkg/logger"
	"proj2/subscription"
)

// @title Subscription Aggregation API
// @version 1.0
// @description REST API for managing user subscriptions and calculating total cost.

// @host localhost:8080
// @BasePath /

func main() {
	logger.Init()

	cfg := config.Load()

	pool, err := db.Connect(cfg)
	if err != nil {
		logger.Log.Fatal().Err(err).Msg("failed to connect to DB")
	}
	defer pool.Close()

	e := echo.New()

	repo := subscription.NewRepository(pool)
	service := subscription.NewService(repo)
	h := subscription.NewHandler(service)

	e.POST("/subscriptions", h.Create)
	e.GET("/subscriptions/:id", h.Get)
	e.PUT("/subscriptions/:id", h.Update)
	e.DELETE("/subscriptions/:id", h.Delete)
	e.GET("/subscriptions", h.List)
	e.GET("/subscriptions/summary", h.Summary)
	e.GET("/swagger/*", echoSwagger.WrapHandler)

	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{"status": "ok"})
	})

	log.Println("Server started on port", cfg.HTTPPort)
	e.Start(":" + cfg.HTTPPort)

}
