package dummies

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/IBM/sarama"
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

type Handler struct {
	send KafkaMessager
}

func (handler *Handler) Serve(c *gin.Context) {
	var req Request
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "not accept request",
		})
	}

	handler.send.Message(req)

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
	callService(srvReq)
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

func callService(req serviceRequest) error {
	if req.Context == "" || req.Type == "" {
		return errors.New("bad request")
	}

	switch req.Type {
	case typeMandatory:
		fallthrough
	case typeOptional:
	default:
		return errors.New("wrong type")
	}
	return nil
}

type KafkaMessager struct {
	producer sarama.SyncProducer
}

func (k *KafkaMessager) Message(req Request) {
	b, err := json.Marshal(&req)
	if err != nil {
		log.Printf("FAILED to marshal message: %s\n", err)
	}
	partition, offset, err := k.producer.SendMessage(&sarama.ProducerMessage{Value: sarama.StringEncoder(b)})
	if err != nil {
		log.Printf("FAILED to send message: %s\n", err)
	}
	log.Printf("Message sent to partition %d at offset %d\n", partition, offset)
}
