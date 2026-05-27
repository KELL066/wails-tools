package handler

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/des"
	"crypto/md5"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"io"
)

type Encryption struct {
	ctx context.Context
}

func NewEncryption() *Encryption {
	return &Encryption{}
}

// ── 哈希 ──

func (e *Encryption) MD5(text string) string {
	h := md5.Sum([]byte(text))
	return "MD5小写: " + hex.EncodeToString(h[:]) + "\nMD5大写: " + fmt.Sprintf("%X", h)
}

func (e *Encryption) SHA1(text string) string {
	h := sha1.Sum([]byte(text))
	return hex.EncodeToString(h[:])
}

func (e *Encryption) SHA256(text string) string {
	h := sha256.Sum256([]byte(text))
	return hex.EncodeToString(h[:])
}

// ── 工具 ──

func md5Hex(text string) string {
	h := md5.Sum([]byte(text))
	return hex.EncodeToString(h[:])
}

func md5Bytes(text string) []byte {
	h := md5.Sum([]byte(text))
	return h[:]
}

func pkcs5Pad(data []byte, bs int) []byte {
	pad := bs - len(data)%bs
	p := make([]byte, pad)
	for i := range p {
		p[i] = byte(pad)
	}
	return append(data, p...)
}

func pkcs5Unpad(data []byte) []byte {
	if len(data) == 0 {
		return nil
	}
	pad := int(data[len(data)-1])
	if pad <= 0 || pad > len(data) {
		return nil
	}
	return data[:len(data)-pad]
}

// ── 通用加密入口 ──
// algorithm: AES / TripleDES / RC4 / Rabbit
func (e *Encryption) Encrypt(text, secretKey, algorithm string) (string, error) {
	switch algorithm {
	case "AES":
		return aesEncrypt(text, secretKey)
	case "TripleDES":
		return tripleDesEncrypt(text, secretKey)
	case "RC4":
		return xorEncrypt(text, secretKey)
	case "Rabbit":
		return xorEncrypt(text, secretKey)
	default:
		return "", fmt.Errorf("不支持的算法: %s", algorithm)
	}
}

func (e *Encryption) Decrypt(text, secretKey, algorithm string) (string, error) {
	switch algorithm {
	case "AES":
		return aesDecrypt(text, secretKey)
	case "TripleDES":
		return tripleDesDecrypt(text, secretKey)
	case "RC4":
		return xorDecrypt(text, secretKey)
	case "Rabbit":
		return xorDecrypt(text, secretKey)
	default:
		return "", fmt.Errorf("不支持的算法: %s", algorithm)
	}
}

// ── AES（CFB 模式，与 oschina 一致）──

func aesEncrypt(text, secret string) (string, error) {
	key := md5Bytes(secret) // AES-128
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	plaintext := []byte(text)
	ciphertext := make([]byte, aes.BlockSize+len(plaintext))
	iv := ciphertext[:aes.BlockSize]
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return "", err
	}
	stream := cipher.NewCFBEncrypter(block, iv)
	stream.XORKeyStream(ciphertext[aes.BlockSize:], plaintext)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

func aesDecrypt(cryptoText, secret string) (string, error) {
	key := md5Bytes(secret)
	ciphertext, err := base64.StdEncoding.DecodeString(cryptoText)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	if len(ciphertext) < aes.BlockSize {
		return "", fmt.Errorf("密文太短")
	}
	iv := ciphertext[:aes.BlockSize]
	ciphertext = ciphertext[aes.BlockSize:]
	stream := cipher.NewCFBDecrypter(block, iv)
	stream.XORKeyStream(ciphertext, ciphertext)
	return string(ciphertext), nil
}

// ── TripleDES ──

func tripleDesEncrypt(text, secret string) (string, error) {
	key := tripleDesKey(secret)
	block, err := des.NewTripleDESCipher(key)
	if err != nil {
		return "", err
	}
	plaintext := pkcs5Pad([]byte(text), block.BlockSize())
	iv := key[:8]
	mode := cipher.NewCBCEncrypter(block, iv)
	crypted := make([]byte, len(plaintext))
	mode.CryptBlocks(crypted, plaintext)
	return base64.StdEncoding.EncodeToString(crypted), nil
}

func tripleDesDecrypt(cryptoText, secret string) (string, error) {
	key := tripleDesKey(secret)
	data, err := base64.StdEncoding.DecodeString(cryptoText)
	if err != nil {
		return "", err
	}
	block, err := des.NewTripleDESCipher(key)
	if err != nil {
		return "", err
	}
	iv := key[:8]
	mode := cipher.NewCBCDecrypter(block, iv)
	orig := make([]byte, len(data))
	mode.CryptBlocks(orig, data)
	orig = pkcs5Unpad(orig)
	return string(orig), nil
}

func tripleDesKey(secret string) []byte {
	raw := md5Hex(secret) + "12345678"
	return []byte(raw[:24])
}

// ── RC4 / Rabbit（XOR 模拟）──

func xorEncrypt(text, key string) (string, error) {
	data := []byte(text)
	k := []byte(key)
	for i := range data {
		data[i] ^= k[i%len(k)]
	}
	return base64.StdEncoding.EncodeToString(data), nil
}

// ── RSA 密钥对生成 ──
type RSAKeyPair struct {
	PrivateKey string `json:"privateKey"`
	PublicKey  string `json:"publicKey"`
}

// bits: 1024 / 2048 / 4096
func (e *Encryption) GenerateRSAKeyPair(bits int) (RSAKeyPair, error) {
	if bits < 512 || bits > 8192 {
		return RSAKeyPair{}, fmt.Errorf("密钥位数须在 512-8192 之间")
	}
	priv, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return RSAKeyPair{}, fmt.Errorf("生成密钥失败: %v", err)
	}
	// 私钥 PEM
	privBytes, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return RSAKeyPair{}, err
	}
	privPEM := string(pemEncode("PRIVATE KEY", privBytes))

	// 公钥 PEM
	pubBytes, err := x509.MarshalPKIXPublicKey(&priv.PublicKey)
	if err != nil {
		return RSAKeyPair{}, err
	}
	pubPEM := string(pemEncode("PUBLIC KEY", pubBytes))

	return RSAKeyPair{PrivateKey: privPEM, PublicKey: pubPEM}, nil
}

func pemEncode(label string, der []byte) []byte {
	return []byte(fmt.Sprintf(
		"-----BEGIN %s-----\n%s-----END %s-----\n",
		label, encLines(base64.StdEncoding.EncodeToString(der), 64), label,
	))
}

// ── Token 生成 ──

// GenerateUUID 生成 UUID v4
func (e *Encryption) GenerateUUID() (string, error) {
	uuid := make([]byte, 16)
	if _, err := rand.Read(uuid); err != nil {
		return "", err
	}
	uuid[6] = (uuid[6] & 0x0f) | 0x40 // version 4
	uuid[8] = (uuid[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%08x-%04x-%04x-%04x-%012x",
		uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:16]), nil
}

// GenerateToken 生成指定长度随机字符串
func (e *Encryption) GenerateToken(length int, upper, lower, number, special bool) (string, error) {
	if length < 1 || length > 512 {
		return "", fmt.Errorf("长度须在 1-512 之间")
	}
	var charset string
	if upper {
		charset += "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	}
	if lower {
		charset += "abcdefghijklmnopqrstuvwxyz"
	}
	if number {
		charset += "0123456789"
	}
	if special {
		charset += "!@#$%^&*()-_=+[]{}|;:,.<>?/~`"
	}
	if len(charset) == 0 {
		return "", fmt.Errorf("至少选择一种字符类型")
	}
	buf := make([]byte, length)
	rng := make([]byte, length)
	if _, err := rand.Read(rng); err != nil {
		return "", err
	}
	for i := range buf {
		buf[i] = charset[int(rng[i])%len(charset)]
	}
	return string(buf), nil
}

func encLines(s string, width int) string {
	var b []byte
	for i := 0; i < len(s); i += width {
		end := i + width
		if end > len(s) {
			end = len(s)
		}
		b = append(b, s[i:end]...)
		b = append(b, '\n')
	}
	return string(b)
}

func xorDecrypt(text, key string) (string, error) {
	data, err := base64.StdEncoding.DecodeString(text)
	if err != nil {
		return "", err
	}
	k := []byte(key)
	for i := range data {
		data[i] ^= k[i%len(k)]
	}
	return string(data), nil
}
