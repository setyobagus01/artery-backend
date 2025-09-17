package main

import (
	"artery-backend/db"
	m "artery-backend/models"
	"artery-backend/utils"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

type Column struct {
	Id    string    `json:"id"`
	Title string    `json:"title"`
	Cards []*m.Card `json:"cards,omitempty"`
}

// Boards
func getBoards(c *gin.Context) {
	var boards []m.Board
	log.Printf("DB = %#v", db.DB)
	result := db.DB.Find(&boards)
	if result.Error != nil {
		log.Fatal(result.Error)
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": "Something went wrong."})
	}

	c.IndentedJSON(http.StatusOK, boards)
}

func createBoard(c *gin.Context) {
	var newBoard m.Board

	if err := c.BindJSON(&newBoard); err != nil {
		return
	}

	newBoard.ID = utils.GenerateId()

	if result := db.DB.Create(&newBoard); result.Error != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": result.Error})
		return
	}
	c.IndentedJSON(http.StatusCreated, newBoard)
}

func updateBoard(c *gin.Context) {
	id := c.Param("id")
	var board m.Board

	if err := c.ShouldBindJSON(&board); err != nil {
		c.IndentedJSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	board.ID = id
	result := db.DB.Model(&m.Board{}).Where("id = ?", id).Updates(board)
	if result.RowsAffected == 0 {
		c.IndentedJSON(http.StatusNotFound, gin.H{"error": "board not found"})
		return
	}
	if result.Error != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, board)
}

func deleteBoard(c *gin.Context) {
	id := c.Param("id")
	var board m.Board

	board.ID = id
	result := db.DB.Delete(&board)
	if result.RowsAffected == 0 {
		c.IndentedJSON(http.StatusNotFound, gin.H{"error": "board not found"})
		return
	}

	if result.Error != nil {
		c.IndentedJSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	c.IndentedJSON(http.StatusOK, gin.H{"message": "board deleted"})

}

func getBoardById(c *gin.Context) {
	id := c.Param("id")

	for _, board := range utils.Boards {
		if board.ID == id {
			c.IndentedJSON(http.StatusOK, board)
			return
		}
	}
	c.IndentedJSON(http.StatusNotFound, gin.H{"message": "album not found"})
}

func getCards(c *gin.Context) {
	id := c.Param("id")

	for _, board := range utils.Boards {
		if id == board.ID {
			c.IndentedJSON(http.StatusOK, board.Cards)
			return
		}

	}
	c.IndentedJSON(http.StatusOK, []*m.Card{})
}

func postCard(c *gin.Context) {
	id := c.Param("id")

	var newCard m.Card
	for _, board := range utils.Boards {
		if id == board.ID {
			if err := c.BindJSON(&newCard); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
				return
			}

			newCard.ID = utils.GenerateId()
			board.Cards = append(board.Cards, &newCard)
			c.IndentedJSON(http.StatusOK, board)
		}
	}

}

func main() {
	db.Init()
	router := gin.Default()
	router.GET("/boards", getBoards)
	router.GET("/boards/:id", getBoardById)
	router.PUT("/boards/:id", updateBoard)
	router.DELETE("/boards/:id", deleteBoard)
	router.POST("/boards", createBoard)
	router.GET("/boards/:id/cards", getCards)
	router.POST("/boards/:id/cards", postCard)

	router.Run("localhost:8080")
}
