package presenter

import (
	"strings"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/pkg/pagination"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type CreateApplicationRequest struct {
	Name        string `json:"name" binding:"required"`
	TenantID    string `json:"tenant_id" binding:"required,uuid"`
	Description string `json:"description" binding:"required"`
	RedirectURI string `json:"redirect_uri" binding:"required,url"`
}

type AssignProviderToApplicationRequest struct {
	ProviderCode  string `json:"provider_code" binding:"required"`
	ApplicationID string `json:"application_id" binding:"required,uuid"`
}

type GetAllApplicationResponseFormatter struct {
	ID        string      `json:"id"`
	Name      string      `json:"name"`
	Status    string      `json:"status"`
	Providers interface{} `json:"providers,omitempty"`
	CreatedAt string      `json:"created_at"`
	UpdatedAt string      `json:"updated_at"`
}

type QueryGetAllApplication struct {
	pagination.PaginationParams `form:",inline"`
	TenantID                     string `form:"tenant_id" binding:"omitempty,uuid"`
	Between                      string `form:"between" binding:"omitempty,datetime=2006-01-02"`
}

func (q *QueryGetAllApplication) ApplyFilters() map[string]interface{} {
	filters := make(map[string]interface{})

	if q.TenantID != "" {
		filters["tenant_id"] = q.TenantID
	}

	if q.Between != "" {
		dates := strings.Split(q.Between, "|")
		if len(dates) == 2 {
			filters["created_at"] = bson.M{
				"$gte": dates[0],
				"$lte": dates[1],
			}
		}

		if len(dates) == 1 {
			filters["created_at"] = bson.M{
				"$gte": dates[0],
			}
		}
	}
	return filters
}
