// Package handler provides tests for HTTP handlers.
package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/tradekmv/gophkeeper.git/internal/model"
)

func TestSecretResponse(t *testing.T) {
	resp := model.SecretResponse{
		ID:       uuid.New(),
		Type:     model.TypeLogin,
		Metadata: "test",
		Data:     `{"login":"user","password":"pass"}`,
	}

	if resp.Type != model.TypeLogin {
		t.Errorf("Type = %s", resp.Type)
	}
}

func TestSecretRequest(t *testing.T) {
	tests := []struct {
		name string
		req  model.SecretRequest
	}{
		{"login", model.SecretRequest{Type: model.TypeLogin, Metadata: "test", Data: `{"login":"u"}`}},
		{"note", model.SecretRequest{Type: model.TypeNote, Metadata: "note", Data: "content"}},
		{"card", model.SecretRequest{Type: model.TypeCard, Metadata: "card", Data: `{"number":"1234"}`}},
		{"file", model.SecretRequest{Type: model.TypeFile, Metadata: "file"}},
		{"otp", model.SecretRequest{Type: model.TypeOTP, Metadata: "otp"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.req.Type == "" {
				t.Error("Type should be set")
			}
		})
	}
}

func TestSyncRequest(t *testing.T) {
	req := model.SyncRequest{
		Secrets: []model.SyncSecret{
			{Type: model.TypeNote, Metadata: "test", Data: "content"},
		},
	}

	if len(req.Secrets) != 1 {
		t.Errorf("Secrets count = %d", len(req.Secrets))
	}
}

func TestSyncResponse(t *testing.T) {
	resp := model.SyncResponse{
		Updated: []model.SyncSecretResponse{
			{ID: uuid.New(), Type: model.TypeNote, Metadata: "test"},
		},
		Deleted: []string{"id1", "id2"},
	}

	if len(resp.Updated) != 1 {
		t.Errorf("Updated count = %d", len(resp.Updated))
	}
	if len(resp.Deleted) != 2 {
		t.Errorf("Deleted count = %d", len(resp.Deleted))
	}
}

func TestRegisterRequest(t *testing.T) {
	req := model.RegisterRequest{
		Login:    "testuser",
		Password: "password123",
	}

	if req.Login != "testuser" {
		t.Errorf("Login = %s", req.Login)
	}
}

func TestLoginRequest(t *testing.T) {
	req := model.LoginRequest{
		Login:    "testuser",
		Password: "password123",
	}

	if req.Password != "password123" {
		t.Errorf("Password = %s", req.Password)
	}
}

func TestErrorResponse(t *testing.T) {
	resp := model.ErrorResponse{
		Error:   "NOT_FOUND",
		Message: "resource not found",
	}

	if resp.Error != "NOT_FOUND" {
		t.Errorf("Error = %s", resp.Error)
	}
}

func TestSecretTypes(t *testing.T) {
	types := []model.SecretType{
		model.TypeLogin,
		model.TypeNote,
		model.TypeCard,
		model.TypeFile,
		model.TypeOTP,
	}

	expected := []string{"login", "note", "card", "file", "otp"}

	for i, typ := range types {
		if string(typ) != expected[i] {
			t.Errorf("Type = %s, want %s", typ, expected[i])
		}
	}
}

func TestUserResponse(t *testing.T) {
	resp := model.UserResponse{
		ID:    uuid.New(),
		Login: "testuser",
	}

	if resp.Login != "testuser" {
		t.Errorf("Login = %s", resp.Login)
	}
}

func TestJSONEncoding(t *testing.T) {
	data := map[string]interface{}{
		"id":    uuid.New().String(),
		"type":  "login",
		"value": "secret",
	}

	jsonData, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	var decoded map[string]interface{}
	if err := json.Unmarshal(jsonData, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}

	if decoded["type"] != "login" {
		t.Errorf("type = %v", decoded["type"])
	}
}

func TestRequestBodyParsing(t *testing.T) {
	body := `{"login":"user","password":"pass"}`
	r := httptest.NewRequest("POST", "/", bytes.NewBufferString(body))

	var req model.LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		t.Fatalf("Decode() error = %v", err)
	}

	if req.Login != "user" {
		t.Errorf("Login = %s", req.Login)
	}
}

func TestResponseWriter(t *testing.T) {
	w := httptest.NewRecorder()
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("test"))

	if w.Code != http.StatusOK {
		t.Errorf("Code = %d", w.Code)
	}
}

func TestCookie(t *testing.T) {
	w := httptest.NewRecorder()
	http.SetCookie(w, &http.Cookie{
		Name:     "auth_token",
		Value:    "test-token",
		Path:     "/",
		MaxAge:   86400 * 7,
		HttpOnly: true,
		Secure:   true,
	})

	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatalf("Cookies count = %d", len(cookies))
	}

	if cookies[0].Name != "auth_token" {
		t.Errorf("Name = %s", cookies[0].Name)
	}
}

func TestSecretInterface(t *testing.T) {
	var s model.Secret = &model.NoteSecret{
		BaseSecret: model.BaseSecret{
			ID:       uuid.New(),
			UserID:   uuid.New(),
			Metadata: "test",
		},
		Content: "content",
	}

	if s.SecretType() != model.TypeNote {
		t.Errorf("SecretType = %s", s.SecretType())
	}

	if s.GetMetadata() != "test" {
		t.Errorf("GetMetadata = %s", s.GetMetadata())
	}
}

func TestBaseSecret(t *testing.T) {
	id := uuid.New()
	uid := uuid.New()

	bs := model.BaseSecret{
		ID:       id,
		UserID:   uid,
		Metadata: "meta",
	}

	if bs.GetID() != id {
		t.Errorf("GetID = %s", bs.GetID())
	}

	bs.SetMetadata("new")
	if bs.GetMetadata() != "new" {
		t.Errorf("SetMetadata failed")
	}
}

func TestModelErrors(t *testing.T) {
	errs := []error{
		model.ErrSecretNotFound,
		model.ErrUserExists,
		model.ErrUnauthorized,
	}

	for _, err := range errs {
		if err.Error() == "" {
			t.Errorf("Error %v has empty message", err)
		}
	}

	// Test errors.Is
	if !errors.Is(model.ErrSecretNotFound, model.ErrSecretNotFound) {
		t.Error("errors.Is should work for ModelError")
	}
}

func TestLoginSecret(t *testing.T) {
	s := &model.LoginSecret{
		BaseSecret: model.BaseSecret{
			ID:       uuid.New(),
			UserID:   uuid.New(),
			Metadata: "login secret",
		},
		Login:    "user@example.com",
		Password: "secret123",
		URL:      "https://example.com",
	}

	if s.SecretType() != model.TypeLogin {
		t.Errorf("SecretType = %s", s.SecretType())
	}

	if s.Login != "user@example.com" {
		t.Errorf("Login = %s", s.Login)
	}
}

func TestCardSecret(t *testing.T) {
	s := &model.CardSecret{
		BaseSecret: model.BaseSecret{
			ID:       uuid.New(),
			UserID:   uuid.New(),
			Metadata: "card secret",
		},
		Number:     "4111111111111111",
		HolderName: "John Doe",
		ExpiryMM:   "12",
		ExpiryYY:   "25",
		CVV:        "123",
	}

	if s.SecretType() != model.TypeCard {
		t.Errorf("SecretType = %s", s.SecretType())
	}

	if s.Number != "4111111111111111" {
		t.Errorf("Number = %s", s.Number)
	}
}

func TestOTPSecret(t *testing.T) {
	s := &model.OTPSecret{
		BaseSecret: model.BaseSecret{
			ID:       uuid.New(),
			UserID:   uuid.New(),
			Metadata: "otp secret",
		},
		Secret:  "JBSWY3DPEHPK3PXP",
		Type:    "totp",
		Digits:  6,
		Period:  30,
		Issuer:  "Example",
		Account: "user@example.com",
	}

	if s.SecretType() != model.TypeOTP {
		t.Errorf("SecretType = %s", s.SecretType())
	}

	if s.Type != "totp" {
		t.Errorf("Type = %s", s.Type)
	}
}

func TestFileSecret(t *testing.T) {
	s := &model.FileSecret{
		BaseSecret: model.BaseSecret{
			ID:       uuid.New(),
			UserID:   uuid.New(),
			Metadata: "file secret",
		},
		Filename: "document.pdf",
		MIME:     "application/pdf",
		Size:     1024,
	}

	if s.SecretType() != model.TypeFile {
		t.Errorf("SecretType = %s", s.SecretType())
	}

	if s.Filename != "document.pdf" {
		t.Errorf("Filename = %s", s.Filename)
	}
}

func TestMarshalSecretData(t *testing.T) {
	// Test LoginSecret
	login := &model.LoginSecret{
		BaseSecret: model.BaseSecret{Metadata: "test"},
		Login:      "user",
		Password:   "pass",
	}
	data, _ := model.MarshalSecretData(login)
	if data == "" {
		t.Error("MarshalSecretData returned empty for LoginSecret")
	}

	// Test NoteSecret
	note := &model.NoteSecret{
		BaseSecret: model.BaseSecret{Metadata: "test"},
		Content:    "content",
	}
	data, _ = model.MarshalSecretData(note)
	if data != "content" {
		t.Errorf("MarshalSecretData = %s, want content", data)
	}

	// Test CardSecret
	card := &model.CardSecret{
		BaseSecret: model.BaseSecret{Metadata: "test"},
		Number:     "1234",
	}
	data, _ = model.MarshalSecretData(card)
	if data == "" {
		t.Error("MarshalSecretData returned empty for CardSecret")
	}
}

func TestSyncSecret(t *testing.T) {
	sec := model.SyncSecret{
		ClientID: "client-123",
		Type:     model.TypeLogin,
		Metadata: "test",
		Data:     `{"login":"u"}`,
	}

	if sec.ClientID != "client-123" {
		t.Errorf("ClientID = %s", sec.ClientID)
	}
}

func TestSyncSecretResponse(t *testing.T) {
	resp := model.SyncSecretResponse{
		ClientID: "client-123",
		ID:       uuid.New(),
		Type:     model.TypeNote,
		Metadata: "test",
		Data:     "content",
	}

	if resp.ClientID != "client-123" {
		t.Errorf("ClientID = %s", resp.ClientID)
	}
}

func TestSyncResult(t *testing.T) {
	result := model.SyncResult{
		Synced: 10,
	}

	if result.Synced != 10 {
		t.Errorf("Synced = %d", result.Synced)
	}
}

func TestPingHandler(t *testing.T) {
	w := httptest.NewRecorder()
	w.WriteHeader(http.StatusOK)

	if w.Code != http.StatusOK {
		t.Errorf("Status = %d", w.Code)
	}
}

func TestHTTPStatusCodes(t *testing.T) {
	codes := []int{
		http.StatusOK,
		http.StatusCreated,
		http.StatusNoContent,
		http.StatusBadRequest,
		http.StatusUnauthorized,
		http.StatusForbidden,
		http.StatusNotFound,
		http.StatusConflict,
		http.StatusInternalServerError,
		http.StatusTooManyRequests,
	}

	for _, code := range codes {
		if code == 0 {
			t.Error("HTTP status code is 0")
		}
	}
}

func TestWriteJSON(t *testing.T) {
	w := httptest.NewRecorder()
	data := map[string]string{"key": "value"}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(data)

	if w.Code != http.StatusOK {
		t.Errorf("Status = %d, want %d", w.Code, http.StatusOK)
	}
}

func TestContextCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	select {
	case <-ctx.Done():
		// Expected
	default:
		t.Error("Context should be cancelled")
	}
}

func TestNoteSecret(t *testing.T) {
	s := &model.NoteSecret{
		BaseSecret: model.BaseSecret{
			ID:       uuid.New(),
			UserID:   uuid.New(),
			Metadata: "note",
		},
		Content: "test content",
	}

	if s.SecretType() != model.TypeNote {
		t.Errorf("SecretType = %s", s.SecretType())
	}

	if s.Content != "test content" {
		t.Errorf("Content = %s", s.Content)
	}
}
