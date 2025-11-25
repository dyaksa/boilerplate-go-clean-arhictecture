package googleid

import "os"

const (
	GoogleOauthClientID     = "GOOGLE_OAUTH_CLIENT_ID"
	GoogleOauthClientSecret = "GOOGLE_OAUTH_CLIENT_SECRET"
	GoogleOauthAuthURL      = "GOGGLE_OAUTH_AUTH_URL"
	GoogleOauthTokenURL     = "GOOGLE_OAUTH_TOKEN_URL"
	GoogleOauthCertURL      = "GOOGLE_OAUTH_CERT_URL"
	GoogleOauthRedirectURI  = "GOOGLE_OAUTH_REDIRECT_URI"
)

type Config struct {
	ClientID     string
	ClientSecret string
	AuthURL      string
	TokenURL     string
	CertURL      string
	RedirectURI  string
}

func GetGoogleOIDCConfig() *Config {
	return &Config{
		ClientID:     os.Getenv(GoogleOauthClientID),
		ClientSecret: os.Getenv(GoogleOauthClientSecret),
		AuthURL:      os.Getenv(GoogleOauthAuthURL),
		TokenURL:     os.Getenv(GoogleOauthTokenURL),
		CertURL:      os.Getenv(GoogleOauthCertURL),
		RedirectURI:  os.Getenv(GoogleOauthRedirectURI),
	}
}
