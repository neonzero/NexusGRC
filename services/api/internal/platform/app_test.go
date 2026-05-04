package platform

import (
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"go.uber.org/zap"
)

func TestIssueAndVerifyToken(t *testing.T) {
	app := NewApp(nil, Config{JWTSecret: "test-secret"}, zap.NewNop())
	actor := Actor{ID: "usr-owner", TenantID: "ten-demo", Role: "Control Owner", Region: "Region A"}
	token, _, err := app.issueToken(actor)
	if err != nil {
		t.Fatalf("issue token: %v", err)
	}
	claims, err := app.verifyToken(token)
	if err != nil {
		t.Fatalf("verify token: %v", err)
	}
	if claims.Subject != actor.ID || claims.TenantID != actor.TenantID || claims.Role != actor.Role {
		t.Fatalf("claims mismatch: %#v", claims)
	}
	if _, err := app.verifyToken(token + "tamper"); err == nil {
		t.Fatal("expected tampered token to fail verification")
	}
}

func TestMVPIntegratedFlowWithPostgres(t *testing.T) {
	dsn := os.Getenv("NEXUSGRC_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set NEXUSGRC_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	app := NewApp(db, Config{JWTSecret: "test-secret", CORSOrigin: "http://localhost:5173"}, zap.NewNop())
	if err := app.Bootstrap(context.Background()); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	if err := app.ResetDemo(context.Background()); err != nil {
		t.Fatalf("reset demo: %v", err)
	}
	server := httptest.NewServer(app.Router())
	defer server.Close()

	ownerToken := loginForTest(t, server.URL, "usr-owner")
	postForTest(t, server.URL, "/rcsa/rcsa-duplicate/submit", ownerToken, nil, http.StatusOK)
	control := getDataForTest[map[string]any](t, server.URL, "/controls/ctrl-duplicate-invoice", ownerToken, http.StatusOK)
	if control["effectiveness"] != "Partially effective" {
		t.Fatalf("expected control to be partially effective after RCSA: %#v", control)
	}
	search := getDataForTest[[]map[string]any](t, server.URL, "/search?q=duplicate%20invoice", ownerToken, http.StatusOK)
	if len(search) == 0 {
		t.Fatal("expected full-text search results for duplicate invoice")
	}

	auditorToken := loginForTest(t, server.URL, "usr-auditor-a")
	postForTest(t, server.URL, "/evidence/ev-duplicate-report/reuse", auditorToken, nil, http.StatusOK)
	postForTest(t, server.URL, "/audit-tests/test-duplicate/fail", auditorToken, nil, http.StatusOK)
	issues := getDataForTest[[]map[string]any](t, server.URL, "/issues", auditorToken, http.StatusOK)
	if len(issues) == 0 {
		t.Fatal("expected audit failure to create an issue")
	}
	getDataForTest[map[string]any](t, server.URL, "/findings/fnd-region-b", auditorToken, http.StatusNotFound)
	events := getDataForTest[[]map[string]any](t, server.URL, "/events", auditorToken, http.StatusOK)
	if !containsEvent(events, "UserAccessDenied") {
		t.Fatal("expected denied finding access to write UserAccessDenied event")
	}

	redToken := loginForTest(t, server.URL, "usr-red-auditor")
	redSearch := getDataForTest[[]map[string]any](t, server.URL, "/search?q=duplicate", redToken, http.StatusOK)
	for _, item := range redSearch {
		if item["businessUnit"] == "Finance Operations" {
			t.Fatalf("cross-tenant data leaked into red tenant search: %#v", item)
		}
	}
}

func loginForTest(t *testing.T, baseURL, personaID string) string {
	t.Helper()
	payload := map[string]string{"personaId": personaID}
	body, _ := json.Marshal(payload)
	req, _ := http.NewRequest(http.MethodPost, baseURL+"/auth/login", bytes.NewReader(body))
	req.Header.Set("content-type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("login request: %v", err)
	}
	defer resp.Body.Close()
	var envelope struct {
		Data struct {
			AccessToken string `json:"accessToken"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&envelope); err != nil {
		t.Fatalf("decode login: %v", err)
	}
	if envelope.Data.AccessToken == "" {
		t.Fatal("empty access token")
	}
	return envelope.Data.AccessToken
}

func getDataForTest[T any](t *testing.T, baseURL, path, token string, wantStatus int) T {
	t.Helper()
	req, _ := http.NewRequest(http.MethodGet, baseURL+path, nil)
	req.Header.Set("authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("get %s: %v", path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != wantStatus {
		t.Fatalf("get %s status=%d want=%d body=%s", path, resp.StatusCode, wantStatus, string(raw))
	}
	var envelope struct {
		Data T `json:"data"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil && wantStatus < 400 {
		t.Fatalf("decode %s: %v", path, err)
	}
	return envelope.Data
}

func postForTest(t *testing.T, baseURL, path, token string, payload any, wantStatus int) {
	t.Helper()
	var body *bytes.Reader
	if payload == nil {
		body = bytes.NewReader(nil)
	} else {
		raw, _ := json.Marshal(payload)
		body = bytes.NewReader(raw)
	}
	req, _ := http.NewRequest(http.MethodPost, baseURL+path, body)
	req.Header.Set("authorization", "Bearer "+token)
	req.Header.Set("content-type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("post %s: %v", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != wantStatus {
		raw, _ := io.ReadAll(resp.Body)
		t.Fatalf("post %s status=%d want=%d body=%s", path, resp.StatusCode, wantStatus, string(raw))
	}
}

func containsEvent(events []map[string]any, eventType string) bool {
	for _, event := range events {
		if strings.EqualFold(event["eventType"].(string), eventType) {
			return true
		}
	}
	return false
}
