package persistence

import (
	"database/sql"
	"encoding/json"

	"knowledge-base/domain/conversation"
)

type MessageRepositoryImpl struct {
	db *sql.DB
}

func NewMessageRepositoryImpl(db *sql.DB) *MessageRepositoryImpl {
	return &MessageRepositoryImpl{db: db}
}

func (r *MessageRepositoryImpl) Save(msg conversation.Message) error {
	citationsJSON, err := json.Marshal(msg.ToData().Citations)
	if err != nil {
		return err
	}
	_, err = r.db.Exec(
		`INSERT INTO messages (id, conversation_id, role, content, citations, use_model, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		msg.ID().Value(),
		msg.ConversationID().Value(),
		msg.Role().Value(),
		msg.Content().Value(),
		string(citationsJSON),
		msg.UseModel(),
		msg.CreatedAt().String(),
	)
	return err
}

func (r *MessageRepositoryImpl) FindByConversationID(conversationID conversation.ConversationId) ([]conversation.Message, error) {
	rows, err := r.db.Query(`SELECT id, conversation_id, role, content, citations, use_model, created_at FROM messages WHERE conversation_id = ? ORDER BY created_at ASC`, conversationID.Value())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []conversation.Message
	for rows.Next() {
		var id, conversationID, role, content, citationsJSON, useModel, createdAt string
		err := rows.Scan(
			&id,
			&conversationID,
			&role,
			&content,
			&citationsJSON,
			&useModel,
			&createdAt,
		)
		if err != nil {
			return nil, err
		}
		var citations []string
		if citationsJSON != "" {
			err := json.Unmarshal([]byte(citationsJSON), &citations)
			if err != nil {
				return nil, err
			}
		}
		data := conversation.MessageData{
			ID:             id,
			ConversationID: conversationID,
			Role:           role,
			Content:        content,
			Citations:      citations,
			UseModel:       useModel,
			CreatedAt:      createdAt,
		}
		msg, err := conversation.MessageReconstitute(data)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}
	return messages, nil
}

func (r *MessageRepositoryImpl) DeleteByConversationID(conversationID conversation.ConversationId) error {
	_, err := r.db.Exec(`DELETE FROM messages WHERE conversation_id = ?`, conversationID.Value())
	return err
}
