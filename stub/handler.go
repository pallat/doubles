package stub

import (
	"context"
	"net/http"

	"github.com/gin-gonic/gin"
)

type userByTokenService interface {
	UserByToken(ctx context.Context, token string) (Response, error)
}

type Handler struct {
	srv userByTokenService
}

func NewHandler(srv userByTokenService) *Handler {
	return &Handler{srv: srv}
}

func (handler *Handler) PermitTransaction(c *gin.Context) {
	var req SubmitTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, AppResponse{
			Message: err.Error(),
		})
		return
	}

	resp, err := handler.srv.UserByToken(c.Request.Context(), req.TokenHash)
	if err != nil {
		c.JSON(http.StatusInternalServerError, AppResponse{
			Message: err.Error(),
		})
		return
	}
	if resp.Code == http.StatusBadRequest || resp.Code == http.StatusInternalServerError {
		c.JSON(http.StatusInternalServerError, AppResponse{
			Code:    50000,
			Message: "get user by token service went wrong",
		})
		return
	}

	c.Status(http.StatusOK)
}

type SubmitTransactionRequest struct {
	TokenHash string `json:"tokenHash"`
}

type Response struct {
	Code int
}

type AppResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
