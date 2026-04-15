package config

import (
	"github.com/google/uuid"
	"time"
)

type User struct {
	ID           string    `gorm:"primary_key"`
	Email        string    `gorm:"unique;not null"`
	PasswordHash string    `gorm:"not null"`
	Name         string    `gorm:"not null"`
	CreatedAt    time.Time `gorm:"autoCreateTime"`
}

type Document struct {
	ID        string    `gorm:"primary_key"`
	UserID    string    `gorm:"not null"`
	Name      string    `gorm:"not null"`
	Type      string    `gorm:"not null"`
	Size      int64     `gorm:"not null"`
	Path      string    `gorm:"not null"`
	Content   string    `gorm:"type:text"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

type Conversation struct {
	ID        string    `gorm:"primary_key"`
	UserID    string    `gorm:"not null"`
	Title     string    `gorm:"not null"`
	CreatedAt time.Time `gorm:"autoCreateTime"`
}

type Message struct {
	ID             string    `gorm:"primary_key"`
	ConversationID string    `gorm:"not null"`
	Role           string    `gorm:"not null"`
	Content        string    `gorm:"type:text;not null"`
	Citations      string    `gorm:"type:text"`
	CreatedAt      time.Time `gorm:"autoCreateTime"`
}

func (u *User) BeforeCreate() (err error) {
	u.ID = uuid.New().String()
	return
}

func (d *Document) BeforeCreate() (err error) {
	d.ID = uuid.New().String()
	return
}

func (c *Conversation) BeforeCreate() (err error) {
	c.ID = uuid.New().String()
	return
}

func (m *Message) BeforeCreate() (err error) {
	m.ID = uuid.New().String()
	return
}
