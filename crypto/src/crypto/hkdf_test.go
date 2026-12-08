// 主要用于密码派生, 例如: signal protocol 使用 HKDF 通过持久密钥材料不断生成新的会话密钥，确保每次对话加密的安全性。
// eg: 用于 signal 双棘轮.
// 通过已有的密钥(高强度,长)派生出可选长度的密钥, 主要用于短期 session 使用.

package crypto_test

import (
	"crypto/hkdf"
	"crypto/sha3"
	"encoding/hex"
	"testing"
)

func TestHkdf(t *testing.T) {
	secret := []byte("secret")
	salt := []byte("random_salt") // 推荐长度至少为16字节
	keyInfo := "区分上下文, 用于区分不同用途的密钥，防止密钥重用"
	keyLen := 64

	b, err := hkdf.Key(sha3.New512, secret, salt, keyInfo, keyLen)
	if err != nil {
		t.Log(err)
		return
	}
	t.Log(hex.EncodeToString(b))

	b, _ = hkdf.Key(sha3.New512, secret, salt, keyInfo, 32)
	t.Log(hex.EncodeToString(b)) // 生成的 key 前半段是一样的
}

// NOTE: 一般情况下直接使用 Key()
func TestExtract(t *testing.T) {
	secret := []byte("secret")
	salt := []byte("random_salt") // 推荐长度至少为16字节

	// 将原始, 可能不够均匀或长度不固定的输入密钥材料(IKM)
	// (例如 ECDH 的共享点、ML-KEM 的输出、带偏差的物理随机源),
	// 结合可选的盐值(Salt), 浓缩提纯为一个固定长度,
	// 密码学意义上均匀分布的伪随机密钥(PRK, Pseudorandom Key)
	prk, err := hkdf.Extract(sha3.New512, secret, salt)
	if err != nil {
		t.Log(err)
		return
	}

	// Pseudorandom Key 长度完全取决于你传入的底层哈希函数 h 的摘要输出长度 h.Size()
	// 与输入密钥材料 (IKM) 或 Salt 的长度无关.
	// sha256.New / sha3.New256 / blake2s.New256   32-bytes
	// sha384.New / sha3.New384                    48-bytes
	// sha512.New / sha3.New512 / blake2b.New512   64-bytes
	t.Log(hex.EncodeToString(prk))
	t.Log(len(prk))

	// 无限安全地扩展为任意指定长度的密钥材料(OKM, Output Keying Material),
	// 或者派生出多把用途完全隔离的子密钥.
	okm, err := hkdf.Expand(sha3.New256, prk, "info", 48)
	if err != nil {
		t.Log(err)
		return
	}
	t.Log(hex.EncodeToString(okm))
	t.Log(len(okm))

	okm, err = hkdf.Expand(sha3.New256, prk, "info2", 32)
	if err != nil {
		t.Log(err)
		return
	}
	t.Log(hex.EncodeToString(okm))
	t.Log(len(okm))
}
