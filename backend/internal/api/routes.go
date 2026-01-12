// Package api provides HTTP API routing and handlers.
package api

import (
	"github.com/gin-gonic/gin"

	"disk-benchmark/internal/api/handlers"
	"disk-benchmark/internal/api/middleware"
	"disk-benchmark/internal/benchmark"
	"disk-benchmark/internal/services"
	"disk-benchmark/internal/websocket"
)

// SetupRouter configures the Gin router with all routes and middleware.
func SetupRouter(manager *benchmark.Manager, hub *websocket.Hub, staticDir, reportsDir string) *gin.Engine {
	router := gin.New()

	// Apply middleware
	router.Use(gin.Recovery())
	router.Use(middleware.Logger())
	router.Use(middleware.ErrorHandler())
	router.Use(middleware.CORS())

	// Create services
	cleanupService := services.NewCleanupService(hub)

	// Create handlers
	diskHandler := handlers.NewDiskHandler()
	taskHandler := handlers.NewTaskHandler(manager, hub)
	systemHandler := handlers.NewSystemHandler()
	cleanupHandler := handlers.NewCleanupHandler(cleanupService, hub)

	// API v1 routes
	v1 := router.Group("/api/v1")
	{
		// Disk endpoints
		v1.GET("/disks", diskHandler.ListDisks)

		// Task endpoints
		v1.GET("/tasks", taskHandler.ListTasks)
		v1.POST("/tasks", taskHandler.CreateTask)
		v1.GET("/tasks/:taskId", taskHandler.GetTask)
		v1.DELETE("/tasks/:taskId", taskHandler.DeleteTask)
		v1.POST("/tasks/:taskId/start", taskHandler.StartTask)
		v1.POST("/tasks/:taskId/cancel", taskHandler.CancelTask)

		// Cleanup endpoints
		v1.GET("/cleanup/scan", cleanupHandler.ScanFiles)
		v1.POST("/cleanup/execute", cleanupHandler.ExecuteCleanup)
		v1.POST("/cleanup/cancel/:operationId", cleanupHandler.CancelCleanup)
		v1.GET("/cleanup/status/:operationId", cleanupHandler.GetCleanupStatus)
		v1.GET("/cleanup/settings", cleanupHandler.GetCleanupSettings)
		v1.PUT("/cleanup/settings", cleanupHandler.UpdateCleanupSettings)
		v1.GET("/cleanup/history", cleanupHandler.GetCleanupHistory)

		// System endpoints
		v1.GET("/system/info", systemHandler.GetSystemInfo)
		v1.POST("/system/cache", systemHandler.ClearCache)
	}

	// WebSocket endpoint (outside API group)
	router.GET("/ws", func(c *gin.Context) {
		hub.HandleWebSocket(c.Writer, c.Request)
	})

	// Serve static files for frontend
	router.Static("/assets", staticDir+"/assets")
	router.StaticFile("/favicon.ico", staticDir+"/favicon.ico")
	
	// Serve index.html for root and SPA routes
	router.GET("/", func(c *gin.Context) {
		c.File(staticDir + "/index.html")
	})
	
	router.NoRoute(func(c *gin.Context) {
		c.File(staticDir + "/index.html")
	})

	return router
}
