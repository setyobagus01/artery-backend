package models

import "time"

type Board struct {
	ID        string    `json:"id" gorm:"primaryKey" `
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"created_at"`
	Children  []*Board  `json:"children,omitempty" gorm:"foreignKey:ParentID"`
	Cards     []*Card   `json:"cards,omitempty" gorm:"foreignKey:BoardID"`
	ParentID  *string   `json:"parent_id,omitempty"`
}
