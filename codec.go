package efris

import (
	"bytes"
	"compress/gzip"
	"crypto"
	"crypto/aes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"strings"
)

// ParsePrivateKey parses a PKCS#1 or PKCS#8 RSA private key in PEM form.
func ParsePrivateKey(pemBytes []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, errors.New("efris: private key PEM is invalid")
	}
	if key, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
		return key, nil
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errors.New("efris: private key could not be parsed")
	}
	key, ok := parsed.(*rsa.PrivateKey)
	if !ok {
		return nil, errors.New("efris: private key is not RSA")
	}
	return key, nil
}

func signContent(priv *rsa.PrivateKey, content string) (string, error) {
	sum := sha1.Sum([]byte(content))
	sig, err := rsa.SignPKCS1v15(rand.Reader, priv, crypto.SHA1, sum[:])
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(sig), nil
}

func verifyContent(pub *rsa.PublicKey, content, signature string) error {
	raw, err := base64.StdEncoding.DecodeString(signature)
	if err != nil {
		return err
	}
	sum := sha1.Sum([]byte(content))
	return rsa.VerifyPKCS1v15(pub, crypto.SHA1, sum[:], raw)
}

func pkcs7Pad(src []byte, blockSize int) []byte {
	n := blockSize - (len(src) % blockSize)
	return append(src, bytes.Repeat([]byte{byte(n)}, n)...)
}

func pkcs7Unpad(src []byte, blockSize int) ([]byte, error) {
	if len(src) == 0 || len(src)%blockSize != 0 {
		return nil, errors.New("invalid PKCS#7 padding")
	}
	n := int(src[len(src)-1])
	if n == 0 || n > blockSize || n > len(src) {
		return nil, errors.New("invalid PKCS#7 padding")
	}
	for _, b := range src[len(src)-n:] {
		if int(b) != n {
			return nil, errors.New("invalid PKCS#7 padding")
		}
	}
	return src[:len(src)-n], nil
}

func aesECBCrypt(key, src []byte, encrypt bool) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	bs := block.BlockSize()
	if len(src)%bs != 0 {
		return nil, errors.New("AES input is not a multiple of the block size")
	}
	out := make([]byte, len(src))
	for i := 0; i < len(src); i += bs {
		if encrypt {
			block.Encrypt(out[i:i+bs], src[i:i+bs])
		} else {
			block.Decrypt(out[i:i+bs], src[i:i+bs])
		}
	}
	return out, nil
}

func aesEncrypt(key, plaintext []byte) (string, error) {
	if !validAESKey(key) {
		return "", errors.New("AES key length is invalid")
	}
	padded := pkcs7Pad(plaintext, aes.BlockSize)
	cipherText, err := aesECBCrypt(key, padded, true)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(cipherText), nil
}

func aesDecrypt(key []byte, content string) ([]byte, error) {
	if !validAESKey(key) {
		return nil, errors.New("AES key length is invalid")
	}
	raw, err := base64.StdEncoding.DecodeString(content)
	if err != nil {
		return nil, err
	}
	plain, err := aesECBCrypt(key, raw, false)
	if err != nil {
		return nil, err
	}
	return pkcs7Unpad(plain, aes.BlockSize)
}

func validAESKey(key []byte) bool {
	switch len(key) {
	case 16, 24, 32:
		return true
	default:
		return false
	}
}

func encodePlainContent(payload []byte) string {
	if len(payload) == 0 {
		return ""
	}
	return base64.StdEncoding.EncodeToString(payload)
}

func decodeResponseContent(content string, desc DataDescription, aesKey []byte) ([]byte, error) {
	if content == "" {
		return nil, nil
	}
	raw, err := base64.StdEncoding.DecodeString(content)
	if err != nil {
		return nil, fmt.Errorf("content is not valid base64")
	}
	if desc.ZipCode == zipGzip {
		raw, err = gunzip(raw)
		if err != nil {
			return nil, fmt.Errorf("content gzip decode failed")
		}
	}
	encrypted := desc.CodeType == codeTypeCipher && desc.EncryptCode == encryptAES
	if encrypted {
		if !validAESKey(aesKey) {
			return nil, errors.New("AES key is required to decrypt the response")
		}
		// Encrypted responses are base64(AES(payload)). After the outer
		// base64 decode, decrypt the raw ciphertext.
		if len(raw)%aes.BlockSize != 0 {
			return nil, errors.New("encrypted content length is invalid")
		}
		plain, err := aesECBCrypt(aesKey, raw, false)
		if err != nil {
			return nil, err
		}
		return pkcs7Unpad(plain, aes.BlockSize)
	}
	return raw, nil
}

func gunzip(src []byte) ([]byte, error) {
	r, err := gzip.NewReader(bytes.NewReader(src))
	if err != nil {
		return nil, err
	}
	defer r.Close()
	return io.ReadAll(r)
}

func gzipBytes(src []byte) ([]byte, error) {
	var buf bytes.Buffer
	w := gzip.NewWriter(&buf)
	if _, err := w.Write(src); err != nil {
		_ = w.Close()
		return nil, err
	}
	if err := w.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

type t104Content struct {
	PassowrdDes string `json:"passowrdDes"`
	PasswordDes string `json:"passwordDes"`
	Sign        string `json:"sign"`
}

func unwrapAESKey(priv *rsa.PrivateKey, content []byte) ([]byte, string, error) {
	var body t104Content
	if err := json.Unmarshal(content, &body); err != nil {
		return nil, "", errors.New("T104 content is not valid JSON")
	}
	wrapped := body.PassowrdDes
	if wrapped == "" {
		wrapped = body.PasswordDes
	}
	if wrapped == "" {
		return nil, "", errors.New("T104 content is missing passowrdDes")
	}
	cipherText, err := base64.StdEncoding.DecodeString(wrapped)
	if err != nil {
		return nil, "", errors.New("passowrdDes is not valid base64")
	}
	plain, err := rsa.DecryptPKCS1v15(rand.Reader, priv, cipherText)
	if err != nil {
		return nil, "", errors.New("passowrdDes RSA decrypt failed")
	}
	key, err := normalizeAESKey(plain)
	if err != nil {
		return nil, "", err
	}
	return key, body.Sign, nil
}

func normalizeAESKey(plain []byte) ([]byte, error) {
	if decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(plain))); err == nil && validAESKey(decoded) {
		return decoded, nil
	}
	if validAESKey(plain) {
		return append([]byte(nil), plain...), nil
	}
	return nil, fmt.Errorf("unwrapped AES key length %d is not 16, 24, or 32 bytes", len(plain))
}

func wrapAESKey(pub *rsa.PublicKey, key []byte) (string, error) {
	encoded := base64.StdEncoding.EncodeToString(key)
	cipherText, err := rsa.EncryptPKCS1v15(rand.Reader, pub, []byte(encoded))
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(cipherText), nil
}
