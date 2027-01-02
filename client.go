package efris

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	// SpecVersion is the URA API documentation version this client follows.
	SpecVersion = "24.0.1"

	// TestEndpoint is the URA EFRIS test web service.
	TestEndpoint = "https://efristest.ura.go.ug/efrisws/ws/taapp/getInformation"

	// ProductionEndpoint is the URA EFRIS production web service.
	ProductionEndpoint = "https://efrisws.ura.go.ug/ws/taapp/getInformation"

	defaultAppID     = "AP04"
	defaultVersion   = "1.1.20191201"
	defaultUserName  = "admin"
	defaultDeviceMAC = "FFFFFFFFFFFF"
	defaultTaxpayer  = "1"
	defaultLongitude = "32.582520"
	defaultLatitude  = "0.347596"
	defaultRetries   = 2
	aesKeyTTL        = 23 * time.Hour
)

var kampala = time.FixedZone("EAT", 3*60*60)

// Config constructs a Client. Endpoint, TIN, DeviceNo, PrivateKey, and
// HTTPClient are required. Endpoint is the full getInformation URL; callers
// may pass TestEndpoint or ProductionEndpoint. HTTPClient is used as given,
// so timeouts, transport, and TLS stay under the caller's control.
type Config struct {
	Endpoint   string
	TIN        string
	DeviceNo   string
	PrivateKey *rsa.PrivateKey

	BRN        string
	TaxpayerID string
	AppID      string
	UserName   string
	DeviceMAC  string
	Longitude  string
	Latitude   string

	HTTPClient *http.Client
	Logger     *slog.Logger

	// Debug logs decrypted payloads. The private key and AES key are never logged.
	Debug bool

	// MaxRetries is the number of extra attempts after the first try for
	// timeouts and HTTP 5xx. Zero uses the default of 2. A negative value
	// disables transport retries.
	MaxRetries int

	// Now overrides the clock. Tests use this; callers can leave it nil.
	Now func() time.Time
}

// Client talks to one EFRIS device registration.
type Client struct {
	cfg    Config
	http   *http.Client
	log    *slog.Logger
	now    func() time.Time
	retryN int

	// Dictionary reads URA system dictionaries. Methods reuse Call.
	Dictionary *DictionaryService
	// Lookups reads taxpayer and related registration data. Methods reuse Call.
	Lookups *LookupService
	// Goods registers, updates, and looks up catalogue items. Methods reuse Call.
	Goods *GoodsService
	// Stock reads quantities and maintains inventory after goods are registered.
	Stock *StockService
	// Invoices issues and reads invoices and receipts. Methods reuse Call.
	Invoices *InvoicesService

	mu          sync.Mutex
	aesKey      []byte
	aesFetched  time.Time
	clockOffset time.Duration
	clockSynced bool
	taxpayerID  string
}

// New validates cfg and returns a Client.
func New(cfg Config) (*Client, error) {
	if strings.TrimSpace(cfg.TIN) == "" {
		return nil, errors.New("efris: TIN is required")
	}
	if strings.TrimSpace(cfg.DeviceNo) == "" {
		return nil, errors.New("efris: DeviceNo is required")
	}
	if cfg.PrivateKey == nil {
		return nil, errors.New("efris: PrivateKey is required")
	}
	if strings.TrimSpace(cfg.Endpoint) == "" {
		return nil, errors.New("efris: Endpoint is required")
	}
	if cfg.HTTPClient == nil {
		return nil, errors.New("efris: HTTPClient is required")
	}
	if cfg.AppID == "" {
		cfg.AppID = defaultAppID
	}
	if cfg.TaxpayerID == "" {
		cfg.TaxpayerID = defaultTaxpayer
	}
	if cfg.UserName == "" {
		cfg.UserName = defaultUserName
	}
	if cfg.DeviceMAC == "" {
		cfg.DeviceMAC = defaultDeviceMAC
	}
	if cfg.Longitude == "" {
		cfg.Longitude = defaultLongitude
	}
	if cfg.Latitude == "" {
		cfg.Latitude = defaultLatitude
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	retries := defaultRetries
	if cfg.MaxRetries < 0 {
		retries = 0
	} else if cfg.MaxRetries > 0 {
		retries = cfg.MaxRetries
	}
	c := &Client{
		cfg:        cfg,
		http:       cfg.HTTPClient,
		log:        cfg.Logger,
		now:        now,
		retryN:     retries,
		taxpayerID: cfg.TaxpayerID,
	}
	c.Dictionary = &DictionaryService{client: c}
	c.Lookups = &LookupService{client: c}
	c.Goods = &GoodsService{client: c}
	c.Stock = &StockService{client: c}
	c.Invoices = &InvoicesService{client: c}
	return c, nil
}

// ServerTime calls T101 and returns the URA server time in Uganda (UTC+3).
// Later requests use the measured clock offset when building requestTime.
func (c *Client) ServerTime(ctx context.Context) (time.Time, error) {
	raw, err := c.call(ctx, "T101", nil, callOptions{skipClock: true, retryTransport: true})
	if err != nil {
		return time.Time{}, err
	}
	var body struct {
		CurrentTime string `json:"currentTime"`
	}
	if err := json.Unmarshal(raw, &body); err != nil {
		return time.Time{}, &ProtocolError{InterfaceCode: "T101", Err: errors.New("response is not valid JSON")}
	}
	serverTime, err := time.ParseInLocation("02/01/2006 15:04:05", body.CurrentTime, kampala)
	if err != nil {
		return time.Time{}, &ProtocolError{InterfaceCode: "T101", Err: errors.New("currentTime format is invalid")}
	}
	c.mu.Lock()
	c.clockOffset = serverTime.Sub(c.now())
	c.clockSynced = true
	c.mu.Unlock()
	c.debug("server time", "interface", "T101", "currentTime", body.CurrentTime)
	return serverTime, nil
}

// RefreshAESKey calls T104 and replaces the cached AES session key.
func (c *Client) RefreshAESKey(ctx context.Context) error {
	return c.refreshAESKey(ctx)
}

// Call posts interfaceCode with req as the inner JSON payload and returns the
// decoded response content. A nil req sends empty content. Known interfaces
// follow the v24.0.1 request-encryption flags; unknown codes are sent encrypted.
//
// Timeouts and HTTP 5xx are retried, except for invoice upload (T109, T129).
// Return codes 401 and 402 refresh the AES key through T104 and retry once.
func (c *Client) Call(ctx context.Context, interfaceCode string, req any) (json.RawMessage, error) {
	if strings.TrimSpace(interfaceCode) == "" {
		return nil, errors.New("efris: interface code is required")
	}
	return c.call(ctx, interfaceCode, req, callOptions{
		retryTransport: !invoiceUpload(interfaceCode),
	})
}

type callOptions struct {
	skipClock      bool
	skipKey        bool
	retryTransport bool
	keyRefreshDone bool
}

func (c *Client) call(ctx context.Context, code string, req any, opt callOptions) (json.RawMessage, error) {
	if !opt.skipClock {
		if err := c.ensureClock(ctx); err != nil {
			return nil, err
		}
	}
	if !opt.skipKey && needsAES(code) {
		if err := c.ensureAESKey(ctx); err != nil {
			return nil, err
		}
	}

	payload, err := marshalPayload(req)
	if err != nil {
		return nil, &ProtocolError{InterfaceCode: code, Err: err}
	}

	attempts := 1
	if opt.retryTransport {
		attempts += c.retryN
	}
	var lastErr error
	for attempt := 1; attempt <= attempts; attempt++ {
		raw, err := c.roundTrip(ctx, code, payload)
		if err == nil {
			return raw, nil
		}
		lastErr = err
		if keyExpiredError(err) && !opt.keyRefreshDone && code != "T104" {
			if refreshErr := c.refreshAESKey(ctx); refreshErr != nil {
				return nil, refreshErr
			}
			opt.keyRefreshDone = true
			raw, err = c.roundTrip(ctx, code, payload)
			if err == nil {
				return raw, nil
			}
			return nil, err
		}
		if !opt.retryTransport || !retryableTransport(err) || attempt == attempts {
			return nil, err
		}
		c.debug("retrying transport failure", "interface", code, "attempt", attempt, "error", err.Error())
		if err := sleep(ctx, time.Duration(attempt)*20*time.Millisecond); err != nil {
			return nil, &TransportError{Op: code, Err: err}
		}
	}
	return nil, lastErr
}

func (c *Client) roundTrip(ctx context.Context, code string, payload []byte) (json.RawMessage, error) {
	env, err := c.buildEnvelope(code, payload)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(env)
	if err != nil {
		return nil, &ProtocolError{InterfaceCode: code, Err: err}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.cfg.Endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, &TransportError{Op: code, Err: err}
	}
	req.Header.Set("Content-Type", "application/json")

	c.debug("request", "interface", code, "exchange", env.GlobalInfo.DataExchangeID)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, &TransportError{Op: code, Err: err}
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, &TransportError{Op: code, Err: err}
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return nil, &TransportError{Op: code, StatusCode: resp.StatusCode, Err: errors.New(http.StatusText(resp.StatusCode))}
	}

	var out Envelope
	if err := json.Unmarshal(respBody, &out); err != nil {
		return nil, &ProtocolError{InterfaceCode: code, Err: errors.New("response envelope is not valid JSON")}
	}
	retCode := strings.TrimSpace(out.ReturnStateInfo.ReturnCode)
	if retCode == "" {
		return nil, &ProtocolError{InterfaceCode: code, Err: errors.New("response is missing returnCode")}
	}
	if retCode != returnSuccess {
		return nil, &ReturnError{
			InterfaceCode: code,
			Code:          retCode,
			Message:       out.ReturnStateInfo.ReturnMessage,
		}
	}

	aesKey := c.currentAESKey()
	plain, err := decodeResponseContent(out.Data.Content, out.Data.DataDescription, aesKey)
	if err != nil {
		return nil, &ProtocolError{InterfaceCode: code, Err: err}
	}
	if c.cfg.Debug {
		c.debug("response payload", "interface", code, "payload", string(plain))
	}
	if len(plain) == 0 {
		return json.RawMessage(nil), nil
	}
	if !json.Valid(plain) {
		return nil, &ProtocolError{InterfaceCode: code, Err: errors.New("decoded content is not valid JSON")}
	}
	return json.RawMessage(plain), nil
}

func (c *Client) buildEnvelope(code string, payload []byte) (*Envelope, error) {
	content := ""
	desc := DataDescription{CodeType: codeTypePlain, EncryptCode: encryptRSA, ZipCode: zipNone}
	if requestEncrypted(code) {
		key := c.currentAESKey()
		if len(payload) > 0 {
			encoded, err := aesEncrypt(key, payload)
			if err != nil {
				return nil, &ProtocolError{InterfaceCode: code, Err: err}
			}
			content = encoded
		}
		desc = DataDescription{CodeType: codeTypeCipher, EncryptCode: encryptAES, ZipCode: zipNone}
	} else {
		content = encodePlainContent(payload)
	}
	sig, err := signContent(c.cfg.PrivateKey, content)
	if err != nil {
		return nil, &ProtocolError{InterfaceCode: code, Err: errors.New("request signing failed")}
	}
	exchangeID, err := newExchangeID()
	if err != nil {
		return nil, &ProtocolError{InterfaceCode: code, Err: err}
	}
	return &Envelope{
		Data: Data{
			Content:         content,
			Signature:       sig,
			DataDescription: desc,
		},
		GlobalInfo: GlobalInfo{
			AppID:          c.cfg.AppID,
			Version:        defaultVersion,
			DataExchangeID: exchangeID,
			InterfaceCode:  code,
			RequestCode:    requestCodeClient,
			RequestTime:    c.requestTime(),
			ResponseCode:   responseCodeURA,
			UserName:       c.cfg.UserName,
			DeviceMAC:      c.cfg.DeviceMAC,
			DeviceNo:       c.cfg.DeviceNo,
			TIN:            c.cfg.TIN,
			BRN:            c.cfg.BRN,
			TaxpayerID:     c.currentTaxpayerID(),
			Longitude:      c.cfg.Longitude,
			Latitude:       c.cfg.Latitude,
			AgentType:      "0",
			ExtendField: ExtendField{
				ResponseDateFormat: "dd/MM/yyyy",
				ResponseTimeFormat: "dd/MM/yyyy HH:mm:ss",
			},
		},
		ReturnStateInfo: ReturnStateInfo{},
	}, nil
}

func (c *Client) ensureClock(ctx context.Context) error {
	c.mu.Lock()
	synced := c.clockSynced
	c.mu.Unlock()
	if synced {
		return nil
	}
	_, err := c.ServerTime(ctx)
	return err
}

func (c *Client) ensureAESKey(ctx context.Context) error {
	c.mu.Lock()
	fresh := validAESKey(c.aesKey) && c.now().Sub(c.aesFetched) < aesKeyTTL
	c.mu.Unlock()
	if fresh {
		return nil
	}
	return c.refreshAESKey(ctx)
}

func (c *Client) refreshAESKey(ctx context.Context) error {
	raw, err := c.call(ctx, "T104", nil, callOptions{skipKey: true, retryTransport: true})
	if err != nil {
		return err
	}
	key, _, err := unwrapAESKey(c.cfg.PrivateKey, raw)
	if err != nil {
		return &ProtocolError{InterfaceCode: "T104", Err: err}
	}
	c.mu.Lock()
	c.aesKey = key
	c.aesFetched = c.now()
	c.mu.Unlock()
	c.debug("aes key refreshed", "interface", "T104", "keyBytes", len(key))
	return nil
}

func (c *Client) currentTaxpayerID() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.taxpayerID == "" {
		return defaultTaxpayer
	}
	return c.taxpayerID
}

func (c *Client) setTaxpayerID(id string) {
	id = strings.TrimSpace(id)
	if id == "" {
		return
	}
	c.mu.Lock()
	c.taxpayerID = id
	c.mu.Unlock()
}

func (c *Client) currentAESKey() []byte {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.aesKey) == 0 {
		return nil
	}
	out := make([]byte, len(c.aesKey))
	copy(out, c.aesKey)
	return out
}

func (c *Client) requestTime() string {
	c.mu.Lock()
	offset := c.clockOffset
	c.mu.Unlock()
	return c.now().Add(offset).In(kampala).Format("2006-01-02 15:04:05")
}

func (c *Client) debug(msg string, args ...any) {
	if c.log == nil {
		return
	}
	c.log.Info(msg, args...)
}

func marshalPayload(req any) ([]byte, error) {
	if req == nil {
		return nil, nil
	}
	switch v := req.(type) {
	case json.RawMessage:
		if len(v) == 0 {
			return nil, nil
		}
		return append([]byte(nil), v...), nil
	case []byte:
		if len(v) == 0 {
			return nil, nil
		}
		return append([]byte(nil), v...), nil
	default:
		return json.Marshal(req)
	}
}

func newExchangeID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(b[:]), nil
}

func retryableTransport(err error) bool {
	var te *TransportError
	if !errors.As(err, &te) {
		return false
	}
	if te.StatusCode >= 500 {
		return true
	}
	if te.Timeout() {
		return true
	}
	if te.Err != nil && te.StatusCode == 0 {
		// Connection failures are treated like timeouts for retry purposes,
		// except when the caller cancelled the context.
		if errors.Is(te.Err, context.Canceled) {
			return false
		}
		return true
	}
	return false
}

func keyExpiredError(err error) bool {
	var ret *ReturnError
	return errors.As(err, &ret) && keyExpired(ret.Code)
}

func sleep(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

func (c *Client) String() string {
	return fmt.Sprintf("efris.Client{tin:%s device:%s}", c.cfg.TIN, c.cfg.DeviceNo)
}
