# efris-go-sdk

Go client for the Uganda Revenue Authority Electronic Fiscal Receipting and Invoicing Solution (EFRIS) system-to-system API.

This module implements the first transport slice: request envelope, signing, AES/RSA codec, T101 server time, T104 AES key setup and refresh, and a generic `Call` for other interface codes. Typed invoice, goods, credit-note, and stock APIs are not included yet.

Compatibility is pinned to URA **API Documentation (for system to system users) version 24.0.1**.

## Install

```bash
go get github.com/Zanda256/efris-go-sdk
```

## Usage

```go
package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	efris "github.com/Zanda256/efris-go-sdk"
)

func main() {
	pem, err := os.ReadFile("device-private.pem")
	if err != nil {
		panic(err)
	}
	key, err := efris.ParsePrivateKey(pem)
	if err != nil {
		panic(err)
	}

	client, err := efris.New(efris.Config{
		Endpoint:   efris.TestEndpoint, // or efris.ProductionEndpoint
		TIN:        "1000000001",
		DeviceNo:   "TCS00000000000000000",
		PrivateKey: key,
		HTTPClient: &http.Client{Timeout: 30 * time.Second},
	})
	if err != nil {
		panic(err)
	}

	ctx := context.Background()
	serverTime, err := client.ServerTime(ctx) // T101
	if err != nil {
		panic(err)
	}
	fmt.Println(serverTime)

	raw, err := client.Call(ctx, "T119", map[string]string{"tin": "1000000002"})
	if err != nil {
		panic(err)
	}
	fmt.Println(string(raw))
}
```

`New` requires `Config.Endpoint` and `Config.HTTPClient`. The package exports `TestEndpoint` and `ProductionEndpoint` as URL values, but the client does not choose an environment or build an HTTP client. Pass the URL you want, and pass an `http.Client` whose timeout, transport, and TLS settings you control.

`Call` fetches and caches the T104 AES key when the interface needs it. `RefreshAESKey` forces a refresh. The AES key is treated as valid for 23 hours, matching URA's 24-hour key life with a refresh margin.

## Protocol notes

Online-mode requests follow the v24.0.1 envelope (`data`, `globalInfo`, `returnStateInfo`):

- Non-empty content is Base64 encoded. Encrypted interfaces use AES-ECB with PKCS#7 padding and the T104 session key, then Base64.
- The signature is SHA1withRSA over the Base64 `content` string, which is the algorithm named by URA's integration guidance.
- T104 returns `passowrdDes` (spec spelling). The client RSA-decrypts it and uses the resulting AES key.
- Response decoding follows `dataDescription`: Base64, optional gzip, then AES when `codeType` is ciphertext and `encryptCode` is AES.

URA return code `00` is success. Other return codes become `*ReturnError`. Dial failures, timeouts, and HTTP errors become `*TransportError`.

## Retries

The client retries timeouts and HTTP 5xx. It does not retry invoice upload (`T109`) or batch invoice upload (`T129`) after a timeout or 5xx, because the upload may already have been accepted. Return codes `401` and `402` refresh T104 and retry once, including for invoice upload, because URA rejected the request.

## Secrets

The client never logs the private key or AES key. Decrypted payloads are logged only when `Config.Debug` is true and a `Logger` is set.

## Tests

```bash
go test ./...
```

Tests use a fake HTTP transport and a fixed RSA key. They do not call the live URA endpoint.
