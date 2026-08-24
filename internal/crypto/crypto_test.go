// Package crypto provides tests for encryption.
package crypto

import (
	"bytes"
	"testing"
)

func TestNewEncrypter(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	enc, err := NewEncrypter(key)
	if err != nil {
		t.Fatalf("NewEncrypter() error = %v", err)
	}
	if enc == nil {
		t.Fatal("NewEncrypter() returned nil")
	}
}

func TestNewEncrypterInvalidKey(t *testing.T) {
	tests := []struct {
		name string
		key  []byte
	}{
		{"empty", []byte{}},
		{"short", []byte("short")},
		{"long", []byte("0123456789abcdef0123456789abcdef0123456789abcdef")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewEncrypter(tt.key)
			if err != ErrInvalidKeySize {
				t.Errorf("NewEncrypter() error = %v, want %v", err, ErrInvalidKeySize)
			}
		})
	}
}

func TestEncrypterEncryptNotNil(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	enc, _ := NewEncrypter(key)

	ct, err := enc.Encrypt(nil, []byte("test"))
	if err != nil {
		t.Fatalf("Encrypt() error = %v", err)
	}
	if len(ct) == 0 {
		t.Error("Ciphertext should not be empty")
	}
}

func TestEncrypterDecryptShort(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	enc, _ := NewEncrypter(key)

	tests := []struct {
		name string
		ct   []byte
	}{
		{"short", []byte("short")},
		{"nil", nil},
		{"empty", []byte{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := enc.Decrypt(tt.ct)
			if err != ErrCiphertextShort {
				t.Errorf("Decrypt() error = %v, want %v", err, ErrCiphertextShort)
			}
		})
	}
}

func TestEncrypterRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	enc, _ := NewEncrypter(key)

	plaintext := []byte("test data for encryption")
	ciphertext, err := enc.Encrypt(nil, plaintext)
	if err != nil {
		t.Fatalf("Encrypt() error = %v", err)
	}

	decrypted, err := enc.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decrypt() error = %v", err)
	}

	if string(decrypted) != string(plaintext) {
		t.Errorf("Decrypted = %s, want %s", string(decrypted), string(plaintext))
	}
}

func TestEncrypterDifferentCiphertexts(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	enc, _ := NewEncrypter(key)

	ct1, _ := enc.Encrypt(nil, []byte("test"))
	ct2, _ := enc.Encrypt(nil, []byte("test"))

	if bytes.Equal(ct1, ct2) {
		t.Error("Encrypt() should produce different ciphertexts")
	}
}

func TestEncrypterWrongKey(t *testing.T) {
	key1 := []byte("0123456789abcdef0123456789abcdef")
	key2 := []byte("fedcba9876543210fedcba9876543210")

	enc1, _ := NewEncrypter(key1)
	enc2, _ := NewEncrypter(key2)

	ct, _ := enc1.Encrypt(nil, []byte("secret"))

	_, err := enc2.Decrypt(ct)
	if err == nil {
		t.Error("Decrypt() with wrong key should fail")
	}
}

func TestEncrypterTampered(t *testing.T) {
	key := []byte("0123456789abcdef0123456789abcdef")
	enc, _ := NewEncrypter(key)

	ct, _ := enc.Encrypt(nil, []byte("test"))
	if len(ct) > 0 {
		ct[len(ct)-1] ^= 0xFF
	}

	_, err := enc.Decrypt(ct)
	if err == nil {
		t.Error("Decrypt() with tampered ciphertext should fail")
	}
}

func TestConstants(t *testing.T) {
	if KeySize != 32 {
		t.Errorf("KeySize = %d, want 32", KeySize)
	}
	if NonceSize != 12 {
		t.Errorf("NonceSize = %d, want 12", NonceSize)
	}
}

func TestErrors(t *testing.T) {
	if ErrInvalidKeySize.Error() != "invalid key size" {
		t.Errorf("ErrInvalidKeySize = %s", ErrInvalidKeySize.Error())
	}
	if ErrCiphertextShort.Error() != "ciphertext too short" {
		t.Errorf("ErrCiphertextShort = %s", ErrCiphertextShort.Error())
	}
}

func BenchmarkEncrypt(b *testing.B) {
	key := []byte("0123456789abcdef0123456789abcdef")
	enc, _ := NewEncrypter(key)
	plaintext := []byte("benchmark data")

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		enc.Encrypt(nil, plaintext)
	}
}
