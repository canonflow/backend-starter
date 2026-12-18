package repository

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"io"
)

type aesGcmSecurity struct{}

var _ ISecurity = (*aesGcmSecurity)(nil) // Compile Check

func NewAesGCMSecurity() ISecurity {
	return &aesGcmSecurity{}
}

func newGCM(key string) (cipher.AEAD, error) {
	k, err := decodeKey(key)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(k)
	if err != nil {
		return nil, err
	}

	return cipher.NewGCM(block)
}

func (r *aesGcmSecurity) Encrypt(plainText, key string) (string, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// output = nonce || ciphertext || tag
	out := gcm.Seal(nonce, nonce, []byte(plainText), nil)
	return base64.StdEncoding.EncodeToString(out), nil
}

func (r *aesGcmSecurity) Decrypt(cipherText, key string) (string, error) {
	gcm, err := newGCM(key)
	if err != nil {
		return "", err
	}

	data, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		return "", err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize+gcm.Overhead() {
		return "", ErrInvalidCipherText
	}

	nonce, ct := data[:nonceSize], data[nonceSize:]
	plain, err := gcm.Open(nil, nonce, ct, nil)
	if err != nil {
		return "", ErrInvalidCipherText
	}

	return string(plain), nil
}
