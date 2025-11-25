package presenter

type CreateProviderRequest struct {
	Code           string `json:"code" binding:"required"`
	Name           string `json:"name" binding:"required"`
	Category       string `json:"category" binding:"required,oneof=password oauth2 otp magic_link biometric"`
	CredentialType string `json:"credential_type" binding:"required,oneof=email username phone"`
}

type ProviderFormatter struct {
	ID             string `json:"id"`
	Code           string `json:"code"`
	Name           string `json:"name"`
	Category       string `json:"category"`
	CredentialType string `json:"credential_type"`
	Status         bool   `json:"status"`
	CreatedAt      string `json:"created_at"`
	UpdatedAt      string `json:"updated_at"`
	DeletedAt      string `json:"deleted_at"`
}

type QueryGetAllProvider struct {
	Category       string `form:"category"`
	CredentialType string `form:"credential_type"`
}

func (q *QueryGetAllProvider) ToMap() map[string]interface{} {
	filters := make(map[string]interface{}, 0)
	if q.Category != "" {
		filters["category"] = q.Category
	}

	if q.CredentialType != "" {
		filters["credential_type"] = q.CredentialType
	}

	return filters
}
