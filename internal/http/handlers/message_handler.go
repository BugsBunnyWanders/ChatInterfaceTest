package handlers

import (
	"context"

	"github.com/saswat/ghltestround1/internal/models"
	"github.com/saswat/ghltestround1/internal/repositories"
)

type MessageHandler interface {
	SaveMessage(ctx context.Context, message *models.Message) error
	GetMessageByID(ctx context.Context, id string) (*models.Message, error)
}

type messageHandler struct {
	repo repositories.MessageRepository
}

func NewMessageHandler(repo repositories.MessageRepository) MessageHandler {
	return &messageHandler{
		repo: repo,
	}
}

func (h *messageHandler) SaveMessage(ctx context.Context, message *models.Message) error {
	return h.repo.SaveMessage(ctx, message)
}

func (h *messageHandler) GetMessageByID(ctx context.Context, id string) (*models.Message, error) {
	return h.repo.GetMessageByID(ctx, id)
}
