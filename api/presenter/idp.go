package presenter

type GoogleCertResponse struct {
	Keys []GoogleCertKey `json:"keys"`
}

type GoogleCertKey struct {
	Alg string `json:"alg"`
	E   string `json:"e"`
	Kid string `json:"kid"`
	Kty string `json:"kty"`
	N   string `json:"n"`
	Use string `json:"use"`
}

type Claims struct {
	Issuer        string `json:"iss"`
	Subject       string `json:"sub"`
	Audience      string `json:"aud"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	ExpiresAt     int64  `json:"exp"`
	IssuedAt      int64  `json:"iat"`
	Nonce         string `json:"nonce,omitempty"`
	Picture       string `json:"picture,omitempty"`
	Name          string `json:"name,omitempty"`
	GivenName     string `json:"given_name,omitempty"`
	FamilyName    string `json:"family_name,omitempty"`
}

type GooglePreLoginResponse struct {
	RedirectURL string `json:"redirect_url"`
}

type GoogleLoginQueryParams struct {
	State string `form:"state" binding:"required"`
}

type GoogleCallbackResponse struct {
	Code  string `form:"code" binding:"required"`
	State string `form:"state" binding:"required"`
}

type TokenDataGoogle struct {
	AccessToken string `json:"access_token"`
	IDToken     string `json:"id_token"`
}

type GetTokenRequest struct {
	Code          string `form:"code" binding:"required"`
	ApplicationID string `form:"application_id" binding:"required"`
	TenantID      string `form:"tenant_id" binding:"required"`
}

type GetTokenResponse struct {
	Token string `json:"token"`
}

type GetUserProfileResponse struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}
