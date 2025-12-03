package repositories

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/saswat/ghltestround1/internal/models"
)

type MessageRepository interface {
	SaveMessage(ctx context.Context, message *models.Message) error
	GetMessageByID(ctx context.Context, id string) (*models.Message, error)
}

type messageRepository struct {
	db *sql.DB
}

func NewMessageRepository(db *sql.DB) MessageRepository {
	return &messageRepository{
		db: db,
	}
}

func (r *messageRepository) SaveMessage(ctx context.Context, message *models.Message) error {
	var msg models.Message
	const query = `
		INSERT INTO messages (id, sender_id, room_id, content, created_at, user_joined)
		VALUES (?, ?, ?, ?, CURRENT_TIMESTAMP(), ?)
	`
	args := []interface{}{
		message.ID,
		message.SenderID,
		message.RoomID,
		message.Content,
		message.UserJoined,
	}
	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return err
	}
	defer rows.Close()

	if rows.Next() {
		if err := rows.Scan(&msg.ID); err != nil {
			return err
		}
	}
	if err := rows.Err(); err != nil {
		return err
	}
	fmt.Printf("Message saved with ID: %s\n", msg.ID)

	return nil
}

func (r *messageRepository) GetMessageByID(ctx context.Context, id string) (*models.Message, error) {
	var message models.Message
	const query = `
		SELECT id, sender_id, room_id, content, created_at, user_joined
		FROM messages
		WHERE id = ?
	`
	if err := r.db.QueryRowContext(ctx, query, id).Scan(
		&message.ID,
		&message.SenderID,
		&message.RoomID,
		&message.Content,
		&message.CreatedAt,
		&message.UserJoined,
	); err != nil {
		return nil, err
	}
	return &message, nil
}
