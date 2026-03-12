package server

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	repo "github.com/sikozonpc/ecom/internal/adapters/postgresql/sqlc"
	"github.com/sikozonpc/ecom/internal/middleware"
	"github.com/sikozonpc/ecom/internal/orders"
	"github.com/sikozonpc/ecom/internal/products"
	"github.com/sikozonpc/ecom/internal/response"
)

// Mount registers all application routes and middleware and returns the handler.
func (app *Application) Mount() http.Handler {
	r := chi.NewRouter()

	// ── Global middleware ──────────────────────────────────────────────────────
	r.Use(chimiddleware.RequestID)              // unique request ID for tracing
	r.Use(chimiddleware.RealIP)                 // use X-Forwarded-For as RemoteAddr
	r.Use(middleware.RequestLogger(app.Logger)) // structured request logging
	r.Use(chimiddleware.Recoverer)              // recover from panics gracefully
	r.Use(chimiddleware.Timeout(60 * time.Second))

	// ── Routes ─────────────────────────────────────────────────────────────────
	r.Get("/health", app.healthCheckHandler)

	// Products
	productService := products.NewService(repo.New(app.DB))
	productHandler := products.NewHandler(productService)
	r.Get("/products", productHandler.ListProducts)

	// Orders
	orderService := orders.NewService(repo.New(app.DB), app.DB)
	ordersHandler := orders.NewHandler(orderService)
	r.Post("/orders", ordersHandler.PlaceOrder)

	return r
}

func (app *Application) healthCheckHandler(w http.ResponseWriter, r *http.Request) {
	response.JSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
