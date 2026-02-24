package main

import (
	"Service/internal/api"
	"Service/internal/auth"
	"Service/internal/clients"
	"Service/internal/config"
	"Service/internal/domain"
	"Service/internal/repository"
	"Service/internal/services"
	"log/slog"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	if err := godotenv.Load(); err != nil {
		slog.Warn(".env файл не найден, будут использованы переменные среды")
	}

	cfg := config.MustLoad()
	slog.Info("Config loaded", "env", cfg.Env, "proxmox_url", cfg.ProxmoxURL, "port", cfg.HTTPServer.Address)

	db, err := gorm.Open(postgres.Open(cfg.Database.DSN()), &gorm.Config{})
	if err != nil {
		slog.Error("Cannot connect to database", "error", err)
		return
	}

	if err := migrateDatabase(db); err != nil {
		slog.Error("Failed to migrate database", "error", err)
		return
	}
	slog.Info("Database migrated successfully")

	repo := repository.New(db)
	jwtService := auth.New(cfg.JWTSecret)
	proxmoxClient := clients.New(cfg.ProxmoxURL)
	wsService := services.NewWorkspaceService(proxmoxClient, jwtService, repo)
	api.SetWorkspaceService(wsService)
	router := gin.Default()

	router.GET("/", api.HandleRoot)
	router.GET("/home", api.HandleHome)
	router.GET("/health", api.HandleHealth)
	router.POST("/api/auth/login", api.HandleLogin)

	// middleware для защищённых маршрутов
	protected := router.Group("/api")
	protected.Use(jwtService.Middleware())
	{
		protected.GET("/vms", api.HandleGetVMs)
		protected.POST("/vms/:id/start", api.HandleStartVM)
		protected.POST("/vms/:id/stop", api.HandleStopVM)
		protected.GET("/quota", api.HandleGetQuota)
	}

	slog.Info("Starting server on", "address", cfg.HTTPServer.Address)

	if err := router.Run(cfg.HTTPServer.Address); err != nil {
		slog.Error("Error running HTTP server", "error", err)
	}
}

func migrateDatabase(db *gorm.DB) error {
	// Таблицы проверяются и создаются только если их нет
	tables := []interface{}{
		&domain.Session{},
		&domain.Quota{},
		&domain.User{},
		&domain.VMAccess{},
		&domain.AuditLog{},
	}

	for _, table := range tables {
		if !db.Migrator().HasTable(table) {
			if err := db.Migrator().CreateTable(table); err != nil {
				return err
			}
		} else {
			// Если таблица есть, то безопасно добавить новые колонки
			if err := db.AutoMigrate(table); err != nil {
				return err
			}
		}
	}

	return nil
}
