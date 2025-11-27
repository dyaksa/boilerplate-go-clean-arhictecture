package response_test

import (
	"testing"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/pagination"
	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/response"
	"github.com/stretchr/testify/mock"
)

func TestResponseBuilder_Success(t *testing.T) {
	rb := &response.ResponseBuilder{}
	data := map[string]string{"key": "value"}

	resp := rb.Success("test message", data)

	if resp.Status != response.StatusSuccess {
		t.Errorf("Expected status %s, got %s", response.StatusSuccess, resp.Status)
	}
	if resp.Message != "test message" {
		t.Errorf("Expected message 'test message', got '%s'", resp.Message)
	}
	if resp.Docs == nil {
		t.Error("Expected data to be non-nil")
	}
}

func TestResponseBuilder_Paginated(t *testing.T) {
	rb := &response.ResponseBuilder{}
	data := []string{"item1", "item2"}
	metadata := pagination.BuildPaginationMetadata(1, 10, 100)

	resp := rb.Paginated(data, mock.Anything, metadata)

	paginatedResp, ok := resp.(pagination.PaginatedResponse)
	if !ok {
		t.Error("Expected pagination.PaginatedResponse type")
	}
	if paginatedResp.Metadata.CurrentPage != 1 {
		t.Errorf("Expected current page 1, got %d", paginatedResp.Metadata.CurrentPage)
	}
	if paginatedResp.Metadata.Total != 100 {
		t.Errorf("Expected total 100, got %d", paginatedResp.Metadata.Total)
	}
}

func TestSuccessResponse(t *testing.T) {
	data := map[string]interface{}{"key": "value"}

	resp := response.SuccessResponse("success", data)

	if resp.Status != response.StatusSuccess {
		t.Errorf("Expected status %s, got %s", response.StatusSuccess, resp.Status)
	}
	if resp.Message != "success" {
		t.Errorf("Expected message 'success', got '%s'", resp.Message)
	}
	if resp.Docs == nil {
		t.Error("Expected data to be non-nil")
	}
}
