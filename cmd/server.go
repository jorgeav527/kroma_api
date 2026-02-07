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
	// Setup slog (JSON is best for production)
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	e := echo.New()

	// Generate the request
	e.Use(middleware.RequestID())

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
			if l.Error != nil {
				slog.Error("request error",
					"status", l.Status,
					"headers", headerMap,
					"uri", l.URI,
					"method", l.Method,
					"latency", l.Latency,
					"request-id", l.RequestID,
					"ip", l.RemoteIP,
					"host", l.Host,
					"err", l.Error,
				)
			} else {
				slog.Info("request",
					"status", l.Status,
					"headers", headerMap,
					"uri", l.URI,
					"method", l.Method,
					"latency", l.Latency,
					"request-id", l.RequestID,
					"ip", l.RemoteIP,
					"host", l.Host,
				)
			}
			return nil
		},
	}))

	e.Use(middleware.Recover())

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
	return c.String(http.StatusOK, "Hello, World!")
}

// @Summary Checkhealth
// @Description Basic checkhealth endpoint
// @Success 200 {string} string "Ok"
// @Router /checkhealth [get]
func checkhealth(c echo.Context) error {
	return c.String(http.StatusOK, "Ok")
}
