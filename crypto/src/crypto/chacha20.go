package crypto

import (
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
	"slices"

	"golang.org/x/crypto/chacha20"
	"golang.org/x/crypto/chacha20poly1305"
)

func Chacha20Encrypt(key, plaintext, aad []byte, xchacha bool) ([]byte, error) {
	var (
		aead cipher.AEAD
		err  error
	)

	if xchacha {
		// Xchacha20, len(nonce) == 24, 更好的避免重复
		aead, err = chacha20poly1305.NewX(key)
	} else {
		// chacha20, len(nonce) == 12
		aead, err = chacha20poly1305.New(key)
	}
	if err != nil {
		return nil, err
	}

	fmt.Printf("nonce size: %d\n", aead.NonceSize())

	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	ciphertext := aead.Seal(nonce, nonce, plaintext, aad)
	return ciphertext, nil
}

func Chacha20Decrypt(key, ciphertext, aad []byte, xchacha bool) ([]byte, error) {
	var (
		aead cipher.AEAD
		err  error
	)

	if xchacha {
		// Xchacha20
		aead, err = chacha20poly1305.NewX(key)
	} else {
		// chacha20
		aead, err = chacha20poly1305.New(key)
	}
	if err != nil {
		return nil, err
	}

	fmt.Printf("overhead: %d\n", aead.Overhead())

	nonceSize := aead.NonceSize()
	overhead := aead.Overhead() // 16 字节 (Poly1305 认证标签长度)

	if len(ciphertext) < nonceSize+overhead {
		return nil, errors.New("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]

	plaintext, err := aead.Open(nil, nonce, ciphertext, aad)
	if err != nil {
		return nil, fmt.Errorf("decryption or authentication failed: %w", err)
	}

	return plaintext, nil
}

// 根据 nonce 的长度自动切换模式——传入 12 字节跑标准 ChaCha20，传入 24 字节自动跑 XChaCha20
func Chacha20XOR(key, payload, nonce []byte) (dst, newNonce []byte, err error) {
	nonceLen := len(nonce)
	switch nonceLen {
	case 0:
		nonce = make([]byte, chacha20.NonceSizeX)
		if _, err := rand.Read(nonce); err != nil {
			return nil, nil, err
		}

		newNonce = nonce
	case chacha20.NonceSize:
		newNonce = nil

	case chacha20.NonceSizeX:
		newNonce = nil

	default:
		return nil, nil, fmt.Errorf("nonce len error: %d", nonceLen)
	}

	cipher, err := chacha20.NewUnauthenticatedCipher(key, nonce)
	if err != nil {
		return nil, nil, err
	}

	ciphertext := make([]byte, len(payload))
	cipher.XORKeyStream(ciphertext, payload)

	return ciphertext, newNonce, nil
}

func Xchacha20XOREncrypt(plaintext, key []byte) ([]byte, error) {
	nonce := make([]byte, chacha20.NonceSizeX)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	cipher, err := chacha20.NewUnauthenticatedCipher(key, nonce)
	if err != nil {
		return nil, err
	}

	dst := make([]byte, len(plaintext))
	cipher.XORKeyStream(dst, plaintext)

	return slices.Concat(nonce, dst), nil
}

func Xchacha20XORDecrypt(payload, key []byte) ([]byte, error) {
	nonce, encryptedData := payload[:chacha20.NonceSizeX], payload[chacha20.NonceSizeX:]

	cipher, err := chacha20.NewUnauthenticatedCipher(key, nonce)
	if err != nil {
		return nil, err
	}

	dst := make([]byte, len(encryptedData))
	cipher.XORKeyStream(dst, encryptedData)

	return dst, nil
}
