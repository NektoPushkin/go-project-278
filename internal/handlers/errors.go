package handlers

import (
	"database/sql"
	"errors"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

var (
	ErrInvalidID         = errors.New("invalid id")
	ErrInvalidRange      = errors.New("invalid range")
	ErrInvalidOrder      = errors.New("invalid order")
	ErrInvalidParameters = errors.New("invalid url parameters")
	ErrCodeAlreadyExists = errors.New("short name already exist")
)

const (
	respErr    string = "error"
	respMess   string = "message"
	respErrors string = "errors"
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

func validationError(c *gin.Context, err error) {
	var validationErrs validator.ValidationErrors
	if !errors.As(err, &validationErrs) {
		badRequest(c, err)
		return
	}

	errs := make(map[string]string, len(validationErrs))
	for _, fieldErr := range validationErrs {
		errs[fieldErr.Field()] = fieldErr.Error()
	}

	c.JSON(http.StatusUnprocessableEntity, gin.H{
		respErrors: errs,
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
