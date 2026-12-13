// VVI: ulimit -l 需要设置为 unlimited
//
// mmap 申请内存: 避免使用 make([]byte, x) 申请内存, 绕过 GC 机制.
// mlock/munlock: 阻止物理内存被交换到硬盘 Swap 分区上.
//
// mprotect:
//    PROT_NONE:  禁止访问
//    PROT_READ:  只读
//    PROT_WRITE: 可写
//    PROT_EXEC:  可执行
// 向 PROT_READ 中写入, 或者读写 PROT_NONE 会立即报错, 并触发 SIGSEGV/SIGBUS 信号.
//
// mprotect + canary 金丝雀: 在实际缓冲区 (buffer) 前后加入不可访问的保护页(guard pages), 并填充随机金丝雀值. 一旦buffer
//     溢出(向前/向后) 会立即触发错误和金丝雀校验失败.
//
// memset(0): 安全擦除 (Secure Zeroing)

package security

import (
	"testing"

	"github.com/awnumar/memguard"
)

// VVI: ulimit -l 需要设置为 unlimited
func TestAllocateSecureMem(t *testing.T) {
	// 1. 捕获系统中断信号 (SIGINT/SIGTERM), 确保异常退出时自动清理所有安全内存
	memguard.CatchInterrupt()
	// 程序正常结束时销毁所有未释放的 LockedBuffer
	defer memguard.Purge()

	// 2. 直接在安全内存中生成 32 字节密码学安全随机密钥 (不经过普通 Go 堆, 避免 GC)
	keyBuf := memguard.NewBufferRandom(32)

	// 3. 密封进 Enclave (内部用 XSalsa20Poly1305 加密存储, 并自动销毁原 keyBuf)
	keyEnclave := keyBuf.Seal()

	// --- 平时密钥以加密形态安全驻留在 keyEnclave 中 ---

	// 4. 需要使用密钥的瞬间, 解密出受 mlock 和 Guard Pages 保护的 LockedBuffer
	unlockedKey, err := keyEnclave.Open()
	if err != nil {
		t.Errorf("failed to open enclave: %v", err)
		return
	}
	// 确保用完立刻擦除并归还内存页
	defer unlockedKey.Destroy()

	t.Logf("Key length: %d bytes, first 4 bytes: %x\n", unlockedKey.Size(), unlockedKey.Bytes()[:4])

	// 5. 若后续只需读取、防止代码意外修改明文, 可将其设为只读 (mprotect PROT_READ)
	unlockedKey.Freeze()
}

// VVI: ulimit -l 需要设置为 unlimited
func TestAllocateSecureMemChunk(t *testing.T) {
	// 捕获中断信号，确保 Ctrl+C 或终止时清理所有安全内存
	memguard.CatchInterrupt()
	// 程序正常结束时销毁所有未释放的 LockedBuffer
	defer memguard.Purge()

	// 分配 32MB 安全内存 (32 * 1024 * 1024 字节，已清零初始化并锁定物理内存页)
	const size = 32 * 1024 * 1024
	buf := memguard.NewBuffer(size)

	// 使用 buf.Bytes() 读写安全内存...
	data := buf.Bytes() // 获取安全内存 bytes
	data[0] = 0x42      // 写入数据
	t.Logf("Allocated %d bytes of locked memory, first byte: 0x%x, other bytes: 0x%x\n", buf.Size(), data[0], data[size-1])

	// 显式覆写清零并释放内存页 (销毁后不可再访问 buf，否则会触发 panic)
	buf.Destroy()
	t.Log("Secure memory destroyed.")
}
