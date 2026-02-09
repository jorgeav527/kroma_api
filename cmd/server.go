package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	_ "github.com/jorgeav527/kroma_api/docs"
	echoSwagger "github.com/swaggo/echo-swagger"
)

// @title Swagger Example API
// @version 1.0
// @description This is a sample server Petstore server.
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host petstore.swagger.io
// @BasePath /v2
func main() {
	// Decide the level based on Environment Variable
	logLevel := slog.LevelInfo
	if os.Getenv("MODE") == "DEBUG" {
		logLevel = slog.LevelDebug
	}

	// Setup the Handler with those options
	opts := &slog.HandlerOptions{
		Level: logLevel,
	}

	// Create the logger slog (JSON is best for production)
	// Create the logger and set it as default
	logger := slog.New(slog.NewJSONHandler(os.Stdout, opts))
	slog.SetDefault(logger)

	e := echo.New()

	// Recover FIRST - The safety net for everything
	e.Use(middleware.Recover())

	// Generate the request
	e.Use(middleware.RequestID())

	// CORS third
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		// In production, you specify your domain. In dev, you might use localhost.
		AllowOrigins: []string{"http://localhost:3000", "https://yourdomain.com"},
		AllowMethods: []string{http.MethodGet, http.MethodPut, http.MethodPost, http.MethodDelete},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))

	// Use the slog-specific middleware
	// This ensures your request logs also use slog format
	e.Use(middleware.RequestLoggerWithConfig(middleware.RequestLoggerConfig{
		LogStatus:    true,
		LogHeaders:   []string{"User-Agent", "Content-Type"},
		LogURI:       true,
		LogMethod:    true,
		LogLatency:   true,
		LogRequestID: true,
		LogRemoteIP:  true,
		LogHost:      true,
		LogError:     true,
		LogValuesFunc: func(c echo.Context, l middleware.RequestLoggerValues) error {
			// Initialize the map
			headerMap := make(map[string]string)
			// Inline check for User-Agent
			if vals, ok := l.Headers["User-Agent"]; ok && len(vals) > 0 {
				headerMap["User-Agent"] = vals[0]
			}
			// Inline check for Content-Type
			if vals, ok := l.Headers["Content-Type"]; ok && len(vals) > 0 {
				headerMap["Content-Type"] = vals[0]
			}

			attrs := []any{
				"status", l.Status,
				"headers", headerMap,
				"uri", l.URI,
				"method", l.Method,
				"latency", l.Latency,
				"request-id", l.RequestID,
				"host", l.Host,
				"ip", l.RemoteIP,
			}

			// Logic for choosing the Log Level
			switch {
			case l.Method == http.MethodOptions:
				// Catch the CORS preflight first
				slog.Debug("cors preflight", attrs...)
			case l.Status >= 500:
				// Server Errors
				slog.Error("request error", append(attrs, "err", l.Error)...)
			case l.Status >= 400:
				// Client Errors (Bad Request, Unauthorized, Not Found)
				slog.Warn("request warning", attrs...)
			case l.URI == "/checkhealth":
				// Maybe you want health checks to be DEBUG so they don't clog your production logs
				slog.Debug("health check", attrs...)
			default:
				// Standard successful requests (200, 201, 301)
				slog.Info("request", attrs...)
			}
			return nil
		},
	}))

	// Routes
	e.GET("/", hello)
	e.GET("/swagger/*", echoSwagger.WrapHandler)
	e.GET("/checkhealth", checkhealth)

	// 3. Use slog for startup errors
	if err := e.Start(":8080"); err != nil && err != http.ErrServerClosed {
		slog.Error("failed to start server", "error", err)
	}
}

// @Summary Hello World
// @Description Basic Hello endpoint
// @Success 200 {string} string "Hello, World!"
// @Router / [get]
func hello(c echo.Context) error {
	return c.String(http.StatusOK, "Hello, World! with")
}

// @Summary Checkhealth
// @Description Basic checkhealth endpoint
// @Success 200 {string} string "Ok"
// @Router /checkhealth [get]
func checkhealth(c echo.Context) error {
	return c.String(http.StatusOK, "Ok")
}
