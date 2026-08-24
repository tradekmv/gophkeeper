// Package model provides tests for data models.
package model

import (
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestSecretTypes(t *testing.T) {
	types := []SecretType{TypeLogin, TypeNote, TypeCard, TypeFile, TypeOTP}
	expected := []string{"login", "note", "card", "file", "otp"}
	for i, typ := range types {
		if string(typ) != expected[i] {
			t.Errorf("Type = %s, want %s", typ, expected[i])
		}
	}
}

func TestSecretTypeString(t *testing.T) {
	if string(TypeLogin) != "login" {
		t.Errorf("TypeLogin = %s", TypeLogin)
	}
	if string(TypeNote) != "note" {
		t.Errorf("TypeNote = %s", TypeNote)
	}
	if string(TypeCard) != "card" {
		t.Errorf("TypeCard = %s", TypeCard)
	}
	if string(TypeFile) != "file" {
		t.Errorf("TypeFile = %s", TypeFile)
	}
	if string(TypeOTP) != "otp" {
		t.Errorf("TypeOTP = %s", TypeOTP)
	}
}

func TestSecretInterface(t *testing.T) {
	var s Secret = &NoteSecret{
		BaseSecret: BaseSecret{
			ID:       uuid.New(),
			UserID:   uuid.New(),
			Metadata: "test",
		},
		Content: "content",
	}

	if s.SecretType() != TypeNote {
		t.Errorf("SecretType() = %s", s.SecretType())
	}
	if s.GetMetadata() != "test" {
		t.Errorf("GetMetadata() = %s", s.GetMetadata())
	}
}

func TestBaseSecretGetters(t *testing.T) {
	id := uuid.New()
	uid := uuid.New()
	now := time.Now()

	bs := BaseSecret{
		ID:        id,
		UserID:    uid,
		Metadata:  "meta",
		CreatedAt: now,
		UpdatedAt: now,
	}

	if bs.GetID() != id {
		t.Errorf("GetID() = %s", bs.GetID())
	}
	if bs.GetUserID() != uid {
		t.Errorf("GetUserID() = %s", bs.GetUserID())
	}
	if bs.GetMetadata() != "meta" {
		t.Errorf("GetMetadata() = %s", bs.GetMetadata())
	}
	if bs.GetCreatedAt() != now {
		t.Errorf("GetCreatedAt() = %s", bs.GetCreatedAt())
	}
	if bs.GetUpdatedAt() != now {
		t.Errorf("GetUpdatedAt() = %s", bs.GetUpdatedAt())
	}
}

func TestBaseSecretSetMetadata(t *testing.T) {
	bs := &BaseSecret{Metadata: "old"}
	bs.SetMetadata("new")
	if bs.Metadata != "new" {
		t.Errorf("SetMetadata() failed, got %s", bs.Metadata)
	}
}

func TestLoginSecret(t *testing.T) {
	id := uuid.New()
	uid := uuid.New()

	s := &LoginSecret{
		BaseSecret: BaseSecret{
			ID:       id,
			UserID:   uid,
			Metadata: "login secret",
		},
		Login:    "user@example.com",
		Password: "secret123",
		URL:      "https://example.com",
	}

	if s.SecretType() != TypeLogin {
		t.Errorf("SecretType() = %s", s.SecretType())
	}
	if s.Login != "user@example.com" {
		t.Errorf("Login = %s", s.Login)
	}
	if s.Password != "secret123" {
		t.Errorf("Password = %s", s.Password)
	}
	if s.URL != "https://example.com" {
		t.Errorf("URL = %s", s.URL)
	}
	if s.GetID() != id {
		t.Errorf("GetID() = %s", s.GetID())
	}
}

func TestLoginSecretJSON(t *testing.T) {
	s := LoginSecret{
		Login:    "user",
		Password: "pass",
		URL:      "http://example.com",
	}

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var decoded LoginSecret
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if decoded.Login != "user" {
		t.Errorf("Login = %s", decoded.Login)
	}
}

func TestNoteSecret(t *testing.T) {
	id := uuid.New()
	uid := uuid.New()

	s := &NoteSecret{
		BaseSecret: BaseSecret{
			ID:       id,
			UserID:   uid,
			Metadata: "note",
		},
		Content: "This is my secret note",
	}

	if s.SecretType() != TypeNote {
		t.Errorf("SecretType() = %s", s.SecretType())
	}
	if s.Content != "This is my secret note" {
		t.Errorf("Content = %s", s.Content)
	}
	if s.GetID() != id {
		t.Errorf("GetID() = %s", s.GetID())
	}
}

func TestNoteSecretEmpty(t *testing.T) {
	s := &NoteSecret{Content: ""}
	if s.Content != "" {
		t.Errorf("Content should be empty")
	}
}

func TestCardSecret(t *testing.T) {
	id := uuid.New()
	uid := uuid.New()

	s := &CardSecret{
		BaseSecret: BaseSecret{
			ID:       id,
			UserID:   uid,
			Metadata: "card secret",
		},
		Number:     "4111111111111111",
		HolderName: "John Doe",
		ExpiryMM:   "12",
		ExpiryYY:   "25",
		CVV:        "123",
	}

	if s.SecretType() != TypeCard {
		t.Errorf("SecretType() = %s", s.SecretType())
	}
	if s.Number != "4111111111111111" {
		t.Errorf("Number = %s", s.Number)
	}
	if s.HolderName != "John Doe" {
		t.Errorf("HolderName = %s", s.HolderName)
	}
	if s.ExpiryMM != "12" {
		t.Errorf("ExpiryMM = %s", s.ExpiryMM)
	}
	if s.ExpiryYY != "25" {
		t.Errorf("ExpiryYY = %s", s.ExpiryYY)
	}
	if s.CVV != "123" {
		t.Errorf("CVV = %s", s.CVV)
	}
}

func TestCardSecretJSON(t *testing.T) {
	s := CardSecret{
		Number:     "1234567890123456",
		HolderName: "Jane",
		ExpiryMM:   "06",
		ExpiryYY:   "30",
		CVV:        "456",
	}

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var decoded CardSecret
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if decoded.Number != "1234567890123456" {
		t.Errorf("Number = %s", decoded.Number)
	}
}

func TestFileSecret(t *testing.T) {
	id := uuid.New()
	uid := uuid.New()

	s := &FileSecret{
		BaseSecret: BaseSecret{
			ID:       id,
			UserID:   uid,
			Metadata: "file secret",
		},
		Filename: "document.pdf",
		MIME:     "application/pdf",
		Size:     1024 * 100,
	}

	if s.SecretType() != TypeFile {
		t.Errorf("SecretType() = %s", s.SecretType())
	}
	if s.Filename != "document.pdf" {
		t.Errorf("Filename = %s", s.Filename)
	}
	if s.MIME != "application/pdf" {
		t.Errorf("MIME = %s", s.MIME)
	}
	if s.Size != 102400 {
		t.Errorf("Size = %d", s.Size)
	}
}

func TestFileSecretJSON(t *testing.T) {
	s := FileSecret{
		Filename: "test.txt",
		MIME:     "text/plain",
		Size:     1024,
	}

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var decoded FileSecret
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if decoded.Filename != "test.txt" {
		t.Errorf("Filename = %s", decoded.Filename)
	}
	if decoded.Size != 1024 {
		t.Errorf("Size = %d", decoded.Size)
	}
}

func TestOTPSecret(t *testing.T) {
	id := uuid.New()
	uid := uuid.New()

	s := &OTPSecret{
		BaseSecret: BaseSecret{
			ID:       id,
			UserID:   uid,
			Metadata: "otp secret",
		},
		Secret:  "JBSWY3DPEHPK3PXP",
		Type:    "totp",
		Digits:  6,
		Period:  30,
		Counter: 0,
		Issuer:  "Example",
		Account: "user@example.com",
	}

	if s.SecretType() != TypeOTP {
		t.Errorf("SecretType() = %s", s.SecretType())
	}
	if s.Secret != "JBSWY3DPEHPK3PXP" {
		t.Errorf("Secret = %s", s.Secret)
	}
	if s.Type != "totp" {
		t.Errorf("Type = %s", s.Type)
	}
	if s.Digits != 6 {
		t.Errorf("Digits = %d", s.Digits)
	}
	if s.Period != 30 {
		t.Errorf("Period = %d", s.Period)
	}
	if s.Counter != 0 {
		t.Errorf("Counter = %d", s.Counter)
	}
	if s.Issuer != "Example" {
		t.Errorf("Issuer = %s", s.Issuer)
	}
	if s.Account != "user@example.com" {
		t.Errorf("Account = %s", s.Account)
	}
}

func TestOTPSecretHOTP(t *testing.T) {
	s := &OTPSecret{
		Type:    "hotp",
		Digits:  8,
		Counter: 100,
	}

	if s.Type != "hotp" {
		t.Errorf("Type = %s", s.Type)
	}
	if s.Digits != 8 {
		t.Errorf("Digits = %d", s.Digits)
	}
	if s.Counter != 100 {
		t.Errorf("Counter = %d", s.Counter)
	}
}

func TestOTPSecretJSON(t *testing.T) {
	s := OTPSecret{
		Secret:  "BASE32SECRET",
		Type:    "totp",
		Digits:  6,
		Period:  30,
		Issuer:  "Test",
		Account: "test@test.com",
	}

	data, err := json.Marshal(s)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var decoded OTPSecret
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if decoded.Secret != "BASE32SECRET" {
		t.Errorf("Secret = %s", decoded.Secret)
	}
}

func TestUser(t *testing.T) {
	id := uuid.New()
	now := time.Now()

	u := &User{
		ID:           id,
		Login:        "testuser",
		PasswordHash: []byte("hash123"),
		PasswordSalt: []byte("salt456"),
		CreatedAt:    now,
	}

	if u.ID != id {
		t.Errorf("ID = %s", u.ID)
	}
	if u.Login != "testuser" {
		t.Errorf("Login = %s", u.Login)
	}
	if string(u.PasswordHash) != "hash123" {
		t.Errorf("PasswordHash = %s", u.PasswordHash)
	}
	if string(u.PasswordSalt) != "salt456" {
		t.Errorf("PasswordSalt = %s", u.PasswordSalt)
	}
	if u.CreatedAt != now {
		t.Errorf("CreatedAt = %s", u.CreatedAt)
	}
}

func TestUserToResponse(t *testing.T) {
	id := uuid.New()
	now := time.Now()

	u := &User{
		ID:        id,
		Login:     "testuser",
		CreatedAt: now,
	}

	resp := u.ToResponse()
	if resp.ID != id {
		t.Errorf("ID = %s", resp.ID)
	}
	if resp.Login != "testuser" {
		t.Errorf("Login = %s", resp.Login)
	}
	if resp.CreatedAt != now {
		t.Errorf("CreatedAt = %s", resp.CreatedAt)
	}
}

func TestMarshalSecret(t *testing.T) {
	s := &LoginSecret{
		Login:    "user",
		Password: "pass",
		URL:      "http://example.com",
	}

	data, err := MarshalSecret(s)
	if err != nil {
		t.Fatalf("MarshalSecret() error = %v", err)
	}

	if len(data) == 0 {
		t.Error("MarshalSecret() returned empty data")
	}
}

func TestMarshalSecretData(t *testing.T) {
	tests := []struct {
		name   string
		secret Secret
		isJSON bool
	}{
		{
			name: "login",
			secret: &LoginSecret{
				Login:    "user",
				Password: "pass",
				URL:      "http://example.com",
			},
			isJSON: true,
		},
		{
			name: "note",
			secret: &NoteSecret{
				Content: "plain text content",
			},
			isJSON: false, // Note returns content as-is, not JSON
		},
		{
			name: "card",
			secret: &CardSecret{
				Number: "1234",
			},
			isJSON: true,
		},
		{
			name: "file",
			secret: &FileSecret{
				Filename: "test.pdf",
				MIME:     "application/pdf",
				Size:     1024,
			},
			isJSON: true,
		},
		{
			name: "otp",
			secret: &OTPSecret{
				Secret: "secret",
				Type:   "totp",
				Digits: 6,
				Period: 30,
			},
			isJSON: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			data, err := MarshalSecretData(tt.secret)
			if err != nil {
				t.Errorf("MarshalSecretData() error: %v", err)
				return
			}
			if data == "" {
				t.Error("MarshalSecretData() returned empty")
			}

			if tt.isJSON {
				var m map[string]any
				if err := json.Unmarshal([]byte(data), &m); err != nil {
					t.Errorf("MarshalSecretData() produced invalid JSON: %v", err)
				}
			}
		})
	}
}

func TestMarshalSecretDataNote(t *testing.T) {
	s := &NoteSecret{Content: "plain text content"}
	data, err := MarshalSecretData(s)
	if err != nil {
		t.Fatalf("MarshalSecretData() error: %v", err)
	}
	// Note returns content as-is
	if data != "plain text content" {
		t.Errorf("MarshalSecretData() = %s", data)
	}
}

func TestSyncRequest(t *testing.T) {
	req := SyncRequest{
		Secrets: []SyncSecret{
			{
				ClientID: "client-123",
				Type:     TypeLogin,
				Metadata: "test",
				Data:     `{"login":"user"}`,
			},
		},
	}

	if len(req.Secrets) != 1 {
		t.Errorf("Secrets count = %d", len(req.Secrets))
	}
	if req.Secrets[0].ClientID != "client-123" {
		t.Errorf("ClientID = %s", req.Secrets[0].ClientID)
	}
}

func TestSyncRequestJSON(t *testing.T) {
	data := []byte(`{"secrets":[{"client_id":"c1","type":"login","metadata":"m","data":"{}"}]}`)
	var req SyncRequest
	if err := json.Unmarshal(data, &req); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if len(req.Secrets) != 1 {
		t.Errorf("Secrets count = %d", len(req.Secrets))
	}
}

func TestSyncResponse(t *testing.T) {
	resp := SyncResponse{
		Updated: []SyncSecretResponse{
			{
				ID:       uuid.New(),
				Type:     TypeNote,
				Metadata: "test",
				Data:     "content",
			},
		},
		Deleted: []string{"id1", "id2"},
		SyncAt:  time.Now(),
	}

	if len(resp.Updated) != 1 {
		t.Errorf("Updated count = %d", len(resp.Updated))
	}
	if len(resp.Deleted) != 2 {
		t.Errorf("Deleted count = %d", len(resp.Deleted))
	}
	if resp.SyncAt.IsZero() {
		t.Error("SyncAt is zero")
	}
}

func TestSyncSecret(t *testing.T) {
	sec := SyncSecret{
		ClientID: "client-456",
		Type:     TypeCard,
		Metadata: "card",
		Data:     `{"number":"1234"}`,
	}

	if sec.ClientID != "client-456" {
		t.Errorf("ClientID = %s", sec.ClientID)
	}
	if sec.Type != TypeCard {
		t.Errorf("Type = %s", sec.Type)
	}
}

func TestSyncSecretResponse(t *testing.T) {
	resp := SyncSecretResponse{
		ClientID: "c123",
		ID:       uuid.New(),
		Type:     TypeFile,
		Metadata: "file",
		Data:     `{"filename":"test.pdf"}`,
	}

	if resp.ClientID != "c123" {
		t.Errorf("ClientID = %s", resp.ClientID)
	}
	if resp.ID == uuid.Nil {
		t.Error("ID is nil")
	}
}

func TestSyncResult(t *testing.T) {
	result := SyncResult{
		Synced: 10,
		SyncAt: time.Now(),
	}

	if result.Synced != 10 {
		t.Errorf("Synced = %d", result.Synced)
	}
	if result.SyncAt.IsZero() {
		t.Error("SyncAt is zero")
	}
}

func TestErrors(t *testing.T) {
	errs := []error{
		ErrSecretNotFound,
		ErrUserExists,
		ErrUnauthorized,
	}

	for _, err := range errs {
		if err.Error() == "" {
			t.Errorf("Error %v has empty message", err)
		}
	}

	// Test errors.Is
	if !errors.Is(ErrSecretNotFound, ErrSecretNotFound) {
		t.Error("errors.Is should work for ErrSecretNotFound")
	}
	if !errors.Is(ErrUserExists, ErrUserExists) {
		t.Error("errors.Is should work for ErrUserExists")
	}
	if !errors.Is(ErrUnauthorized, ErrUnauthorized) {
		t.Error("errors.Is should work for ErrUnauthorized")
	}
}

func TestModelError(t *testing.T) {
	e := &ModelError{Code: "TEST_ERROR", Msg: "test message"}

	if e.Error() != "TEST_ERROR: test message" {
		t.Errorf("Error() = %s", e.Error())
	}

	// Test Is method
	target := &ModelError{Code: "TEST_ERROR"}
	if !e.Is(target) {
		t.Error("Is() should return true for matching code")
	}

	target2 := &ModelError{Code: "OTHER"}
	if e.Is(target2) {
		t.Error("Is() should return false for different code")
	}
}

func TestModelErrorIsNonModel(t *testing.T) {
	e := &ModelError{Code: "TEST", Msg: "msg"}
	if e.Is(errors.New("other")) {
		t.Error("Is() should return false for non-ModelError")
	}
}

func TestRegisterRequest(t *testing.T) {
	req := RegisterRequest{
		Login:    "newuser",
		Password: "password123",
	}

	if req.Login != "newuser" {
		t.Errorf("Login = %s", req.Login)
	}
	if req.Password != "password123" {
		t.Errorf("Password = %s", req.Password)
	}
}

func TestRegisterRequestJSON(t *testing.T) {
	data := []byte(`{"login":"user","password":"pass"}`)
	var req RegisterRequest
	if err := json.Unmarshal(data, &req); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if req.Login != "user" || req.Password != "pass" {
		t.Errorf("Login or Password incorrect")
	}
}

func TestLoginRequest(t *testing.T) {
	req := LoginRequest{
		Login:    "user",
		Password: "pass",
	}

	if req.Login != "user" || req.Password != "pass" {
		t.Error("Login or Password incorrect")
	}
}

func TestLoginRequestJSON(t *testing.T) {
	data := []byte(`{"login":"test","password":"secret"}`)
	var req LoginRequest
	if err := json.Unmarshal(data, &req); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if req.Login != "test" || req.Password != "secret" {
		t.Error("Values incorrect")
	}
}

func TestErrorResponse(t *testing.T) {
	resp := ErrorResponse{
		Error:   "NOT_FOUND",
		Message: "resource not found",
	}

	if resp.Error != "NOT_FOUND" {
		t.Errorf("Error = %s", resp.Error)
	}
	if resp.Message != "resource not found" {
		t.Errorf("Message = %s", resp.Message)
	}
}

func TestErrorResponseJSON(t *testing.T) {
	resp := ErrorResponse{
		Error:   "BAD_REQUEST",
		Message: "invalid input",
	}

	data, err := json.Marshal(resp)
	if err != nil {
		t.Fatalf("Marshal() error = %v", err)
	}

	var decoded ErrorResponse
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if decoded.Error != "BAD_REQUEST" {
		t.Errorf("Error = %s", decoded.Error)
	}
}

func TestSecretRequest(t *testing.T) {
	req := SecretRequest{
		Type:     TypeLogin,
		Metadata: "login credentials",
		Data:     `{"login":"user","password":"pass"}`,
	}

	if req.Type != TypeLogin {
		t.Errorf("Type = %s", req.Type)
	}
	if req.Metadata != "login credentials" {
		t.Errorf("Metadata = %s", req.Metadata)
	}
}

func TestSecretRequestJSON(t *testing.T) {
	data := []byte(`{"type":"card","metadata":"my card","data":"{}"}`)
	var req SecretRequest
	if err := json.Unmarshal(data, &req); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if req.Type != TypeCard {
		t.Errorf("Type = %s", req.Type)
	}
}

func TestSecretResponse(t *testing.T) {
	resp := SecretResponse{
		ID:        uuid.New(),
		Type:      TypeNote,
		Metadata:  "my note",
		Data:      "note content",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if resp.ID == uuid.Nil {
		t.Error("ID is nil")
	}
	if resp.Type != TypeNote {
		t.Errorf("Type = %s", resp.Type)
	}
	if resp.CreatedAt.IsZero() {
		t.Error("CreatedAt is zero")
	}
	if resp.UpdatedAt.IsZero() {
		t.Error("UpdatedAt is zero")
	}
}

func TestSecretResponseJSON(t *testing.T) {
	data := []byte(`{"id":"00000000-0000-0000-0000-000000000001","type":"file","metadata":"file","data":"{}"}`)
	var resp SecretResponse
	if err := json.Unmarshal(data, &resp); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if resp.Type != TypeFile {
		t.Errorf("Type = %s", resp.Type)
	}
}

func TestSecretTypeConstants(t *testing.T) {
	// Verify constants are correct
	if TypeLogin != "login" {
		t.Error("TypeLogin != 'login'")
	}
	if TypeNote != "note" {
		t.Error("TypeNote != 'note'")
	}
	if TypeCard != "card" {
		t.Error("TypeCard != 'card'")
	}
	if TypeFile != "file" {
		t.Error("TypeFile != 'file'")
	}
	if TypeOTP != "otp" {
		t.Error("TypeOTP != 'otp'")
	}
}

func TestAllSecretTypesInterface(t *testing.T) {
	secrets := []Secret{
		&LoginSecret{BaseSecret: BaseSecret{ID: uuid.New(), UserID: uuid.New()}},
		&NoteSecret{BaseSecret: BaseSecret{ID: uuid.New(), UserID: uuid.New()}},
		&CardSecret{BaseSecret: BaseSecret{ID: uuid.New(), UserID: uuid.New()}},
		&FileSecret{BaseSecret: BaseSecret{ID: uuid.New(), UserID: uuid.New()}},
		&OTPSecret{BaseSecret: BaseSecret{ID: uuid.New(), UserID: uuid.New()}},
	}

	expected := []SecretType{TypeLogin, TypeNote, TypeCard, TypeFile, TypeOTP}

	for i, s := range secrets {
		if s.SecretType() != expected[i] {
			t.Errorf("Secret %d: SecretType() = %s, want %s", i, s.SecretType(), expected[i])
		}
	}
}

func TestSecretGetUserID(t *testing.T) {
	uid := uuid.New()

	secrets := []Secret{
		&LoginSecret{BaseSecret: BaseSecret{UserID: uid}},
		&NoteSecret{BaseSecret: BaseSecret{UserID: uid}},
		&CardSecret{BaseSecret: BaseSecret{UserID: uid}},
		&FileSecret{BaseSecret: BaseSecret{UserID: uid}},
		&OTPSecret{BaseSecret: BaseSecret{UserID: uid}},
	}

	for i, s := range secrets {
		if s.GetUserID() != uid {
			t.Errorf("Secret %d: GetUserID() = %s", i, s.GetUserID())
		}
	}
}

func TestSecretTimes(t *testing.T) {
	now := time.Now()

	secrets := []Secret{
		&LoginSecret{BaseSecret: BaseSecret{CreatedAt: now, UpdatedAt: now}},
		&NoteSecret{BaseSecret: BaseSecret{CreatedAt: now, UpdatedAt: now}},
		&CardSecret{BaseSecret: BaseSecret{CreatedAt: now, UpdatedAt: now}},
		&FileSecret{BaseSecret: BaseSecret{CreatedAt: now, UpdatedAt: now}},
		&OTPSecret{BaseSecret: BaseSecret{CreatedAt: now, UpdatedAt: now}},
	}

	for i, s := range secrets {
		if s.GetCreatedAt() != now {
			t.Errorf("Secret %d: GetCreatedAt() incorrect", i)
		}
		if s.GetUpdatedAt() != now {
			t.Errorf("Secret %d: GetUpdatedAt() incorrect", i)
		}
	}
}

func TestMarshalSecretDataEmpty(t *testing.T) {
	// Test with nil/empty cases
	s := &NoteSecret{}
	data, err := MarshalSecretData(s)
	if err != nil {
		t.Fatalf("MarshalSecretData() error: %v", err)
	}
	if data != "" {
		t.Errorf("Expected empty data for empty NoteSecret, got %s", data)
	}
}

func TestSyncRequestEmpty(t *testing.T) {
	req := SyncRequest{}
	if len(req.Secrets) != 0 {
		t.Error("Empty SyncRequest should have 0 secrets")
	}
}

func TestSyncResponseEmpty(t *testing.T) {
	resp := SyncResponse{}
	if len(resp.Updated) != 0 {
		t.Error("Empty SyncResponse should have 0 updated")
	}
	if len(resp.Deleted) != 0 {
		t.Error("Empty SyncResponse should have 0 deleted")
	}
}

func TestUserEmptyPassword(t *testing.T) {
	u := &User{
		Login:        "user",
		PasswordHash: nil,
		PasswordSalt: nil,
	}

	if u.PasswordHash != nil {
		t.Error("PasswordHash should be nil")
	}
	if u.PasswordSalt != nil {
		t.Error("PasswordSalt should be nil")
	}
}

func TestSecretResponseEmptyData(t *testing.T) {
	resp := SecretResponse{
		ID:   uuid.New(),
		Type: TypeNote,
	}

	if resp.Data != "" {
		t.Error("Data should be empty")
	}
	if resp.Metadata != "" {
		t.Error("Metadata should be empty")
	}
}
