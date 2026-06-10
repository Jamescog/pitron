package main

import (
	"log"
	"os"

	"github.com/gofiber/contrib/v3/swaggerui"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
	"github.com/joho/godotenv"

	"github.com/Jamescog/pitron/internal/auth"
	"github.com/Jamescog/pitron/internal/database"
	"github.com/Jamescog/pitron/internal/middleware"
	"github.com/Jamescog/pitron/internal/tasks"

	_ "github.com/Jamescog/pitron/docs"
)

//	@title			Pitron API
//	@version		1.0
//	@description	Task management API with JWT authentication.
//	@host			localhost:8080
//	@BasePath		/
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
//	@name						Authorization
//	@description				Enter "Bearer <token>"

func main() {
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET is required")
	}

	dbPath := os.Getenv("SQLITE_DB_FILE_PATH")
	if dbPath == "" {
		dbPath = "pitron.db"
	}

	db, err := database.Connect(dbPath)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()

	app := fiber.New()

	app.Use(cors.New())

	cfg := swaggerui.Config{
		BasePath: "/",
		FilePath: "./docs/swagger.json",
		Path:     "docs",
		Title:    "Pitron API Documentation",
	}

	app.Use(swaggerui.New(cfg))

	authRepo := auth.NewRepository(db)
	authService := auth.NewService(authRepo, jwtSecret)
	authHandler := auth.NewHandler(authService)

	taskRepo := tasks.NewRepository(db)
	taskService := tasks.NewService(taskRepo)
	taskHandler := tasks.NewHandler(taskService)

	api := app.Group("/api")
	api.Post("/register", authHandler.Register)
	api.Post("/login", authHandler.Login)

	tasksGroup := api.Group("/tasks", middleware.Auth(jwtSecret))
	tasksGroup.Post("/", taskHandler.Create)
	tasksGroup.Get("/", taskHandler.List)
	tasksGroup.Put("/:id", taskHandler.Update)
	tasksGroup.Delete("/:id", taskHandler.Delete)

	log.Fatal(app.Listen(":" + port))
}
