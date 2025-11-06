package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	cacheadp "github.com/mytheresa/go-hiring-challenge/internal/catalog/adapters/cache"
	dbadp "github.com/mytheresa/go-hiring-challenge/internal/catalog/adapters/db"
	httpadp "github.com/mytheresa/go-hiring-challenge/internal/catalog/adapters/http"
	catalogapp "github.com/mytheresa/go-hiring-challenge/internal/catalog/app"
	platcache "github.com/mytheresa/go-hiring-challenge/internal/platform/cache"
	database "github.com/mytheresa/go-hiring-challenge/internal/platform/database"
)

func main() {
	// Load environment variables from .env file
	if err := godotenv.Load(".env"); err != nil {
		log.Fatalf("Error loading .env file: %s", err)
	}

	// signal handling for graceful shutdown
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	// Initialize database connection
	db, close := database.New(
		os.Getenv("POSTGRES_USER"),
		os.Getenv("POSTGRES_PASSWORD"),
		os.Getenv("POSTGRES_DB"),
		os.Getenv("POSTGRES_PORT"),
	)
	defer close()

	// Initialize cache (in-memory). Can be swapped by a Redis implementation without touching use cases/handlers.
	var c platcache.Cache = platcache.NewMemory()
	cacheTTL := 5 * time.Minute

	// Wire adapters and use cases
	// Base repositories (DB)
	baseProdRepo := dbadp.NewGormProductRepository(db)
	baseCatRepo := dbadp.NewGormCategoryRepository(db)

	// Cached repositories for reads
	prodRepo := cacheadp.NewCachedProductRepository(baseProdRepo, c, cacheTTL)
	catReadRepo := cacheadp.NewCachedCategoryRepository(baseCatRepo, c, cacheTTL)

	// UoW for writes
	uow := dbadp.NewGormUnitOfWork(db)

	// Use cases
	listUC := catalogapp.NewListCatalogUseCase(prodRepo)
	detailsUC := catalogapp.NewGetProductDetailsUseCase(prodRepo)
	catListUC := catalogapp.NewListCategoriesUseCase(catReadRepo)
	catCreateUC := catalogapp.NewCreateCategoryUseCase(catReadRepo, uow)

	// Handlers
	catalogHandler := httpadp.NewCatalogHandler(listUC)
	productDetailsHandler := httpadp.NewProductDetailsHandler(detailsUC)
	categoriesListHandler := httpadp.NewCategoriesListHandler(catListUC)
	categoriesCreateHandler := httpadp.NewCategoriesCreateHandler(catCreateUC)

	// Set up routing
	mux := http.NewServeMux()
	mux.Handle("GET /catalog", catalogHandler)
	mux.Handle("GET /catalog/{code}", productDetailsHandler)
	mux.Handle("GET /categories", categoriesListHandler)
	mux.Handle("POST /categories", categoriesCreateHandler)

	// Set up the HTTP server
	srv := &http.Server{
		Addr:    fmt.Sprintf("localhost:%s", os.Getenv("HTTP_PORT")),
		Handler: mux,
	}

	// Start the server
	go func() {
		log.Printf("Starting server on http://%s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %s", err)
		}

		log.Println("Server stopped gracefully")
	}()

	<-ctx.Done()
	log.Println("Shutting down server...")
	srv.Shutdown(ctx)
	stop()
}
