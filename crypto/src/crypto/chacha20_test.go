package crypto

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"testing"

	"golang.org/x/crypto/chacha20"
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

	ciphertext, err := Xchacha20XOREncrypt(plaintext, key)
	if err != nil {
		t.Error(err)
		return
	}

	t.Log(string(ciphertext))
	t.Log(hex.EncodeToString(ciphertext))

	r, err := Xchacha20XORDecrypt(ciphertext, key)
	if err != nil {
		t.Error(err)
		return
	}

	if !bytes.Equal(plaintext, r) {
		t.Error("not Equal")
	}
}

// 复用 src 内存进行 XOR
func TestXchacha20MemUsage(t *testing.T) {
	ori := []byte("hello world") // for Comparison
	src := []byte("hello world")

	key := make([]byte, chacha20poly1305.KeySize)
	if _, err := rand.Read(key); err != nil {
		t.Error(err)
		return
	}

	nonce := make([]byte, chacha20.NonceSizeX)
	if _, err := rand.Read(nonce); err != nil {
		t.Error(err)
		return
	}

	cipher, err := chacha20.NewUnauthenticatedCipher(key, nonce)
	if err != nil {
		t.Error(err)
		return
	}

	// 正常不复用 src 的内存
	ct := make([]byte, len(src))
	cipher.XORKeyStream(ct, src)
	if !bytes.Equal(ori, src) {
		t.Error("src: Not Equal")
	}

	// ERROR: 没有重置 counter, 结果错误.
	dst := make([]byte, len(ct))
	cipher.XORKeyStream(dst, ct)
	if !bytes.Equal(ori, dst) {
		t.Error("Counter Not Reset: Not Equal")
	}

	// OK: 重置 counter, 结果正确.
	c2, _ := chacha20.NewUnauthenticatedCipher(key, nonce)
	dst2 := make([]byte, len(ct))
	c2.XORKeyStream(dst2, ct)
	if !bytes.Equal(ori, dst2) {
		t.Error("Counter Reset: Not Equal")
	}

	// VVI: 结果不对, 因为 cipher 有 counter 计数器. 第一次 XOR 加密之后, counter 需要重置才能 XOR 解密.
	for range 2 {
		// OK: 重置 counter, 结果正确.
		c3, _ := chacha20.NewUnauthenticatedCipher(key, nonce)
		c3.XORKeyStream(src, src)
	}
	if !bytes.Equal(ori, src) {
		t.Error("Counter Reset: Not Equal")
	}

	// ERROR: 手动重置 counter
	// cipher.SetCounter(0)  // chacha20: SetCounter attempted to rollback counter

	// ERROR: 没有重置 counter, 结果错误.
	cipher.XORKeyStream(src, src)
	cipher.XORKeyStream(src, src)
	if !bytes.Equal(ori, src) {
		t.Error("Counter Not Reset: Not Equal")
	}
}
