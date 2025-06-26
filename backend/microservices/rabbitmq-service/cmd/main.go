package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/rabbitmq/amqp091-go"

	rabbitClient "solo-travellers-backend/shared/rabbitmq"
)

type QueueStatus struct {
	Name      string `json:"name"`
	Messages  int    `json:"messages"`
	Consumers int    `json:"consumers"`
}

type ServiceHealth struct {
	Service   string        `json:"service"`
	Status    string        `json:"status"`
	Queues    []QueueStatus `json:"queues"`
	Timestamp time.Time     `json:"timestamp"`
}

var (
	rabbitConn *amqp091.Connection
	rabbitCh   *amqp091.Channel
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize RabbitMQ
	rabbitURI := os.Getenv("RABBITMQ_URI")
	if rabbitURI == "" {
		rabbitURI = "amqp://guest:guest@localhost:5672/"
	}

	var err error
	rabbitConn, rabbitCh, err = rabbitClient.Connect(rabbitURI)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer rabbitConn.Close()
	defer rabbitCh.Close()

	// Declare all queues
	err = declareQueues()
	if err != nil {
		log.Fatalf("Failed to declare queues: %v", err)
	}

	// Setup Gin router
	r := gin.Default()

	// Add CORS middleware
	r.Use(cors.Default())

	// Health check endpoint
	r.GET("/health", healthCheckHandler)

	// Queue management endpoints
	r.GET("/queues", listQueuesHandler)
	r.POST("/queues/:name/purge", purgeQueueHandler)
	r.GET("/metrics", metricsHandler)

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8085"
	}

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	// Graceful shutdown
	go func() {
		log.Printf("RabbitMQ service starting on port %s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Failed to start server: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down RabbitMQ service...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	log.Println("RabbitMQ service stopped")
}

func declareQueues() error {
	queues := []string{
		"user_queue",
		"trip_queue",
		"booking_queue",
		"ai_queue",
	}

	for _, queueName := range queues {
		_, err := rabbitCh.QueueDeclare(
			queueName, // name
			true,      // durable
			false,     // delete when unused
			false,     // exclusive
			false,     // no-wait
			nil,       // arguments
		)
		if err != nil {
			return err
		}
		log.Printf("Declared queue: %s", queueName)
	}

	return nil
}

func healthCheckHandler(c *gin.Context) {
	// Check RabbitMQ connection
	if rabbitConn.IsClosed() {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "unhealthy",
			"service": "rabbitmq-service",
			"error":   "RabbitMQ connection is closed",
		})
		return
	}

	// Get queue status
	queues, err := getQueueStatus()
	if err != nil {
		c.JSON(http.StatusServiceUnavailable, gin.H{
			"status":  "unhealthy",
			"service": "rabbitmq-service",
			"error":   err.Error(),
		})
		return
	}

	health := ServiceHealth{
		Service:   "rabbitmq-service",
		Status:    "healthy",
		Queues:    queues,
		Timestamp: time.Now(),
	}

	c.JSON(http.StatusOK, health)
}

func listQueuesHandler(c *gin.Context) {
	queues, err := getQueueStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"queues": queues,
		"count":  len(queues),
	})
}

func purgeQueueHandler(c *gin.Context) {
	queueName := c.Param("name")
	
	count, err := rabbitCh.QueuePurge(queueName, false)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	log.Printf("Purged queue %s, removed %d messages", queueName, count)
	
	c.JSON(http.StatusOK, gin.H{
		"queue":           queueName,
		"messages_purged": count,
		"status":         "success",
	})
}

func metricsHandler(c *gin.Context) {
	queues, err := getQueueStatus()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	totalMessages := 0
	totalConsumers := 0
	
	for _, queue := range queues {
		totalMessages += queue.Messages
		totalConsumers += queue.Consumers
	}

	metrics := gin.H{
		"total_queues":    len(queues),
		"total_messages":  totalMessages,
		"total_consumers": totalConsumers,
		"queues":          queues,
		"timestamp":       time.Now(),
	}

	c.JSON(http.StatusOK, metrics)
}

func getQueueStatus() ([]QueueStatus, error) {
	queueNames := []string{
		"user_queue",
		"trip_queue",
		"booking_queue",
		"ai_queue",
	}

	var queues []QueueStatus

	for _, name := range queueNames {
		queue, err := rabbitCh.QueueInspect(name)
		if err != nil {
			// If queue doesn't exist, create it
			_, err = rabbitCh.QueueDeclare(
				name,  // name
				true,  // durable
				false, // delete when unused
				false, // exclusive
				false, // no-wait
				nil,   // arguments
			)
			if err != nil {
				return nil, err
			}
			// Try again
			queue, err = rabbitCh.QueueInspect(name)
			if err != nil {
				return nil, err
			}
		}

		status := QueueStatus{
			Name:      queue.Name,
			Messages:  queue.Messages,
			Consumers: queue.Consumers,
		}

		queues = append(queues, status)
	}

	return queues, nil
}
