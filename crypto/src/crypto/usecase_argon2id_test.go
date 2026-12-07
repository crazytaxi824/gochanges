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

type Algorithm uint8

const (
	Unknown Algorithm = iota // 0 值留给默认零值/非法态，防止未初始化误用
	AESGCM
	AESCBC
	AESCTR    // XOR
	XChaCha20 // XOR
)

// for json Marshal
func (m Algorithm) MarshalText() ([]byte, error) {
	switch m {
	case XChaCha20:
		return []byte("XChaCha20"), nil
	case AESGCM:
		return []byte("AESGCM"), nil
	case AESCBC:
		return []byte("AESCBC"), nil
	case AESCTR:
		return []byte("AESCTR"), nil
	default:
		return nil, fmt.Errorf("unknown CipherMode: %d", m)
	}
}

func (m *Algorithm) UnmarshalText(text []byte) error {
	switch string(text) {
	case "XChaCha20":
		*m = XChaCha20
	case "AESGCM":
		*m = AESGCM
	case "AESCBC":
		*m = AESCBC
	case "AESCTR":
		*m = AESCTR
	default:
		return fmt.Errorf("invalid CipherMode: %q", text)
	}
	return nil
}

type cipher struct {
	Algorithm Algorithm `json:"algo"`
	HexStr    string    `json:"hex"`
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

func Argon2SymmetricEncrypt(password, plainBytes []byte, params *crypto.Argon2Params, algo Algorithm, fmtSize int) (*record, error) {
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
	case AESGCM:
		cipherBytes, err = crypto.AESGCMEncrypt(enc, key)
	case AESCTR:
		cipherBytes, err = crypto.AESCTREncrypt(enc, key)
	case AESCBC:
		cipherBytes, err = crypto.AESCBCEncrypt(enc, key)
	case XChaCha20:
		cipherBytes, err = crypto.Xchacha20XOREncrypt(enc, key)

	default:
		return nil, fmt.Errorf("algo error: %v", algo)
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
	case AESGCM:
		plaintext, err = crypto.AESGCMDecrypt(cipherBytes, key)
	case AESCTR:
		plaintext, err = crypto.AESCTRDecrypt(cipherBytes, key)
	case AESCBC:
		plaintext, err = crypto.AESCBCDecrypt(cipherBytes, key)
	case XChaCha20:
		plaintext, err = crypto.Xchacha20XORDecrypt(cipherBytes, key)

	default:
		return nil, fmt.Errorf("algo error: %v", rec.Cipher.Algorithm)
	}
	if err != nil {
		return nil, err
	}

	return Decode(plaintext, fmtSize)
}

func TestArgon2AESEncrypt(t *testing.T) {
	password := []byte("password")
	plaintext := []byte("this is a Symmetric Crypto test!!!")
	algo := XChaCha20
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
	je := `{"argon2id":{"version":19,"memory":262144,"time":16,"threads":4,"key_len":32,"salt":"2a97cfbd4bd579e08f529030f81e035b"},"cipher":{"algo":"XChaCha20","hex":"70e5850b9a227922c8d2980aaccb3bace338938cb5a09919eb525c1ccb6ee83932dec0db81080233427fee6006aaea3f4f16534e2e45572dcf12ba41c234fd9051ed389f199d7cf460c51cd101cd857ff15cdf46e6cd3cf1f7cc58524c221e548ee97402169d490706ed9371474f0078c4174f0202cb3d46660415c52d44b45b67e269af058e0c3ca2db3518b70faabf6007a68b14e4a4642cf3963eb27fc74e2596aa0d333e71dae3998d5fbb5bd238e3086a70ac860ec71fb421b006e44c3fac34396b40ed7aaae346494eb621d604721de6d09ea9835bb4b8b76eb5fcf876481ec2adf6"}}`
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
