// FIPS 203
// mlkem 是一种后量子密码学算法, 主要用于密钥封装和交换. 类似 Diffie-Hellman.
// Diffie-Hellman 和 mlkem 都不能防止 MIM 攻击.
// 数据加密工作交给 XChaCha20 / AES 等对称加密算法.
// 设计中每次新建立连接会重新生成一次 shared key.

package crypto_test

import (
	"bytes"
	"crypto/mlkem"
	"testing"
)

func TestMlkem(t *testing.T) {
	// Alice 生成私钥
	secretKeyA, err := mlkem.GenerateKey1024() // OR GenerateKey768()
	if err != nil {
		t.Error(err)
		return
	}

	// 生成 public key, 仅凭公钥 public key, 无法恢复出 shared key.
	pubkeyBytes := secretKeyA.EncapsulationKey().Bytes()

	// give public key to Bob

	// Bob
	// 通过 pubkey bytes 还原出 public key.
	pubkey, err := mlkem.NewEncapsulationKey1024(pubkeyBytes)
	if err != nil {
		t.Error(err)
		return
	}
	if !bytes.Equal(pubkeyBytes, pubkey.Bytes()) {
		t.Error("pubkeys are not Equal")
		return
	}

	// 通过 public key 生成 ciphertext, 和 shared key.
	// ciphertext 设计目的就是在不安全 (公网, 明文, 受监控) 信道上公开传输.
	sharedKeyB, ciphertext := pubkey.Encapsulate()
	t.Logf("ciphertext: %d", len(ciphertext))
	t.Logf("sharedKeyB: %d", len(sharedKeyB))

	// return cipher to Alice

	// Alice
	// 通过 cipher 生成 shared key.
	sharedKeyA, err := secretKeyA.Decapsulate(ciphertext)
	if err != nil {
		t.Error(err)
		return
	}
	t.Logf("sharedKeyA: %d", len(sharedKeyA))

	// shared key 一样, 使用对称加密.
	if !bytes.Equal(sharedKeyA, sharedKeyB) {
		t.Error("shared Key are not Equal")
		return
	}
}
