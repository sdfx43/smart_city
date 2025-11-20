package usecase

import (
	"context"
	"fmt"
	"log"

	"smart_city/internal/domain"
	"smart_city/internal/repository"
)

type MessageUseCase interface {
	SendMessageToExternalAndQueue(ctx context.Context, message string, externalEndpoint string) error
}

type messageUseCase struct {
	rabbitRepo repository.RabbitMQRepository
	apiClient  repository.ExternalAPIClient
}

func NewMessageUseCase(
	rabbitRepo repository.RabbitMQRepository,
	apiClient repository.ExternalAPIClient,
) MessageUseCase {
	return &messageUseCase{
		rabbitRepo: rabbitRepo,
		apiClient:  apiClient,
	}
}

func (uc *messageUseCase) SendMessageToExternalAndQueue(
	ctx context.Context,
	message string,
	externalEndpoint string,
) error {
	log.Printf("[UseCase] Processing message: %s", message)

	msg := domain.Message{
		Content: message,
	}

	log.Printf("[UseCase] Sending to external API: %s", externalEndpoint)
	err := uc.apiClient.SendMessage(ctx, externalEndpoint, msg.Content)
	if err != nil {
		return fmt.Errorf("failed to send message to external API: %w", err)
	}

	log.Printf("[UseCase] Sending to RabbitMQ")
	err = uc.rabbitRepo.PublishMessage(ctx, msg.Content)
	if err != nil {
		return fmt.Errorf("failed to publish message to RabbitMQ: %w", err)
	}

	log.Printf("[UseCase] Message processed successfully")
	return nil
}
