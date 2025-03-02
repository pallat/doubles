package mock

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	primaryTag = "primary"
	secondary  = "secondary"
)

const (
	typeMandatory = "mandatory"
	typeOptional  = "optaional"
)

func Handler(c *gin.Context) {
	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "not accept request",
		})
	}

	var srvReq serviceRequest
	if primaryTag == req.Tag {
		srvReq = serviceRequest{
			Type:    typeMandatory,
			Context: req.Info.Data,
		}
	} else {
		srvReq = serviceRequest{
			Type:    typeOptional,
			Context: req.Info.Data,
		}
	}

	response, err := callService(srvReq)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": err.Error(),
		})
		return
	}

	c.JSON(http.StatusOK, response)
}

type Request struct {
	Tag  string `json:"tag"`
	Info Info   `json:"info"`
}

type Info struct {
	Data string `json:"data"`
}

type serviceRequest struct {
	Type    string `json:"type"`
	Context string `json:"context"`
}

func callService(req serviceRequest) (serviceResponse, error) {
	if req.Context == "" || req.Type == "" {
		return serviceResponse{}, errors.New("bad request")
	}

	switch req.Type {
	case typeMandatory:
		fallthrough
	case typeOptional:
	default:
		return serviceResponse{}, errors.New("wrong type")
	}

	var statusCode int
	if req.Type == typeMandatory {
		statusCode = http.StatusOK
	} else {
		statusCode = http.StatusAccepted
	}

	return serviceResponse{
		Code:    statusCode,
		Message: "success",
	}, nil
}

type serviceResponse struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}
