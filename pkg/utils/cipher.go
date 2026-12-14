package utils

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"

	"GoRestify/pkg/pkg_err"
	"golang.org/x/crypto/hkdf"
)

const (
	aesKeySize = 32
	hkdfInfo   = "nspackage-aes-gcm-v1"
)

func deriveKey(secret string) (key []byte, err error) {
	if secret == "" {
		err = pkg_err.New("cipher secret is empty", "E1121830").
			Custom(pkg_err.InternalServerErr).Message(pkg_err.SomethingWentWrong).Build()
		return
	}

	key = make([]byte, aesKeySize)
	kdf := hkdf.New(sha256.New, []byte(secret), nil, []byte(hkdfInfo))
	if _, err = io.ReadFull(kdf, key); err != nil {
		err = pkg_err.New(fmt.Sprintf("Failed to derive cipher key: %v", err), "E1121831").
			Custom(pkg_err.InternalServerErr).Message(pkg_err.SomethingWentWrong).Build()
		return
	}
	return
}

func newGCM(secret string) (gcm cipher.AEAD, err error) {
	var key []byte
	if key, err = deriveKey(secret); err != nil {
		return
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		err = pkg_err.New(fmt.Sprintf("Failed to created Cipher: %v", err), "E1121827").
			Custom(pkg_err.InternalServerErr).Message(pkg_err.SomethingWentWrong).Build()
		return
	}

	gcm, err = cipher.NewGCM(block)
	if err != nil {
		err = pkg_err.New(fmt.Sprintf("Failed to created Cipher: %v", err), "E1121828").
			Custom(pkg_err.InternalServerErr).Message(pkg_err.SomethingWentWrong).Build()
	}
	return
}

// Encrypt encrypts text with AES-256-GCM.
// A random nonce is generated per call and prepended to the ciphertext (base64).
// The secret is stretched with HKDF, so it does not have to be an AES key length.
func Encrypt(text, secret string) (encode string, err error) {
	gcm, err := newGCM(secret)
	if err != nil {
		return
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		err = pkg_err.New(fmt.Sprintf("Failed to created Cipher: %v", err), "E1121829").
			Custom(pkg_err.InternalServerErr).Message(pkg_err.SomethingWentWrong).Build()
		return
	}

	sealed := gcm.Seal(nonce, nonce, []byte(text), nil)
	encode = base64.StdEncoding.EncodeToString(sealed)
	return
}

// Decrypt decrypts a payload produced by Encrypt.
// Tampered or truncated input fails authentication and returns an error.
func Decrypt(text, secret string) (decode string, err error) {
	gcm, err := newGCM(secret)
	if err != nil {
		return
	}

	raw, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		err = pkg_err.New(fmt.Sprintf("Failed to decode text: %v", err), "E1141301").
			Custom(pkg_err.InternalServerErr).Message(pkg_err.SomethingWentWrong).Build()
		return
	}

	nonceSize := gcm.NonceSize()
	if len(raw) < nonceSize {
		err = pkg_err.New("cipher text is too short", "E1141302").
			Custom(pkg_err.InternalServerErr).Message(pkg_err.SomethingWentWrong).Build()
		return
	}

	plainText, err := gcm.Open(nil, raw[:nonceSize], raw[nonceSize:], nil)
	if err != nil {
		err = pkg_err.New(fmt.Sprintf("Failed to decode text: %v", err), "E1141303").
			Custom(pkg_err.InternalServerErr).Message(pkg_err.SomethingWentWrong).Build()
		return
	}

	decode = string(plainText)
	return
}
