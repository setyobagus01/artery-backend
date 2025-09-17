package models

type Card struct {
	ID      string  `json:"id"`
	Type    string  `json:"type"`
	URL     *string `json:"url,omitempty"`
	Content string  `json:"content,omitempty"`
	Done    bool    `json:"done"`
	BoardID string  `json:"board_id" gorm:"foreignKey"`
}
