package controller

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-react-sample-app/book/dto/request"
	"go-react-sample-app/book/dto/response"
	"go-react-sample-app/book/service"
)

type BookController struct {
	svc *service.BookService
}

func NewBookController(svc *service.BookService) *BookController {
	return &BookController{svc: svc}
}

func (c *BookController) List(ctx *gin.Context) {
	req := request.ListBooksRequest{
		Page:  service.DefaultPage,
		Limit: service.DefaultLimit,
	}
	if err := ctx.ShouldBindQuery(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	result, err := c.svc.List(ctx.Request.Context(), req.Q, req.Page, req.Limit)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch books"})
		return
	}

	books := make([]response.BookResponse, 0, len(result.Books))
	for _, b := range result.Books {
		books = append(books, response.NewBookResponse(b))
	}

	ctx.JSON(http.StatusOK, response.ListBooksResponse{
		Data:       books,
		Page:       result.Page,
		Limit:      result.Limit,
		Total:      result.Total,
		TotalPages: result.TotalPages,
	})
}
