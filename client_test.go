package efris

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

var testAESKey = []byte("0123456789abcdef")

type fakeURA struct {
	t      *testing.T
	aesKey []byte

	mu           sync.Mutex
	calls        []string
	failHTTP     map[string][]int
	failRet      map[string][]string
	stall        map[string]time.Duration
	now          time.Time
	lastEnv      map[string]Envelope
	lastTaxpayer map[string]string
	gzipT115     bool
	// responses overrides the encrypted response for an interface code.
	responses map[string][]byte
}

func newFakeURA(t *testing.T) *fakeURA {
	t.Helper()
	return &fakeURA{
		t:            t,
		aesKey:       append([]byte(nil), testAESKey...),
		failHTTP:     map[string][]int{},
		failRet:      map[string][]string{},
		stall:        map[string]time.Duration{},
		now:          time.Date(2026, 12, 30, 18, 0, 0, 0, kampala),
		lastEnv:      map[string]Envelope{},
		lastTaxpayer: map[string]string{},
		gzipT115:     true,
		responses:    map[string][]byte{},
	}
}

func (f *fakeURA) count(code string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, c := range f.calls {
		if c == code {
			n++
		}
	}
	return n
}

func (f *fakeURA) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var env Envelope
	if err := json.Unmarshal(body, &env); err != nil {
		http.Error(w, "bad json", http.StatusBadRequest)
		return
	}
	code := env.GlobalInfo.InterfaceCode

	f.mu.Lock()
	f.calls = append(f.calls, code)
	f.lastEnv[code] = env
	f.lastTaxpayer[code] = env.GlobalInfo.TaxpayerID
	stall := f.stall[code]
	var status int
	if codes := f.failHTTP[code]; len(codes) > 0 {
		status = codes[0]
		f.failHTTP[code] = codes[1:]
	}
	var ret string
	if rets := f.failRet[code]; len(rets) > 0 {
		ret = rets[0]
		f.failRet[code] = rets[1:]
	}
	aesKey := append([]byte(nil), f.aesKey...)
	override, overridden := f.responses[code]
	now := f.now
	f.mu.Unlock()

	if stall > 0 {
		time.Sleep(stall)
	}
	if status != 0 {
		http.Error(w, http.StatusText(status), status)
		return
	}
	if ret != "" {
		writeReturn(w, code, ret, "forced "+ret)
		return
	}

	priv := testPrivateKey(f.t)
	if err := verifyContent(&priv.PublicKey, env.Data.Content, env.Data.Signature); err != nil {
		writeReturn(w, code, "38", "Signature value is invalid!")
		return
	}
	if env.GlobalInfo.AppID != "AP04" || env.GlobalInfo.TIN == "" || env.GlobalInfo.DeviceNo == "" {
		writeReturn(w, code, "05", "AppID error")
		return
	}

	if overridden {
		if env.Data.DataDescription.CodeType != codeTypeCipher {
			writeReturn(w, code, "03", "request must be encrypted")
			return
		}
		if _, err := decryptRequest(env, aesKey); err != nil {
			writeReturn(w, code, "03", "White box decryption failed")
			return
		}
		writeEncrypted(w, code, aesKey, override)
		return
	}

	switch code {
	case "T101":
		writePlain(w, code, map[string]string{"currentTime": now.Format("02/01/2006 15:04:05")})
	case "T103":
		if env.Data.DataDescription.CodeType != codeTypePlain {
			writeReturn(w, code, "03", "T103 request must be unencrypted")
			return
		}
		writeEncrypted(w, code, aesKey, json.RawMessage(mustFixture(f.t, "testdata/t103_login.json")))
	case "T104":
		wrapped, err := wrapAESKey(&priv.PublicKey, aesKey)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		writePlain(w, code, map[string]string{"passowrdDes": wrapped, "sign": "test-sign"})
	case "T119":
		plain, err := decryptRequest(env, aesKey)
		if err != nil {
			writeReturn(w, code, "03", "White box decryption failed")
			return
		}
		var req TaxpayerQuery
		_ = json.Unmarshal(plain, &req)
		if req.TIN == "" && req.NINBRN == "" {
			writeReturn(w, code, "1572", "'tin' and 'ninBrn' cannot be empty at the same time!")
			return
		}
		raw := mustFixture(f.t, "testdata/t119_taxpayer.json")
		var body map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if taxpayer, ok := body["taxpayer"].(map[string]any); ok && req.TIN != "" {
			taxpayer["tin"] = req.TIN
		}
		writeEncrypted(w, code, aesKey, body)
	case "T109":
		if _, err := decryptRequest(env, aesKey); err != nil {
			writeReturn(w, code, "03", "White box decryption failed")
			return
		}
		writeEncrypted(w, code, aesKey, map[string]string{
			"invoiceNo":    "FDN-1",
			"antifakeCode": "123",
		})
	case "T127":
		plain, err := decryptRequest(env, aesKey)
		if err != nil {
			writeReturn(w, code, "03", "White box decryption failed")
			return
		}
		var req GoodsQuery
		_ = json.Unmarshal(plain, &req)
		if req.PageNo == "" || req.PageSize == "" {
			writeReturn(w, code, "08", "Data content cannot be empty")
			return
		}
		writeEncrypted(w, code, aesKey, json.RawMessage(mustFixture(f.t, "testdata/t127_goods.json")))
	case "T130":
		plain, err := decryptRequest(env, aesKey)
		if err != nil {
			writeReturn(w, code, "03", "White box decryption failed")
			return
		}
		var req []Goods
		if err := json.Unmarshal(plain, &req); err != nil || len(req) == 0 {
			writeReturn(w, code, "08", "Data content cannot be empty")
			return
		}
		if req[0].GoodsCode == "EMPTY" {
			writeEncrypted(w, code, aesKey, json.RawMessage([]byte{}))
			return
		}
		if req[0].GoodsCode == "FAILITEM" {
			failed := json.RawMessage(`[{"operationType":"101","goodsName":"Test Apple","goodsCode":"FAILITEM","measureUnit":"101","unitPrice":"1000.00","currency":"101","commodityCategoryId":"10111301","haveExciseTax":"102","returnCode":"602","returnMessage":"goodsCode already exists"}]`)
			writeEncrypted(w, code, aesKey, failed)
			return
		}
		raw := mustFixture(f.t, "testdata/t130_upload.json")
		var body []map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if len(body) > 0 {
			body[0]["operationType"] = req[0].OperationType
			body[0]["goodsCode"] = req[0].GoodsCode
			body[0]["goodsName"] = req[0].GoodsName
		}
		writeEncrypted(w, code, aesKey, body)
	case "T144":
		plain, err := decryptRequest(env, aesKey)
		if err != nil {
			writeReturn(w, code, "03", "White box decryption failed")
			return
		}
		var req GoodsByCodeQuery
		_ = json.Unmarshal(plain, &req)
		if strings.TrimSpace(req.GoodsCode) == "" {
			writeReturn(w, code, "600", "GoodsCode cannot be empty")
			return
		}
		writeEncrypted(w, code, aesKey, json.RawMessage(mustFixture(f.t, "testdata/t144_goods_units.json")))
	case "T128":
		plain, err := decryptRequest(env, aesKey)
		if err != nil {
			writeReturn(w, code, "03", "White box decryption failed")
			return
		}
		var req StockQuery
		_ = json.Unmarshal(plain, &req)
		if strings.TrimSpace(req.ID) == "" {
			writeReturn(w, code, "2881", "id:cannot be empty!")
			return
		}
		writeEncrypted(w, code, aesKey, json.RawMessage(mustFixture(f.t, "testdata/t128_stock.json")))
	case "T131":
		plain, err := decryptRequest(env, aesKey)
		if err != nil {
			writeReturn(w, code, "03", "White box decryption failed")
			return
		}
		var req StockMaintain
		if err := json.Unmarshal(plain, &req); err != nil || len(req.GoodsStockInItem) == 0 {
			writeReturn(w, code, "08", "Data content cannot be empty")
			return
		}
		if req.GoodsStockInItem[0].GoodsCode == "EMPTY" {
			writeEncrypted(w, code, aesKey, json.RawMessage([]byte{}))
			return
		}
		if req.GoodsStockInItem[0].GoodsCode == "FAILITEM" {
			failed := json.RawMessage(`[{"commodityGoodsId":"287700992426868373","goodsCode":"FAILITEM","measureUnit":"101","quantity":"100","unitPrice":"6999","returnCode":"601","returnMessage":"MeasureUnit:Invalid field value!"}]`)
			writeEncrypted(w, code, aesKey, failed)
			return
		}
		raw := mustFixture(f.t, "testdata/t131_maintain.json")
		var body []map[string]any
		if err := json.Unmarshal(raw, &body); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if len(body) > 0 {
			body[0]["goodsCode"] = req.GoodsStockInItem[0].GoodsCode
			body[0]["commodityGoodsId"] = req.GoodsStockInItem[0].CommodityGoodsID
			body[0]["quantity"] = req.GoodsStockInItem[0].Quantity
			body[0]["unitPrice"] = req.GoodsStockInItem[0].UnitPrice
		}
		writeEncrypted(w, code, aesKey, body)
	case "T115":
		if env.Data.DataDescription.CodeType != codeTypePlain {
			writeReturn(w, code, "03", "T115 request must be unencrypted")
			return
		}
		payload := json.RawMessage(mustFixture(f.t, "testdata/t115_dictionary.json"))
		f.mu.Lock()
		gzip := f.gzipT115
		f.mu.Unlock()
		if gzip {
			writeEncryptedGzip(w, code, aesKey, payload)
			return
		}
		writeEncrypted(w, code, aesKey, payload)
	default:
		writeReturn(w, code, "01", "Interface coding error")
	}
}

func decryptRequest(env Envelope, aesKey []byte) ([]byte, error) {
	if env.Data.Content == "" {
		return nil, nil
	}
	if env.Data.DataDescription.CodeType == codeTypeCipher {
		return aesDecrypt(aesKey, env.Data.Content)
	}
	return base64.StdEncoding.DecodeString(env.Data.Content)
}

func writePlain(w http.ResponseWriter, code string, payload any) {
	raw, _ := json.Marshal(payload)
	writeEnvelope(w, Envelope{
		Data: Data{
			Content: encodePlainContent(raw),
			DataDescription: DataDescription{
				CodeType: codeTypePlain, EncryptCode: encryptRSA, ZipCode: zipNone,
			},
		},
		GlobalInfo:      GlobalInfo{InterfaceCode: code},
		ReturnStateInfo: ReturnStateInfo{ReturnCode: "00", ReturnMessage: "SUCCESS"},
	})
}

func writeEncrypted(w http.ResponseWriter, code string, aesKey []byte, payload any) {
	writeEncryptedBody(w, code, aesKey, payload, false)
}

func writeEncryptedGzip(w http.ResponseWriter, code string, aesKey []byte, payload any) {
	writeEncryptedBody(w, code, aesKey, payload, true)
}

func writeEncryptedBody(w http.ResponseWriter, code string, aesKey []byte, payload any, gzip bool) {
	raw, err := marshalFixture(payload)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	content, err := aesEncrypt(aesKey, raw)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	zipCode := zipNone
	if gzip {
		cipherBytes, err := base64.StdEncoding.DecodeString(content)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		zipped, err := gzipBytes(cipherBytes)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		content = base64.StdEncoding.EncodeToString(zipped)
		zipCode = zipGzip
	}
	writeEnvelope(w, Envelope{
		Data: Data{
			Content: content,
			DataDescription: DataDescription{
				CodeType: codeTypeCipher, EncryptCode: encryptAES, ZipCode: zipCode,
			},
		},
		GlobalInfo:      GlobalInfo{InterfaceCode: code},
		ReturnStateInfo: ReturnStateInfo{ReturnCode: "00", ReturnMessage: "SUCCESS"},
	})
}

func marshalFixture(payload any) ([]byte, error) {
	switch v := payload.(type) {
	case json.RawMessage:
		return v, nil
	case []byte:
		return v, nil
	default:
		return json.Marshal(payload)
	}
}

func mustFixture(t *testing.T, path string) []byte {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("fixture %s: %v", path, err)
	}
	return raw
}

func (f *fakeURA) envelope(code string) Envelope {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastEnv[code]
}

func (f *fakeURA) taxpayerID(code string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.lastTaxpayer[code]
}

func writeReturn(w http.ResponseWriter, code, ret, msg string) {
	writeEnvelope(w, Envelope{
		GlobalInfo:      GlobalInfo{InterfaceCode: code},
		ReturnStateInfo: ReturnStateInfo{ReturnCode: ret, ReturnMessage: msg},
	})
}

func writeEnvelope(w http.ResponseWriter, env Envelope) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(env)
}

func testClient(t *testing.T, handler http.Handler, mutate func(*Config)) *Client {
	t.Helper()
	srv := httptest.NewServer(handler)
	t.Cleanup(srv.Close)
	cfg := Config{
		Endpoint:   srv.URL,
		TIN:        "1000000001",
		DeviceNo:   "DEV-1",
		PrivateKey: testPrivateKey(t),
		HTTPClient: srv.Client(),
		Now: func() time.Time {
			return time.Date(2026, 12, 30, 18, 0, 0, 0, kampala)
		},
	}
	if mutate != nil {
		mutate(&cfg)
	}
	client, err := New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	return client
}

func TestServerTimeAndAESKey(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	got, err := client.ServerTime(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 12, 30, 18, 0, 0, 0, kampala)
	if !got.Equal(want) {
		t.Fatalf("server time = %v, want %v", got, want)
	}
	if err := client.RefreshAESKey(context.Background()); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(client.currentAESKey(), testAESKey) {
		t.Fatal("cached AES key mismatch")
	}
	if fake.count("T101") != 1 || fake.count("T104") != 1 {
		t.Fatalf("calls T101=%d T104=%d", fake.count("T101"), fake.count("T104"))
	}
}

func TestCallEncryptsAndDecodes(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	raw, err := client.Call(context.Background(), "T119", map[string]string{"tin": "1000000002"})
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		Taxpayer map[string]string `json:"taxpayer"`
	}
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	if got.Taxpayer["legalName"] != "Test Taxpayer" || got.Taxpayer["tin"] != "1000000002" {
		t.Fatalf("response = %#v", got)
	}
	if fake.count("T101") != 1 || fake.count("T104") != 1 || fake.count("T119") != 1 {
		t.Fatalf("unexpected call counts T101=%d T104=%d T119=%d", fake.count("T101"), fake.count("T104"), fake.count("T119"))
	}
}

func TestCallPlainRequestEncryptedResponse(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)
	raw, err := client.Call(context.Background(), "T115", nil)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte("UGX")) {
		t.Fatalf("T115 response = %s", raw)
	}
}

func TestReturnErrorIsSeparateFromTransport(t *testing.T) {
	fake := newFakeURA(t)
	fake.failRet["T119"] = []string{"28"}
	client := testClient(t, fake, nil)

	_, err := client.Call(context.Background(), "T119", map[string]string{"tin": "1"})
	var ret *ReturnError
	if !errors.As(err, &ret) {
		t.Fatalf("error type = %T, want ReturnError: %v", err, err)
	}
	if ret.Code != "28" {
		t.Fatalf("code = %s", ret.Code)
	}
	var te *TransportError
	if errors.As(err, &te) {
		t.Fatal("business return code was classified as transport")
	}
}

func TestHTTPErrorIsTransport(t *testing.T) {
	fake := newFakeURA(t)
	fake.failHTTP["T101"] = []int{http.StatusBadRequest}
	client := testClient(t, fake, func(cfg *Config) { cfg.MaxRetries = -1 })

	_, err := client.ServerTime(context.Background())
	var te *TransportError
	if !errors.As(err, &te) {
		t.Fatalf("error type = %T, want TransportError: %v", err, err)
	}
	if te.StatusCode != http.StatusBadRequest {
		t.Fatalf("status = %d", te.StatusCode)
	}
}

func TestRetryHTTP5xx(t *testing.T) {
	fake := newFakeURA(t)
	fake.failHTTP["T119"] = []int{http.StatusServiceUnavailable}
	client := testClient(t, fake, nil)

	raw, err := client.Call(context.Background(), "T119", map[string]string{"tin": "1000000002"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte("Test Taxpayer")) {
		t.Fatalf("response = %s", raw)
	}
	if fake.count("T119") != 2 {
		t.Fatalf("T119 calls = %d, want 2", fake.count("T119"))
	}
}

type timeoutOnce struct {
	base http.RoundTripper
	code string
	mu   sync.Mutex
	seen int
}

func (t *timeoutOnce) RoundTrip(req *http.Request) (*http.Response, error) {
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	_ = req.Body.Close()
	req.Body = io.NopCloser(bytes.NewReader(body))

	var env Envelope
	_ = json.Unmarshal(body, &env)
	if env.GlobalInfo.InterfaceCode == t.code {
		t.mu.Lock()
		t.seen++
		n := t.seen
		t.mu.Unlock()
		if n == 1 {
			return nil, timeoutError{}
		}
	}
	return t.base.RoundTrip(req)
}

type timeoutError struct{}

func (timeoutError) Error() string   { return "i/o timeout" }
func (timeoutError) Timeout() bool   { return true }
func (timeoutError) Temporary() bool { return true }

func TestRetryTimeout(t *testing.T) {
	fake := newFakeURA(t)
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)

	tripper := &timeoutOnce{base: srv.Client().Transport, code: "T119"}
	client, err := New(Config{
		Endpoint:   srv.URL,
		TIN:        "1000000001",
		DeviceNo:   "DEV-1",
		PrivateKey: testPrivateKey(t),
		HTTPClient: &http.Client{Transport: tripper},
		MaxRetries: 1,
		Now: func() time.Time {
			return time.Date(2026, 12, 30, 18, 0, 0, 0, kampala)
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	raw, err := client.Call(context.Background(), "T119", map[string]string{"tin": "1000000002"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte("Test Taxpayer")) {
		t.Fatalf("response = %s", raw)
	}
	if tripper.seen != 2 {
		t.Fatalf("T119 attempts = %d, want 2", tripper.seen)
	}
}

func TestInvoiceUploadDoesNotRetryTimeout(t *testing.T) {
	fake := newFakeURA(t)
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)

	tripper := &timeoutOnce{base: srv.Client().Transport, code: "T109"}
	client, err := New(Config{
		Endpoint:   srv.URL,
		TIN:        "1000000001",
		DeviceNo:   "DEV-1",
		PrivateKey: testPrivateKey(t),
		HTTPClient: &http.Client{Transport: tripper},
		Now: func() time.Time {
			return time.Date(2026, 12, 30, 18, 0, 0, 0, kampala)
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	_, err = client.Call(context.Background(), "T109", map[string]string{"referenceNo": "INV-1"})
	var te *TransportError
	if !errors.As(err, &te) || !te.Timeout() {
		t.Fatalf("error = %v, want timeout TransportError", err)
	}
	if tripper.seen != 1 {
		t.Fatalf("T109 attempts = %d, want 1", tripper.seen)
	}
}

func TestRefreshOnExpiredAESKey(t *testing.T) {
	for _, code := range []string{"401", "402"} {
		t.Run(code, func(t *testing.T) {
			fake := newFakeURA(t)
			fake.failRet["T119"] = []string{code}
			client := testClient(t, fake, nil)

			raw, err := client.Call(context.Background(), "T119", map[string]string{"tin": "1000000002"})
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(raw, []byte("Test Taxpayer")) {
				t.Fatalf("response = %s", raw)
			}
			if fake.count("T104") != 2 {
				t.Fatalf("T104 calls = %d, want 2", fake.count("T104"))
			}
			if fake.count("T119") != 2 {
				t.Fatalf("T119 calls = %d, want 2", fake.count("T119"))
			}
		})
	}
}

func TestInvoiceUploadRetriesAfterKeyRefresh(t *testing.T) {
	fake := newFakeURA(t)
	fake.failRet["T109"] = []string{"402"}
	client := testClient(t, fake, nil)

	raw, err := client.Call(context.Background(), "T109", map[string]string{"referenceNo": "INV-1"})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte("FDN-1")) {
		t.Fatalf("response = %s", raw)
	}
	if fake.count("T109") != 2 || fake.count("T104") != 2 {
		t.Fatalf("T109=%d T104=%d", fake.count("T109"), fake.count("T104"))
	}
}

func TestLogsRedactSecretsByDefault(t *testing.T) {
	fake := newFakeURA(t)
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	client := testClient(t, fake, func(cfg *Config) {
		cfg.Logger = logger
	})
	if _, err := client.Call(context.Background(), "T119", map[string]string{"tin": "1000000002"}); err != nil {
		t.Fatal(err)
	}
	logged := buf.String()
	if strings.Contains(logged, string(testAESKey)) {
		t.Fatal("AES key was logged")
	}
	if strings.Contains(logged, "Test Taxpayer") || strings.Contains(logged, "1000000002") {
		t.Fatal("decrypted payload was logged")
	}
	if strings.Contains(logged, "BEGIN PRIVATE KEY") {
		t.Fatal("private key was logged")
	}
}

func TestDebugLogsPayloadWhenOptedIn(t *testing.T) {
	fake := newFakeURA(t)
	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))
	client := testClient(t, fake, func(cfg *Config) {
		cfg.Logger = logger
		cfg.Debug = true
	})
	if _, err := client.Call(context.Background(), "T119", map[string]string{"tin": "1000000002"}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "Test Taxpayer") {
		t.Fatalf("debug log missing payload: %s", buf.String())
	}
	if strings.Contains(buf.String(), string(testAESKey)) {
		t.Fatal("AES key was logged even in debug mode")
	}
}

func TestContextCancel(t *testing.T) {
	fake := newFakeURA(t)
	fake.stall["T101"] = 200 * time.Millisecond
	client := testClient(t, fake, func(cfg *Config) { cfg.MaxRetries = -1 })
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := client.ServerTime(ctx)
	var te *TransportError
	if !errors.As(err, &te) {
		t.Fatalf("error = %v, want TransportError", err)
	}
}

func TestNewValidatesConfig(t *testing.T) {
	base := Config{
		Endpoint:   "https://example.test/efris",
		TIN:        "1000000001",
		DeviceNo:   "DEV-1",
		PrivateKey: testPrivateKey(t),
		HTTPClient: http.DefaultClient,
	}
	if _, err := New(base); err != nil {
		t.Fatal(err)
	}

	missingEndpoint := base
	missingEndpoint.Endpoint = ""
	if _, err := New(missingEndpoint); err == nil {
		t.Fatal("expected missing Endpoint to fail")
	}

	missingClient := base
	missingClient.HTTPClient = nil
	if _, err := New(missingClient); err == nil {
		t.Fatal("expected missing HTTPClient to fail")
	}
}

func TestNewUsesConfiguredHTTPClient(t *testing.T) {
	fake := newFakeURA(t)
	srv := httptest.NewServer(fake)
	t.Cleanup(srv.Close)

	var calls int
	client, err := New(Config{
		Endpoint:   srv.URL,
		TIN:        "1000000001",
		DeviceNo:   "DEV-1",
		PrivateKey: testPrivateKey(t),
		HTTPClient: &http.Client{Transport: roundTripFunc(func(req *http.Request) (*http.Response, error) {
			calls++
			return srv.Client().Transport.RoundTrip(req)
		})},
		Now: func() time.Time {
			return time.Date(2026, 12, 30, 18, 0, 0, 0, kampala)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := client.ServerTime(context.Background()); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("configured transport calls = %d, want 1", calls)
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}
