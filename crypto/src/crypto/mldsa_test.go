// FIPS 204
// mldsa 用于取代 RSA / ECDSA / Ed25519 签名

package crypto

import (
	"crypto/mldsa"
	"slices"
	"testing"
)

func TestMldsa(t *testing.T) {
	// 选择参数集: MLDSA44() / MLDSA65() / MLDSA87()
	params := mldsa.MLDSA65()

	// 生成密钥对(底层自动使用密码学真随机源)
	secretkey, err := mldsa.GenerateKey(params)
	if err != nil {
		t.Error(err)
		return
	}

	// 生成 pubkey
	pubkey := secretkey.PublicKey()

	// 私钥可导出为紧凑的 32 字节种子（Seed）安全存储; 公钥导出为 1952 字节传输
	seedBytes := secretkey.Bytes()
	pubBytes := pubkey.Bytes()
	t.Logf("参数集: %s | 私钥种子: %d B | 公钥: %d B | 签名长度: %d B",
		params, len(seedBytes), len(pubBytes), params.SignatureSize())

	// 设置可选的 Context 上下文(最长 255 字节), 绑定签名用途防重放攻击
	opts := &mldsa.Options{Context: "file-encryption-manifest-v1"}
	message := []byte("important-encrypted-payload-header")

	// VVI: 使用私钥签名（第一个参数 io.Reader 传 nil 即可，标准库自动使用安全随机源）
	sig, err := secretkey.Sign(nil, message, opts)
	if err != nil {
		t.Errorf("签名失败: %v", err)
		return
	}

	// VVI: 模拟接收端: 从字节流重建公钥并验证签名（注意：Verify 返回 error 而非 bool）
	restoredPK, err := mldsa.NewPublicKey(params, pubBytes)
	if err != nil {
		t.Errorf("解析公钥失败: %v", err)
		return
	}

	if err := mldsa.Verify(restoredPK, message, sig, opts); err != nil {
		t.Errorf("验签失败: %v", err)
		return
	}
	t.Log("验签成功: 数据完整且来源可信")

	// --- 错误测试 ---
	// 防篡改与防跨上下文测试
	tampered := append(slices.Clone(message), 0x01)
	if err := mldsa.Verify(restoredPK, tampered, sig, opts); err != nil {
		t.Logf("篡改数据已成功拦截: %v", err)
	}

	wrongCtx := &mldsa.Options{Context: "other-purpose-v2"}
	if err := mldsa.Verify(restoredPK, message, sig, wrongCtx); err != nil {
		t.Logf("错误 Context 已成功拦截: %v", err)
	}
}
