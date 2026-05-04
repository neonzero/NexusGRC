package platform

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"
)

type loginRequest struct {
	PersonaID string `json:"personaId"`
}

type tokenClaims struct {
	Subject  string `json:"sub"`
	TenantID string `json:"tenantId"`
	Role     string `json:"role"`
	Region   string `json:"region"`
	Expiry   int64  `json:"exp"`
}

func (a *App) handleLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !decodeBody(w, r, &req) {
		return
	}
	req.PersonaID = fallback(req.PersonaID, r.Header.Get("x-persona-id"))
	req.PersonaID = fallback(req.PersonaID, "usr-admin")
	actor, err := a.actorByID(r.Context(), req.PersonaID)
	if err != nil {
		writeProblem(w, http.StatusUnauthorized, "Unknown persona", "Select a seeded demo persona.")
		return
	}
	token, expiresAt, err := a.issueToken(actor)
	if err != nil {
		writeProblem(w, http.StatusInternalServerError, "Token issue failed", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"accessToken": token,
		"tokenType":   "Bearer",
		"expiresAt":   expiresAt.UTC().Format(time.RFC3339),
		"persona": map[string]any{
			"id":           actor.ID,
			"name":         actor.Name,
			"role":         actor.Role,
			"persona":      actor.Persona,
			"region":       actor.Region,
			"businessUnit": actor.BusinessUnit,
		},
	}, nil)
}

func (a *App) issueToken(actor Actor) (string, time.Time, error) {
	expiresAt := time.Now().Add(8 * time.Hour)
	header := map[string]string{"alg": "HS256", "typ": "JWT"}
	claims := tokenClaims{Subject: actor.ID, TenantID: actor.TenantID, Role: actor.Role, Region: actor.Region, Expiry: expiresAt.Unix()}
	headerJSON, _ := json.Marshal(header)
	claimJSON, _ := json.Marshal(claims)
	unsigned := b64(headerJSON) + "." + b64(claimJSON)
	sig := sign(unsigned, a.jwtSecret())
	return unsigned + "." + sig, expiresAt, nil
}

func (a *App) verifyToken(token string) (tokenClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return tokenClaims{}, errors.New("invalid token shape")
	}
	unsigned := parts[0] + "." + parts[1]
	if !hmac.Equal([]byte(parts[2]), []byte(sign(unsigned, a.jwtSecret()))) {
		return tokenClaims{}, errors.New("invalid token signature")
	}
	raw, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return tokenClaims{}, err
	}
	var claims tokenClaims
	if err := json.Unmarshal(raw, &claims); err != nil {
		return tokenClaims{}, err
	}
	if claims.Subject == "" || time.Now().Unix() >= claims.Expiry {
		return tokenClaims{}, errors.New("expired token")
	}
	return claims, nil
}

func bearerToken(r *http.Request) string {
	value := r.Header.Get("Authorization")
	if len(value) < 8 || !strings.EqualFold(value[:7], "Bearer ") {
		return ""
	}
	return strings.TrimSpace(value[7:])
}

func (a *App) jwtSecret() string {
	if a.config.JWTSecret != "" {
		return a.config.JWTSecret
	}
	return "nexusgrc-local-demo-secret"
}

func b64(raw []byte) string {
	return base64.RawURLEncoding.EncodeToString(raw)
}

func sign(unsigned, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(unsigned))
	return b64(mac.Sum(nil))
}
