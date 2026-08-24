// Package crypto provides encryption utilities using AES-256-GCM.
// Optimized for memory and CPU efficiency.
package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"

	"golang.org/x/crypto/scrypt"
)

// Errors
var (
	ErrInvalidKeySize   = errors.New("invalid key size")
	ErrCiphertextShort  = errors.New("ciphertext too short")
	ErrDecryptionFailed = errors.New("decryption failed")
)

// KeySize is AES-256 key size in bytes.
const KeySize = 32

// NonceSize is GCM nonce size in bytes.
const NonceSize = 12

// Scrypt derives a key using scrypt with recommended parameters.
func Scrypt(password, salt []byte) ([]byte, error) {
	return scrypt.Key(password, salt, 32768, 8, 1, 32)
}

// Encrypter provides AEAD encryption using AES-256-GCM.
type Encrypter struct {
	gcm cipher.AEAD
}

// NewEncrypter creates an Encrypter.
func NewEncrypter(key []byte) (*Encrypter, error) {
	if len(key) != KeySize {
		return nil, ErrInvalidKeySize
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	return &Encrypter{gcm: gcm}, nil
}

// Encrypt encrypts plaintext using AES-256-GCM.
// Returns: nonce || ciphertext || tag
func (e *Encrypter) Encrypt(dst, plaintext []byte) ([]byte, error) {
	nonce := make([]byte, NonceSize)
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	return e.gcm.Seal(nonce, nonce, plaintext, nil), nil
}

// Decrypt decrypts ciphertext.
func (e *Encrypter) Decrypt(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) < NonceSize+e.gcm.Overhead() {
		return nil, ErrCiphertextShort
	}

	nonce := ciphertext[:NonceSize]
	ct := ciphertext[NonceSize:]

	return e.gcm.Open(nil, nonce, ct, nil)
}

// EncryptValue encrypts with pre-allocated output.
func (e *Encrypter) EncryptValue(plaintext []byte) ([]byte, error) {
	buf := make([]byte, NonceSize, NonceSize+e.gcm.Overhead()+len(plaintext))
	return e.Encrypt(buf[:0], plaintext)
}
