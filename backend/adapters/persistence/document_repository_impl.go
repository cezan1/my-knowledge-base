package persistence

import (
	"database/sql"

	"knowledge-base/domain/document"
	"knowledge-base/domain/user"
)

type DocumentRepositoryImpl struct {
	db *sql.DB
}

func NewDocumentRepositoryImpl(db *sql.DB) *DocumentRepositoryImpl {
	return &DocumentRepositoryImpl{db: db}
}

func (r *DocumentRepositoryImpl) Save(doc document.Document) error {
	_, err := r.db.Exec(
		`INSERT INTO documents (id, user_id, name, type, size, path, content, source, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		doc.ID().Value(),
		doc.UserID().Value(),
		doc.Name().Value(),
		doc.Type().Value(),
		doc.Size().Value(),
		doc.Path().Value(),
		doc.Content().Value(),
		doc.Source().Value(),
		doc.CreatedAt().String(),
	)
	return err
}

func (r *DocumentRepositoryImpl) FindByID(id document.DocumentId) (*document.Document, error) {
	row := r.db.QueryRow(`SELECT id, user_id, name, type, size, path, content, source, created_at FROM documents WHERE id = ?`, id.Value())
	return r.scanDocument(row)
}

func (r *DocumentRepositoryImpl) FindByUserID(userID user.UserId) ([]document.Document, error) {
	rows, err := r.db.Query(`SELECT id, user_id, name, type, size, path, content, source, created_at FROM documents WHERE user_id = ?`, userID.Value())
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var docs []document.Document
	for rows.Next() {
		var data document.DocumentData
		err := rows.Scan(
			&data.ID,
			&data.UserID,
			&data.Name,
			&data.Type,
			&data.Size,
			&data.Path,
			&data.Content,
			&data.Source,
			&data.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		doc, err := document.DocumentReconstitute(data)
		if err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

func (r *DocumentRepositoryImpl) Search(userID string, query string) ([]document.Document, error) {
	rows, err := r.db.Query(
		`SELECT id, user_id, name, type, size, path, content, source, created_at 
		 FROM documents 
		 WHERE user_id = ? AND MATCH(content) AGAINST(? IN NATURAL LANGUAGE MODE)
		 ORDER BY MATCH(content) AGAINST(? IN NATURAL LANGUAGE MODE) DESC`,
		userID, query, query,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var docs []document.Document
	for rows.Next() {
		var data document.DocumentData
		err := rows.Scan(
			&data.ID,
			&data.UserID,
			&data.Name,
			&data.Type,
			&data.Size,
			&data.Path,
			&data.Content,
			&data.Source,
			&data.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		doc, err := document.DocumentReconstitute(data)
		if err != nil {
			return nil, err
		}
		docs = append(docs, doc)
	}
	return docs, nil
}

func (r *DocumentRepositoryImpl) Delete(id document.DocumentId) error {
	_, err := r.db.Exec(`DELETE FROM documents WHERE id = ?`, id.Value())
	return err
}

func (r *DocumentRepositoryImpl) scanDocument(row *sql.Row) (*document.Document, error) {
	var data document.DocumentData
	err := row.Scan(
		&data.ID,
		&data.UserID,
		&data.Name,
		&data.Type,
		&data.Size,
		&data.Path,
		&data.Content,
		&data.Source,
		&data.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	doc, err := document.DocumentReconstitute(data)
	if err != nil {
		return nil, err
	}
	return &doc, nil
}