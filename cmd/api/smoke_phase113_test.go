// Phase 113 — security hardening smokes
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func TestPhase224_OptionalAIOutageAndShutdown(t *testing.T) {
	unavailable := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer unavailable.Close()
	probeOptionalAIBackend(t.Context(), unavailable.URL, "")
	health := get(t, "/health")
	defer health.Body.Close()
	expectStatus(t, health, http.StatusOK)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := runHTTPServer(ctx, newHTTPServer("127.0.0.1:0", http.NotFoundHandler())); err != nil {
		t.Fatalf("cancelled server did not shut down cleanly: %v", err)
	}
}

func TestPhase222_HTTPBounds(t *testing.T) {
	for _, path := range []string{"/farms/1/sensors/stream/extra", "/other/sensors/stream", "/farms/0/sensors/stream"} {
		if jwtQueryTokenAllowed(path) {
			t.Errorf("unexpected query-token route: %s", path)
		}
	}
	if !jwtQueryTokenAllowed("/farms/1/sensors/stream") {
		t.Fatal("sensor stream must retain EventSource authentication")
	}
	for _, unknownLength := range []bool{false, true} {
		request := httptest.NewRequest(http.MethodPost, "/auth/register", bytes.NewReader(make([]byte, (2<<20)+1)))
		request.Header.Set("Content-Type", "application/json")
		if unknownLength {
			request.ContentLength = -1
		}
		response := httptest.NewRecorder()
		requestBodyLimit(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if _, err := io.ReadAll(r.Body); err != nil {
				w.WriteHeader(http.StatusRequestEntityTooLarge)
				return
			}
			t.Error("oversized body was accepted")
		})).ServeHTTP(response, request)
		if response.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("oversized status = %d", response.Code)
		}
	}
	server := newHTTPServer(":0", http.NotFoundHandler())
	if server.ReadHeaderTimeout <= 0 || server.ReadTimeout <= 0 || server.IdleTimeout <= 0 {
		t.Fatal("server must bound request and idle reads")
	}
	if server.WriteTimeout != 0 {
		t.Fatal("global write deadline would interrupt SSE and chat streams")
	}
}

func TestPhase113_SecurityHeaders(t *testing.T) {
	resp := get(t, "/health")
	defer resp.Body.Close()
	if resp.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("missing X-Content-Type-Options")
	}
	if resp.Header.Get("X-Frame-Options") != "DENY" {
		t.Fatalf("missing X-Frame-Options")
	}
	if resp.Header.Get("Referrer-Policy") == "" {
		t.Fatalf("missing Referrer-Policy")
	}
}

func TestPhase113_QueryTokenRejectedOnDashboard(t *testing.T) {
	tok := smokeJWT(t)
	resp := get(t, "/farms/1?token="+tok)
	expectStatus(t, resp, http.StatusUnauthorized)
}

func TestPhase113_LoginRateLimit(t *testing.T) {
	const attempts = 12
	var last *http.Response
	for i := 0; i < attempts; i++ {
		last = postNoAuth("/auth/login", map[string]any{
			"username": "rate-limit-phase113@smoke.test",
			"password": "wrong-password-phase113",
		})
	}
	if last.StatusCode != http.StatusTooManyRequests {
		t.Fatalf("attempt %d: want 429, got %d", attempts, last.StatusCode)
	}
	if last.Header.Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header on 429")
	}
	last.Body.Close()
}

func TestPhase221_FarmListBoundToIdentity(t *testing.T) {
	userID := uuid.New()
	if _, err := testPool.Exec(context.Background(), `INSERT INTO auth.users (id, email) VALUES ($1, $2)`, userID, userID.String()+"@scope.test"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = testPool.Exec(context.Background(), `DELETE FROM auth.users WHERE id = $1`, userID)
	})
	token, err := IssueToken("isolated-user", time.Hour, map[string]any{"user_id": userID.String()})
	if err != nil {
		t.Fatal(err)
	}
	response := authGet(t, token, "/farms")
	expectStatus(t, response, http.StatusOK)
	defer response.Body.Close()
	var farms []map[string]any
	if err := json.NewDecoder(response.Body).Decode(&farms); err != nil {
		t.Fatal(err)
	}
	if len(farms) != 0 {
		t.Fatal("user without memberships received farms")
	}
	foreign := authGet(t, token, "/farms?user_id="+smokeDevUserUUID)
	defer foreign.Body.Close()
	expectStatus(t, foreign, http.StatusForbidden)
}

func TestPhase221_TargetedActivation(t *testing.T) {
	userID := uuid.New()
	email := userID.String() + "@activation.test"
	if _, err := testPool.Exec(context.Background(), `INSERT INTO auth.users (id, email) VALUES ($1, $2)`, userID, email); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = testPool.Exec(context.Background(), `DELETE FROM auth.users WHERE id = $1`, userID)
	})
	admin := smokeJWT(t)
	createCode := func(target string) string {
		body := map[string]any{"ttl_hours": 1}
		if target != "" {
			body["target_email"] = target
		}
		response := authPost(t, admin, "/auth/invites", body)
		defer response.Body.Close()
		expectStatus(t, response, http.StatusCreated)
		code := decodeMap(t, response)["code"].(string)
		t.Cleanup(func() {
			_, _ = testPool.Exec(context.Background(), `DELETE FROM auth.registration_invites WHERE code = $1`, code)
		})
		return code
	}
	expired := createCode(email)
	if _, err := testPool.Exec(context.Background(), `UPDATE auth.registration_invites SET expires_at = NOW() - INTERVAL '1 hour' WHERE code = $1`, expired); err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"", createCode(""), createCode("other@activation.test"), expired} {
		response := postNoAuth("/auth/register", map[string]any{
			"email": email, "password": "rejected-password", "invite_code": code,
		})
		expectStatus(t, response, http.StatusForbidden)
		response.Body.Close()
	}
	validCode := createCode(email)
	response := postNoAuth("/auth/register", map[string]any{
		"email": email, "password": "accepted-password", "invite_code": validCode,
	})
	expectStatus(t, response, http.StatusOK)
	response.Body.Close()
	var hash []byte
	if err := testPool.QueryRow(context.Background(), `SELECT password_hash FROM auth.users WHERE id = $1`, userID).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if err := bcrypt.CompareHashAndPassword(hash, []byte("accepted-password")); err != nil {
		t.Fatal("targeted activation did not set the expected password")
	}
	response = postNoAuth("/auth/register", map[string]any{
		"email": uuid.NewString() + "@reuse.test", "password": "another-password", "invite_code": validCode,
	})
	expectStatus(t, response, http.StatusForbidden)
	response.Body.Close()
}

func TestPhase221_InviteAdministrationDeniedToOrdinaryUsers(t *testing.T) {
	token, err := IssueToken("ordinary-user", time.Hour, map[string]any{"user_id": uuid.NewString()})
	if err != nil {
		t.Fatal(err)
	}
	list := authGet(t, token, "/auth/invites")
	defer list.Body.Close()
	expectStatus(t, list, http.StatusForbidden)
	create := authPost(t, token, "/auth/invites", map[string]any{})
	defer create.Body.Close()
	expectStatus(t, create, http.StatusForbidden)
}

func TestPhase221_InviteConcurrentRedemption(t *testing.T) {
	create := authPost(t, smokeJWT(t), "/auth/invites", map[string]any{})
	expectStatus(t, create, http.StatusCreated)
	code := decodeMap(t, create)["code"].(string)
	create.Body.Close()
	emails := []string{uuid.NewString() + "@race.test", uuid.NewString() + "@race.test"}
	t.Cleanup(func() {
		_, _ = testPool.Exec(context.Background(), `DELETE FROM auth.registration_invites WHERE code = $1`, code)
		_, _ = testPool.Exec(context.Background(), `DELETE FROM gr33ncore.profiles WHERE email = ANY($1::text[])`, emails)
		_, _ = testPool.Exec(context.Background(), `DELETE FROM auth.users WHERE email = ANY($1::text[])`, emails)
	})
	results := make(chan int, len(emails))
	var workers sync.WaitGroup
	for _, email := range emails {
		workers.Add(1)
		go func(email string) {
			defer workers.Done()
			body, _ := json.Marshal(map[string]string{"email": email, "password": "concurrent-password", "invite_code": code})
			response, err := http.Post(testServer.URL+"/auth/register", "application/json", bytes.NewReader(body))
			if err != nil {
				results <- 0
				return
			}
			defer response.Body.Close()
			results <- response.StatusCode
		}(email)
	}
	workers.Wait()
	close(results)
	counts := map[int]int{}
	for status := range results {
		counts[status]++
	}
	if counts[http.StatusCreated] != 1 || counts[http.StatusForbidden] != 1 {
		t.Fatalf("one invitation must create exactly one account: %v", counts)
	}
	var accounts int
	if err := testPool.QueryRow(context.Background(), `SELECT COUNT(*) FROM auth.users WHERE email = ANY($1::text[])`, emails).Scan(&accounts); err != nil || accounts != 1 {
		t.Fatalf("accounts = %d, error = %v", accounts, err)
	}
}

func TestPhase113_PasswordChangeDBUser(t *testing.T) {
	tok := smokeJWT(t)
	newPass := fmt.Sprintf("phase113-%d", time.Now().UnixNano())
	resp := authPatch(t, tok, "/auth/password", map[string]any{
		"current_password": smokeDevPass,
		"new_password":     newPass,
	})
	expectStatus(t, resp, http.StatusOK)
	resp.Body.Close()

	loginResp := postNoAuth("/auth/login", map[string]any{
		"username": smokeDevEmail,
		"password": newPass,
	})
	expectStatus(t, loginResp, http.StatusOK)
	loginResp.Body.Close()

	hash, err := bcrypt.GenerateFromPassword([]byte(smokeDevPass), bcrypt.DefaultCost)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := testPool.Exec(context.Background(), `UPDATE auth.users SET password_hash = $1 WHERE id = $2`, hash, smokeDevUserUUID); err != nil {
		t.Fatalf("restore password: %v", err)
	}
}

func TestPhase113_InviteCreateAndList(t *testing.T) {
	tok := smokeJWT(t)
	create := authPost(t, tok, "/auth/invites", map[string]any{"ttl_hours": 24})
	expectStatus(t, create, http.StatusCreated)
	body := decodeMap(t, create)
	create.Body.Close()
	code, _ := body["code"].(string)
	if code == "" {
		t.Fatal("missing invite code")
	}

	list := authGet(t, tok, "/auth/invites")
	expectStatus(t, list, http.StatusOK)
	listBody := decodeMap(t, list)
	list.Body.Close()
	invites, _ := listBody["invites"].([]any)
	if len(invites) == 0 {
		t.Fatal("expected at least one invite")
	}
}

func TestPhase113_RegistrationModeOpenInAuthTest(t *testing.T) {
	resp := get(t, "/auth/registration-mode")
	expectStatus(t, resp, http.StatusOK)
	body := decodeMap(t, resp)
	resp.Body.Close()
	if body["mode"] != "open" {
		t.Fatalf("auth_test default registration mode want open, got %v", body["mode"])
	}
}

func TestPhase113_LegacyPiKeyDisabled(t *testing.T) {
	t.Setenv("PI_LEGACY_KEY_DISABLED", "true")
	resp := piGet(t, "/devices/by-uid/smoke-device/config/version")
	if resp.StatusCode != http.StatusUnauthorized && resp.StatusCode != http.StatusForbidden {
		t.Fatalf("legacy key disabled want 401/403, got %d", resp.StatusCode)
	}
	resp.Body.Close()
	t.Setenv("PI_LEGACY_KEY_DISABLED", "false")
}

func TestPhase113_UploadSniffRejectsMismatch(t *testing.T) {
	tok := smokeJWT(t)
	resp := authMultipartPost(t, tok, "/farms/1/cost-receipts", "file", "fake.pdf", "application/pdf", []byte("not-a-valid-receipt"), nil)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("want 400 for unknown content, got %d", resp.StatusCode)
	}
	resp.Body.Close()
}
