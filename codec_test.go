package efris

import (
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"testing"
)

func TestAESRoundTrip(t *testing.T) {
	key := []byte("0123456789abcdef")
	plain := []byte(`{"tin":"1000000001"}`)
	encoded, err := aesEncrypt(key, plain)
	if err != nil {
		t.Fatal(err)
	}
	got, err := aesDecrypt(key, encoded)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("decrypt = %s, want %s", got, plain)
	}
}

func TestSignAndVerifyContent(t *testing.T) {
	priv := testPrivateKey(t)
	content := base64.StdEncoding.EncodeToString([]byte(`{"ok":true}`))
	sig, err := signContent(priv, content)
	if err != nil {
		t.Fatal(err)
	}
	if err := verifyContent(&priv.PublicKey, content, sig); err != nil {
		t.Fatal(err)
	}
	if err := verifyContent(&priv.PublicKey, content+"x", sig); err == nil {
		t.Fatal("expected signature verification to fail")
	}
}

func TestDecodePlainAndEncryptedAndGzip(t *testing.T) {
	key := []byte("0123456789abcdef")
	plain := []byte(`{"currentTime":"30/12/2026 18:00:00"}`)

	got, err := decodeResponseContent(encodePlainContent(plain), DataDescription{
		CodeType: codeTypePlain, EncryptCode: encryptRSA, ZipCode: zipNone,
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("plain decode = %s", got)
	}

	cipherText, err := aesEncrypt(key, plain)
	if err != nil {
		t.Fatal(err)
	}
	got, err = decodeResponseContent(cipherText, DataDescription{
		CodeType: codeTypeCipher, EncryptCode: encryptAES, ZipCode: zipNone,
	}, key)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("encrypted decode = %s", got)
	}

	rawCipher, err := base64.StdEncoding.DecodeString(cipherText)
	if err != nil {
		t.Fatal(err)
	}
	zipped, err := gzipBytes(rawCipher)
	if err != nil {
		t.Fatal(err)
	}
	got, err = decodeResponseContent(base64.StdEncoding.EncodeToString(zipped), DataDescription{
		CodeType: codeTypeCipher, EncryptCode: encryptAES, ZipCode: zipGzip,
	}, key)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("gzip decode = %s", got)
	}
}

func TestUnwrapAESKey(t *testing.T) {
	priv := testPrivateKey(t)
	key := []byte("0123456789abcdef")
	wrapped, err := wrapAESKey(&priv.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	content, err := json.Marshal(map[string]string{
		"passowrdDes": wrapped,
		"sign":        "abc",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, sign, err := unwrapAESKey(priv, content)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, key) {
		t.Fatalf("unwrapped key mismatch")
	}
	if sign != "abc" {
		t.Fatalf("sign = %q", sign)
	}
}

func TestUnwrapRejectsWrongKeyLength(t *testing.T) {
	priv, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	wrapped, err := wrapAESKey(&priv.PublicKey, []byte("short"))
	if err != nil {
		t.Fatal(err)
	}
	content, _ := json.Marshal(map[string]string{"passowrdDes": wrapped})
	if _, _, err := unwrapAESKey(priv, content); err == nil {
		t.Fatal("expected length error")
	}
}

func TestParsePrivateKey(t *testing.T) {
	key, err := ParsePrivateKey([]byte(testPrivateKeyPEM))
	if err != nil {
		t.Fatal(err)
	}
	if key.N.BitLen() != 2048 {
		t.Fatalf("key bits = %d", key.N.BitLen())
	}
}
