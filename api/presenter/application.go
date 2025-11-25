package presenter

type CreateApplicationRequest struct {
	Name        string `json:"name" binding:"required"`
	TenantID    string `json:"tenant_id" binding:"required,uuid"`
	Description string `json:"description" binding:"required"`
	RedirectURI string `json:"redirect_uri" binding:"required,url"`
}

type GetAllApplicationResponseFormatter struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}
