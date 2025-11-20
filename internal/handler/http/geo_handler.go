package http

import (
	"log"
	"net/http"

	"smart_city/internal/domain"
	"smart_city/internal/usecase"

	"github.com/gin-gonic/gin"
)

type GeoHandler struct {
	messageUseCase   usecase.MessageUseCase
	externalEndpoint string
}

func NewGeoHandler(messageUseCase usecase.MessageUseCase, externalEndpoint string) *GeoHandler {
	return &GeoHandler{
		messageUseCase:   messageUseCase,
		externalEndpoint: externalEndpoint,
	}
}

func (h *GeoHandler) HandleGeo(c *gin.Context) {
	var req domain.GeoRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		log.Printf("[Handler] Invalid request: %v", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	log.Printf("[Handler] Received request: %s", req.Message)

	err := h.messageUseCase.SendMessageToExternalAndQueue(
		c.Request.Context(),
		req.Message,
		h.externalEndpoint,
	)
	if err != nil {
		log.Printf("[Handler] Failed to process message: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	response := domain.GeoResponse{
		Status:  "success",
		Message: "Message sent to external API and RabbitMQ",
		Data:    req.Message,
	}

	log.Printf("[Handler] Request processed successfully")
	c.JSON(http.StatusOK, response)
}
