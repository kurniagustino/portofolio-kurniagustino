package handler

import (
	"net/http"
	"sync"

	"portfolio_kurnia/internal/app"

	"github.com/gofiber/fiber/v2/middleware/adaptor"
)

var (
	once    sync.Once
	handler http.Handler
)

// Handler is the Vercel serverless entry point for the Fiber app.
// The Fiber application (including database.Connect + AutoMigrate) is
// built only once per function container, not on every request.
func Handler(w http.ResponseWriter, r *http.Request) {
	once.Do(func() {
		handler = adaptor.FiberApp(app.SetupApp())
	})

	// This is needed to set the proper request path in fiber.Ctx.
	r.RequestURI = r.URL.String()

	handler.ServeHTTP(w, r)
}
