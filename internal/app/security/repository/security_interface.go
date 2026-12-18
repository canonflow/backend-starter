package repository

import "errors"

// KeySize for AES-256 is 32 bytes.
const KeySize = 32

var (
	ErrInvalidKeySize    = errors.New("key must be exactly 32 bytes for AES-256")
	ErrInvalidCipher     = errors.New("ciphertext is too short or not a multiple of the block size")
	ErrInvalidPadding    = errors.New("invalid padding")
	ErrInvalidCipherText = errors.New("invalid ciphertext")
)

type ISecurity interface {
	Encrypt(text, key string) (string, error)
	Decrypt(cipherText, key string) (string, error)
}
