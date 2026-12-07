// mix of Argon2id + AES-GCM + HMAC-SHA256 encryption test
// Argon2id: 派生密钥
// AES-CBC:  加密数据
// HAMC: 验证数据完成性

package crypto_test

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"testing"

	"local/src/crypto"
)

type cipher struct {
	Algorithm string `json:"algo"`
	HexStr    string `json:"hex"`
}

type record struct {
	Argon2id *crypto.Argon2Env `json:"argon2id"`
	Cipher   cipher            `json:"cipher"`
}

func (r record) String() string {
	je, err := json.Marshal(r)
	if err != nil {
		panic(err)
	}
	return string(je)
}

func Argon2SymmetricEncrypt(password, plainBytes []byte, params *crypto.Argon2Params, algo string, fmtSize int) (*record, error) {
	key, env, err := crypto.Argon2id(password, params, nil)
	if err != nil {
		return nil, err
	}

	enc, err := Encode(plainBytes, fmtSize)
	if err != nil {
		return nil, err
	}

	// AES encrypt
	var cipherBytes []byte
	switch algo {
	case "GCM":
		cipherBytes, err = crypto.AESGCMEncrypt(enc, key)
	case "CTR":
		cipherBytes, err = crypto.AESCTREncrypt(enc, key)
	case "CBC":
		cipherBytes, err = crypto.AESCBCEncrypt(enc, key)
	case "XChaCha20":
		cipherBytes, err = crypto.Xchacha20XOREncrypt(enc, key)

	default:
		return nil, fmt.Errorf("algo error: %s", algo)
	}
	if err != nil {
		return nil, err
	}

	r := record{
		Argon2id: env,
		Cipher: cipher{
			Algorithm: algo,
			HexStr:    hex.EncodeToString(cipherBytes),
		},
	}

	return &r, nil
}

func Argon2SymmetricDecrypt(password []byte, rec *record, fmtSize int) ([]byte, error) {
	salt, err := hex.DecodeString(rec.Argon2id.SaltHex)
	if err != nil {
		return nil, err
	}

	key, _, err := crypto.Argon2id(password, &rec.Argon2id.Argon2Params, salt)
	if err != nil {
		return nil, err
	}

	// 密文
	cipherBytes, err := hex.DecodeString(rec.Cipher.HexStr)
	if err != nil {
		return nil, err
	}

	var plaintext []byte
	switch rec.Cipher.Algorithm {
	case "GCM":
		plaintext, err = crypto.AESGCMDecrypt(cipherBytes, key)
	case "CTR":
		plaintext, err = crypto.AESCTRDecrypt(cipherBytes, key)
	case "CBC":
		plaintext, err = crypto.AESCBCDecrypt(cipherBytes, key)
	case "XChaCha20":
		plaintext, err = crypto.Xchacha20XORDecrypt(cipherBytes, key)

	default:
		return nil, fmt.Errorf("algo error: %s", rec.Cipher.Algorithm)
	}
	if err != nil {
		return nil, err
	}

	return Decode(plaintext, fmtSize)
}

func TestArgon2AESEncrypt(t *testing.T) {
	password := []byte("password")
	plaintext := []byte("this is a Symmetric Crypto test!!!")
	algo := "XChaCha20"
	fSize := 6

	params := &crypto.Argon2Params{
		Memory:  256 * 1024, // KB
		Time:    16,         // iterations
		Threads: 4,
		KeyLen:  32, // key 长度, 如果要配合 AES 则需要使用 16|24|32
	}

	r, err := Argon2SymmetricEncrypt(password, plaintext, params, algo, fSize)
	if err != nil {
		t.Error(err)
		return
	}

	fmt.Println(r)
}

func TestArgon2AESDecrypt(t *testing.T) {
	password := []byte("password")
	je := `{"argon2id":{"version":19,"memory":262144,"time":16,"threads":4,"key_len":32,"salt":"4caac55a386d2d11ee19cfd2d26dd6bc"},"cipher":{"algo":"XChaCha20","hex":"04370afbcb2b748b25a9b8a2856ddc208ceac8b8a1b0c7ffb35bbf677c8434f30536101935d4a6d02bfc93d3423c73e06a4706807a760844750f58c61a0d2aa68ce1a696cb3bb4edbac3a2f7e69a516b0563dcb49ad9405450703f5e2cf56e7a2fc16c12ee4c1ba27d32779e4ae4204559a640aeb3b87ebdd1b5d755edb2e5ed590bce50eed251290658c6aedb6bfef9ccb9b504ddbe8d83f0c43208036ffedd10595ad488cc6d3d33d192b4bdb3cdfd4755bdd5f0e6328bc27138f5437473a304e9e0d9843d19c367b8b8d2ee69ea44cb37433ff1094f507ba99de6d8b8bd1679091bab45"}}`
	fSize := 6

	var rec record
	err := json.Unmarshal([]byte(je), &rec)
	if err != nil {
		t.Error(err)
		return
	}

	plaintext, err := Argon2SymmetricDecrypt(password, &rec, fSize)
	if err != nil {
		t.Error(err)
		return
	}

	t.Log(string(plaintext))
}
