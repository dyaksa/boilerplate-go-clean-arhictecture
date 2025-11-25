package googleid

import (
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"

	"github.com/dyaksa/boilerplate-go-clean-arhictecture/api/presenter"
	"github.com/golang-jwt/jwt/v5"
)

func BuildGooglePreLoginURL(state string) string {
	return fmt.Sprintf("http://localhost:7001/api/idp/google/login?state=%s", state)
}

func BuildGoogleOAuthURL(state string) string {
	config := GetGoogleOIDCConfig()

	q := url.Values{}
	q.Set("client_id", config.ClientID)
	q.Set("redirect_uri", config.RedirectURI)
	q.Set("response_type", "code")
	q.Set("scope", "openid email profile")
	q.Set("state", state)

	url := config.AuthURL + "?" + q.Encode()
	return url
}

func ExchangeCodeForToken(code string) (string, error) {
	config := GetGoogleOIDCConfig()

	data := url.Values{}
	data.Set("code", code)
	data.Set("client_id", config.ClientID)
	data.Set("client_secret", config.ClientSecret)
	data.Set("redirect_uri", config.RedirectURI)
	data.Set("grant_type", "authorization_code")

	resp, err := http.PostForm(config.TokenURL, data)
	if err != nil {
		return "", err
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Println("Failed to close response body:", err)
		}
	}(resp.Body)

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to exchange code for token: %s", resp.Status)
	}

	var token presenter.TokenDataGoogle
	if err := json.NewDecoder(resp.Body).Decode(&token); err != nil {
		return "", err
	}

	return token.IDToken, nil
}

func ParseGoogleIDToken(idToken string) (*presenter.Claims, error) {
	config := GetGoogleOIDCConfig()

	certs, err := fetchCert(config.CertURL)
	if err != nil {
		return nil, err
	}

	parser := jwt.NewParser()
	token, err := parser.Parse(idToken, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}

		kid, ok := token.Header["kid"].(string)
		if !ok {
			return nil, fmt.Errorf("kid not found in token header")
		}

		if cert, exists := certs[kid]; exists {
			return cert, nil
		}

		return nil, fmt.Errorf("no matching cert found for kid: %s", kid)
	})

	if err != nil {
		return nil, err
	}

	claims := &presenter.Claims{}
	claimsMap, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("failed to parse claims")
	}

	claimsBytes, err := json.Marshal(claimsMap)
	if err != nil {
		return nil, err
	}

	if err := json.Unmarshal(claimsBytes, claims); err != nil {
		return nil, err
	}

	return claims, nil
}

func parseRSAPublicKey(nStr, eStr string) (*rsa.PublicKey, error) {
	nBytes, err := base64.RawURLEncoding.DecodeString(nStr)
	if err != nil {
		return nil, fmt.Errorf("failed to decode modulus: %w", err)
	}
	eBytes, err := base64.RawURLEncoding.DecodeString(eStr)
	if err != nil {
		return nil, fmt.Errorf("failed to decode exponent: %w", err)
	}

	eInt := 0
	for _, b := range eBytes {
		eInt = eInt<<8 + int(b)
	}

	pubKey := &rsa.PublicKey{
		N: new(big.Int).SetBytes(nBytes),
		E: eInt,
	}
	return pubKey, nil
}

func fetchCert(urlCert string) (map[string]*rsa.PublicKey, error) {
	resp, err := http.Get(urlCert)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("failed to fetch certs: %s", resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var googleCertResponse presenter.GoogleCertResponse
	if err := json.Unmarshal(body, &googleCertResponse); err != nil {
		return nil, err
	}

	var certs = make(map[string]*rsa.PublicKey)
	for _, key := range googleCertResponse.Keys {
		pubKey, err := parseRSAPublicKey(key.N, key.E)
		if err != nil {
			return nil, err
		}
		certs[key.Kid] = pubKey
	}

	return certs, nil
}
