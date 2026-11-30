package boostrap

import (
	"context"
	"giandev/ms/presentation/container"
	"giandev/ms/presentation/middleware"
	"giandev/ms/presentation/routers"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func BuildEngine(iotContainer *container.IoTContainer) *gin.Engine {
	engine := gin.New()
	engine.Use(middleware.RecoveryMiddleware())
	engine.Use(middleware.LoggerMiddleware())

	origins := os.Getenv("CORS_ORIGINS")
	if origins == "" {
		origins = "http://localhost:3000,http://localhost:5173"
	}
	engine.Use(middleware.CORSMiddleware(origins))

	generalGroup := engine.Group("/api")

	if iotContainer != nil {
		v1Group := generalGroup.Group("/v1")
		routers.RegisterIoTRoutes(v1Group, iotContainer)
	}

	return engine
}

func RunServer(iotContainer *container.IoTContainer) {
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = ":8080"
	}
	engine := BuildEngine(iotContainer)

	srv := &http.Server{
		Addr:              port,
		Handler:           engine,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	production, _ := strconv.ParseBool(os.Getenv("PRODUCTION"))
	go func() {
		log.Printf("IoT Fleet Backend listening on %s (production=%v)", port, production)
		var err error
		if production {
			err = srv.ListenAndServeTLS(os.Getenv("CERT_FILE"), os.Getenv("KEY_FILE"))
		} else {
			err = srv.ListenAndServe()
		}
		if err != nil && err != http.ErrServerClosed {
			log.Printf("HTTP server error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Graceful shutdown error: %v", err)
	}
}
