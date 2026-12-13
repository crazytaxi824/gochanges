// VVI: GOEXPERIMENT=runtimesecret for go1.27
// 在 Go 1.27 中, runtime/secret 的汇编级寄存器清零与栈帧擦除目前仅实现了 linux/amd64 和
// linux/arm64 支持, MacOS 还未实现.

package security

import (
	"bytes"
	"crypto/rand"
	"runtime/secret"
	"testing"

	"golang.org/x/crypto/chacha20"
	"golang.org/x/crypto/chacha20poly1305"
)

// 使用 secret.Do() 清除在 XORKeyStream() 计算过程中产生的中间缓存 make([]byte) 残留的数据.
//
// secret.Do() 会追踪执行期间使用的全部栈空间——包括发生扩容时被弃用的旧栈帧——并在退出时统一
// 擦除.
//
// 如果计算过程中某些中间缓冲因为体积较大或接口转换发生了堆逃逸 (Heap Escape), 在普通代码中
// 只能等 GC 异步回收 (期间明文一直留在堆里). secret.Do() 会在运行时标记这些在秘密上下文中
// 分配的堆内存, 在退出或 GC 回收前强制执行同步清零.
//
// secret.Do() 执行的那几微秒或几毫秒内，数据依然存在于常规物理内存中, 它只保证退出后不留痕
// 迹, 不提供运行期间的 mlock 防换页或硬件保护页隔离.
func xorInSecret(key, nonce, out, in []byte) error {
	var cipherErr error
	secret.Do(func() {
		cipher, err := chacha20.NewUnauthenticatedCipher(key, nonce)
		if err != nil {
			cipherErr = err
			return
		}
		cipher.XORKeyStream(out, in)
	})
	return cipherErr
}

func TestSecret(t *testing.T) {
	src := []byte("hello world")
	dst := make([]byte, len(src))
	r := make([]byte, len(src))

	defer func() {
		clear(src)
		clear(r)
	}()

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

	// XOR
	err := xorInSecret(key, nonce, dst, src)
	if err != nil {
		t.Error(err)
		return
	}

	// XOR
	err = xorInSecret(key, nonce, r, dst)
	if err != nil {
		t.Error(err)
		return
	}

	if !bytes.Equal(r, src) {
		t.Error("Not Equal")
	}
}
