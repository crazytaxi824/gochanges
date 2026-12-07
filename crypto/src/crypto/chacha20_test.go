package crypto

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"testing"

	"golang.org/x/crypto/chacha20poly1305"
)

func TestChacha20(t *testing.T) {
	plain := []byte("hello world")
	aad := []byte("ABC")
	xchacha := true

	key := make([]byte, chacha20poly1305.KeySize)
	if _, err := rand.Read(key); err != nil {
		t.Error(err)
		return
	}

	cipher, err := Chacha20Encrypt(key, plain, aad, xchacha)
	if err != nil {
		t.Error(err)
		return
	}

	t.Log(hex.EncodeToString(cipher))
	t.Log(string(cipher))

	r, err := Chacha20Decrypt(key, cipher, aad, xchacha)
	if err != nil {
		t.Error(err)
		return
	}

	if !bytes.Equal(plain, r) {
		t.Error("not Equal")
	}
}

func TestChacha20XOR(t *testing.T) {
	plain := []byte("hello world")

	key := make([]byte, chacha20poly1305.KeySize)
	if _, err := rand.Read(key); err != nil {
		t.Error(err)
		return
	}

	cipher, nonce, err := Chacha20XOR(key, plain, nil)
	if err != nil {
		t.Error(err)
		return
	}

	t.Log(hex.EncodeToString(cipher))
	t.Log(string(cipher))

	r, _, err := Chacha20XOR(key, cipher, nonce)
	if err != nil {
		t.Error(err)
		return
	}

	if !bytes.Equal(plain, r) {
		t.Error("not Equal")
	}
}

func TestXchacha20XOR(t *testing.T) {
	plaintext := []byte("hello world")

	key := make([]byte, chacha20poly1305.KeySize)
	if _, err := rand.Read(key); err != nil {
		t.Error(err)
		return
	}

	ciphertext, nonce, err := Xchacha20XOREncrypt(key, plaintext)
	if err != nil {
		t.Error(err)
		return
	}

	t.Log(string(ciphertext))
	t.Log(hex.EncodeToString(ciphertext))

	r, err := Xchacha20XORDecrypt(key, ciphertext, nonce)
	if err != nil {
		t.Error(err)
		return
	}

	if !bytes.Equal(plaintext, r) {
		t.Error("not Equal")
	}
}
