package persistence

import (
	"database/sql"
	"fmt"

	"knowledge-base/domain/conversation"
	"knowledge-base/domain/user"
)

type ConversationRepositoryImpl struct {
	db *sql.DB
}

func NewConversationRepositoryImpl(db *sql.DB) *ConversationRepositoryImpl {
	return &ConversationRepositoryImpl{db: db}
}

func (r *ConversationRepositoryImpl) Save(conv conversation.Conversation) error {
	if conv.IsDeleted() {
		_, err := r.db.Exec(
			`UPDATE conversations SET title = ?, deleted_at = ? WHERE id = ?`,
			conv.Title().Value(),
			conv.DeletedAt().String(),
			conv.ID().Value(),
		)
		return err
	}
	fmt.Printf("DEBUG: Saving conversation - ID: %s, UserID: %s, Title: %s\n", 
		conv.ID().Value(), conv.UserID().Value(), conv.Title().Value())
	_, err := r.db.Exec(
		`INSERT INTO conversations (id, user_id, title, model_name, created_at) VALUES (?, ?, ?, ?, ?) 
		 ON DUPLICATE KEY UPDATE title = VALUES(title), model_name = VALUES(model_name)`,
		conv.ID().Value(),
		conv.UserID().Value(),
		conv.Title().Value(),
		conv.ModelName(),
		conv.CreatedAt().String(),
	)
	return err
}

func (r *ConversationRepositoryImpl) UpdateTitle(id conversation.ConversationId, title string) error {
	_, err := r.db.Exec(`UPDATE conversations SET title = ? WHERE id = ? AND deleted_at IS NULL`, title, id.Value())
	return err
}

func (r *ConversationRepositoryImpl) FindByID(id conversation.ConversationId) (*conversation.Conversation, error) {
	row := r.db.QueryRow(`SELECT id, user_id, title, model_name, created_at, deleted_at FROM conversations WHERE id = ? AND deleted_at IS NULL`, id.Value())
	return r.scanConversation(row)
}

func (r *ConversationRepositoryImpl) FindByUserID(userID user.UserId) ([]conversation.Conversation, error) {
	fmt.Printf("DEBUG: Finding conversations for UserID: %s\n", userID.Value())
	rows, err := r.db.Query(`SELECT id, user_id, title, model_name, created_at, deleted_at FROM conversations WHERE user_id = ? AND deleted_at IS NULL ORDER BY created_at DESC`, userID.Value())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var convs []conversation.Conversation
	for rows.Next() {
		var data conversation.ConversationData
		var deletedAt sql.NullString
		err := rows.Scan(
			&data.ID,
			&data.UserID,
			&data.Title,
			&data.ModelName,
			&data.CreatedAt,
			&deletedAt,
		)
		if err != nil {
			return nil, err
		}
		if deletedAt.Valid {
			data.DeletedAt = &deletedAt.String
		}
		conv, err := conversation.ConversationReconstitute(data, []conversation.Message{})
		if err != nil {
			return nil, err
		}
		convs = append(convs, conv)
	}
	fmt.Printf("DEBUG: Found %d conversations for UserID: %s\n", len(convs), userID.Value())
	return convs, nil
}

func (r *ConversationRepositoryImpl) Delete(id conversation.ConversationId) error {
	_, err := r.db.Exec(`UPDATE conversations SET deleted_at = NOW() WHERE id = ? AND deleted_at IS NULL`, id.Value())
	return err
}

func (r *ConversationRepositoryImpl) scanConversation(row *sql.Row) (*conversation.Conversation, error) {
	var data conversation.ConversationData
	var deletedAt sql.NullString
	err := row.Scan(
		&data.ID,
		&data.UserID,
		&data.Title,
		&data.ModelName,
		&data.CreatedAt,
		&deletedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if deletedAt.Valid {
		data.DeletedAt = &deletedAt.String
	}
	conv, err := conversation.ConversationReconstitute(data, []conversation.Message{})
	if err != nil {
		return nil, err
	}
	return &conv, nil
}
