package response

import (
	"time"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/pagination"
	"github.com/gin-gonic/gin"
)

const (
	StatusSuccess = "success"
)

type StandardResponse struct {
	Status    string      `json:"status"`
	Message   string      `json:"message,omitempty"`
	Docs      interface{} `json:"docs,omitempty"`
	Timestamp string      `json:"timestamp"`
}

type ResponseBuilder struct{}

func NewResponseBuilder(ctx *gin.Context) *ResponseBuilder {
	return &ResponseBuilder{}
}

func (rb *ResponseBuilder) Success(message string, data interface{}) StandardResponse {
	return StandardResponse{
		Status:    StatusSuccess,
		Message:   message,
		Docs:      data,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

func (rb *ResponseBuilder) Paginated(data interface{}, message string, metadata pagination.PaginationMetadata) interface{} {
	return pagination.PaginatedResponse{
		Status:    StatusSuccess,
		Message:   message,
		Docs:      data,
		Metadata:  metadata,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

func (rb *ResponseBuilder) SendSuccess(ctx *gin.Context, statusCode int, message string, data interface{}) {
	response := rb.Success(message, data)
	ctx.JSON(statusCode, response)
}

func (rb *ResponseBuilder) SendPaginated(ctx *gin.Context, statusCode int, message string, data interface{}, metadata pagination.PaginationMetadata) {
	response := rb.Paginated(data, message, metadata)
	ctx.JSON(statusCode, response)
}

func SuccessResponse(message string, data interface{}) StandardResponse {
	return StandardResponse{
		Status:    StatusSuccess,
		Message:   message,
		Docs:      data,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
}

func PaginatedResponse(data interface{}, metadata pagination.PaginationMetadata) pagination.PaginatedResponse {
	return pagination.PaginatedResponse{
		Docs:     data,
		Metadata: metadata,
	}
}
