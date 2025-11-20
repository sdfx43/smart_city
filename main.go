package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"smart_city/internal/consumer"
	httpHandler "smart_city/internal/handler/http"
	"smart_city/internal/repository"
	"smart_city/internal/usecase"

	"github.com/gin-gonic/gin"
)

func main() {
	log.Println(" Starting CleverCity application...")

	// Конфигурация из переменных окружения
	rabbitURL := getEnv("RABBITMQ_URL", "amqp://guest:guest@localhost:5672/")
	externalEndpoint := getEnv("EXTERNAL_ENDPOINT", "https://test.ru/geo")
	port := getEnv("PORT", "8080")

	// Инициализация слоя Repository
	log.Println(" Initializing repositories...")

	// RabbitMQ репозиторий для отправки в test_topic_output
	rabbitRepo, err := repository.NewRabbitMQRepository(rabbitURL, "test_topic_output")
	if err != nil {
		log.Fatalf(" Failed to create RabbitMQ repository: %v", err)
	}
	defer rabbitRepo.Close()

	// Клиент для внешнего API
	apiClient := repository.NewExternalAPIClient()

	// Инициализация слоя Use Case
	log.Println(" Initializing use cases...")
	messageUseCase := usecase.NewMessageUseCase(rabbitRepo, apiClient)

	// Инициализация Consumer для чтения из test_topic_input
	log.Println(" Initializing consumer...")
	rabbitConsumer, err := consumer.NewRabbitMQConsumer(rabbitURL, "test_topic_input")
	if err != nil {
		log.Fatalf(" Failed to create RabbitMQ consumer: %v", err)
	}
	defer rabbitConsumer.Close()

	// Запускаем consumer
	err = rabbitConsumer.StartConsuming()
	if err != nil {
		log.Fatalf(" Failed to start consuming: %v", err)
	}

	// Инициализация слоя Handler
	log.Println(" Initializing HTTP handlers...")
	geoHandler := httpHandler.NewGeoHandler(messageUseCase, externalEndpoint)

	// Настройка роутера
	router := gin.Default()

	// Регистрация endpoints
	router.POST("/geo", geoHandler.HandleGeo)

	// Запуск HTTP сервера в отдельной горутине
	go func() {
		log.Printf(" Starting HTTP server on port %s", port)
		log.Printf("  External endpoint: %s", externalEndpoint)
		log.Printf("  RabbitMQ producer queue: test_topic_output")
		log.Printf("  RabbitMQ consumer queue: test_topic_input")
		if err := router.Run(":" + port); err != nil {
			log.Fatalf(" Failed to start server: %v", err)
		}
	}()

	// Ожидание сигнала завершения
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println(" Shutting down server...")
}

func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
