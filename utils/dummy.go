package utils

import (
	"artery-backend/constants"
	m "artery-backend/models"
	"time"
)

var (
	Now    = time.Now()
	Boards = []*m.Board{
		{ID: GenerateId(), Title: "Blue Train", CreatedAt: Now},
		{ID: GenerateId(), Title: "Blue Train", CreatedAt: Now, Cards: []*m.Card{
			{ID: GenerateId(), Type: constants.Note, Content: "Test"},
		}},
		{ID: GenerateId(), Title: "Blue Train", CreatedAt: Now, Cards: []*m.Card{
			{ID: GenerateId(), Type: constants.Todo, Content: "Test", Done: false},
			{ID: GenerateId(), Type: constants.Todo, Content: "Test", Done: true},
		}},
	}
)
