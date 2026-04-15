package persistence

import (
	"database/sql"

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
	_, err := r.db.Exec(
		`INSERT INTO conversations (id, user_id, title, created_at) VALUES (?, ?, ?, ?)`,
		conv.ID().Value(),
		conv.UserID().Value(),
		conv.Title().Value(),
		conv.CreatedAt().String(),
	)
	return err
}

func (r *ConversationRepositoryImpl) FindByID(id conversation.ConversationId) (*conversation.Conversation, error) {
	row := r.db.QueryRow(`SELECT id, user_id, title, created_at FROM conversations WHERE id = ?`, id.Value())
	return r.scanConversation(row)
}

func (r *ConversationRepositoryImpl) FindByUserID(userID user.UserId) ([]conversation.Conversation, error) {
	rows, err := r.db.Query(`SELECT id, user_id, title, created_at FROM conversations WHERE user_id = ? ORDER BY created_at DESC`, userID.Value())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var convs []conversation.Conversation
	for rows.Next() {
		var data conversation.ConversationData
		err := rows.Scan(
			&data.ID,
			&data.UserID,
			&data.Title,
			&data.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		conv, err := conversation.ConversationReconstitute(data, []conversation.Message{})
		if err != nil {
			return nil, err
		}
		convs = append(convs, conv)
	}
	return convs, nil
}

func (r *ConversationRepositoryImpl) scanConversation(row *sql.Row) (*conversation.Conversation, error) {
	var data conversation.ConversationData
	err := row.Scan(
		&data.ID,
		&data.UserID,
		&data.Title,
		&data.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	conv, err := conversation.ConversationReconstitute(data, []conversation.Message{})
	if err != nil {
		return nil, err
	}
	return &conv, nil
}
