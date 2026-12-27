package handlers

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

var (
	ErrInvalidID         = errors.New("invalid id")
	ErrInvalidUrl        = errors.New("invalid original url")
	ErrInvalidRange      = errors.New("invalid range")
	ErrInvalidOrder      = errors.New("invalid order")
	ErrInvalidParameters = errors.New("invalid url parameters")
	ErrCodeAlreadyExists = errors.New("short name already exist")
	ErrInvalidShort      = errors.New("short name must be up to 10 characters long and consist of letters and digits")
)

const (
	respErr  string = "error"
	respMess string = "message"
)

func handleDBError(c *gin.Context, err error) {
	if err == nil {
		return
	}

	if errors.Is(err, sql.ErrNoRows) {
		notFound(c)
		return
	}

	internalServerError(c, err)
}

func badRequest(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, gin.H{
		respErr:  "Bad Request",
		respMess: err.Error(),
	})
}

func notFound(c *gin.Context) {
	c.JSON(http.StatusNotFound, gin.H{
		respErr:  "Not Found",
		respMess: "Resource not found",
	})
}

func internalServerError(c *gin.Context, err error) {
	log.Printf("internal server error: %v", err)
	c.JSON(http.StatusInternalServerError, gin.H{
		respErr:  "Internal Server Error",
		respMess: "Something went wrong",
	})
}

func conflict(c *gin.Context, err error) {
	c.JSON(http.StatusConflict, gin.H{
		respErr:  "Short name already exist",
		respMess: err.Error(),
	})
}
