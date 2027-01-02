# efris-go-sdk

Go client for the Uganda Revenue Authority Electronic Fiscal Receipting and Invoicing Solution (EFRIS) system-to-system API.

This module implements the transport slice, setup and lookup calls, the goods catalogue, stock quantity and maintenance, and invoices: request envelope, signing, AES/RSA codec, T101 server time, T104 AES key setup and refresh, T103 login, T115 dictionary, T119 taxpayer lookup, T130 goods registration and update, T127 goods inquiry, T144 goods lookup by code, T128 stock quantity, T131 stock maintain, T109 invoice upload, T106 invoice inquiry, T108 invoice details, and a generic `Call` for other interface codes. Typed credit-note and batch upload APIs are not included yet.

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

	login, err := client.Login(ctx) // T103
	if err != nil {
		panic(err)
	}
	fmt.Println(login.Taxpayer.LegalName, login.DictionaryVersion)

	dict, err := client.Dictionary.Get(ctx) // T115
	if err != nil {
		panic(err)
	}
	fmt.Println(dict.CurrencyType)

	taxpayer, err := client.Lookups.Taxpayer(ctx, efris.TaxpayerQuery{TIN: "1000000002"}) // T119
	if err != nil {
		panic(err)
	}
	fmt.Println(taxpayer.LegalName)

	if _, err := client.Goods.Register(ctx, []efris.Goods{{
		GoodsName:           "Test Apple",
		GoodsCode:           "ITEM001",
		MeasureUnit:         "101",
		UnitPrice:           "1000.00",
		Currency:            "101",
		CommodityCategoryID: "10111301",
		HaveExciseTax:       "102",
		HavePieceUnit:       "102",
		HaveCustomsUnit:     "102",
		StockPrewarning:     "10",
	}}); err != nil { // T130
		panic(err)
	}

	page, err := client.Goods.List(ctx, efris.GoodsQuery{PageNo: "1", PageSize: "10"}) // T127
	if err != nil {
		panic(err)
	}
	fmt.Println(page.Records[0].GoodsCode, page.Records[0].MeasureUnit)

	units, err := client.Goods.ByCode(ctx, efris.GoodsByCodeQuery{GoodsCode: "ITEM001"}) // T144
	if err != nil {
		panic(err)
	}
	fmt.Println(units[0].MeasureUnit)

	if _, err := client.Stock.Increase(ctx, efris.StockHeader{
		SupplierName: "Test Supplier",
		StockInType:  "102",
		StockInDate:  "2026-12-30",
	}, []efris.StockItem{{
		GoodsCode:   "ITEM001",
		MeasureUnit: "101",
		Quantity:    "100",
		UnitPrice:   "6999",
	}}); err != nil { // T131
		panic(err)
	}

	qty, err := client.Stock.Quantity(ctx, efris.StockQuery{ID: page.Records[0].ID}) // T128
	if err != nil {
		panic(err)
	}
	fmt.Println(qty.Stock, qty.StockPrewarning)

	invoice, err := client.Invoices.Issue(ctx, efris.Invoice{ // T109
		SellerDetails: efris.InvoiceSeller{
			LegalName:          login.Taxpayer.LegalName,
			EmailAddress:       "seller@example.com",
			ReferenceNo:        "REF-0001",
			IsCheckReferenceNo: "1",
		},
		BasicInformation: efris.InvoiceInfo{
			IssuedDate:  serverTime.Format("2006-01-02 15:04:05"),
			Operator:    "cashier",
			Currency:    "UGX",
			InvoiceKind: "1",
		},
		BuyerDetails: efris.InvoiceBuyer{BuyerType: "1", BuyerLegalName: "Walk-in Customer"},
		GoodsDetails: []efris.InvoiceItem{{
			Item: "Test Apple", ItemCode: "ITEM001", Qty: "1", UnitOfMeasure: "101",
			UnitPrice: "1180.00", Total: "1180.00", TaxRate: "0.18", Tax: "180.00",
			OrderNumber: "0", DiscountFlag: "2", DeemedFlag: "2", ExciseFlag: "2",
			GoodsCategoryID: "10111301",
		}},
		TaxDetails: []efris.InvoiceTax{{
			TaxCategoryCode: "01", NetAmount: "1000.00", TaxRate: "0.18",
			TaxAmount: "180.00", GrossAmount: "1180.00",
		}},
		Summary: efris.InvoiceSummary{NetAmount: "1000.00", TaxAmount: "180.00", GrossAmount: "1180.00", ItemCount: "1"},
		PayWay:  []efris.InvoicePayment{{PaymentMode: "102", PaymentAmount: "1180.00", OrderNumber: "a"}},
	})
	if err != nil {
		panic(err)
	}
	fmt.Println(invoice.BasicInformation.InvoiceNo, invoice.Summary.QRCode)

	invoices, err := client.Invoices.List(ctx, efris.InvoiceQuery{InvoiceKind: "1", PageNo: "1", PageSize: "10"}) // T106
	if err != nil {
		panic(err)
	}
	fmt.Println(invoices.Page.TotalSize)

	details, err := client.Invoices.Details(ctx, efris.InvoiceDetailsQuery{InvoiceNo: invoice.BasicInformation.InvoiceNo}) // T108
	if err != nil {
		panic(err)
	}
	fmt.Println(details.Summary.GrossAmount)
}
```

`New` requires `Config.Endpoint` and `Config.HTTPClient`. The package exports `TestEndpoint` and `ProductionEndpoint` as URL values, but the client does not choose an environment or build an HTTP client. Pass the URL you want, and pass an `http.Client` whose timeout, transport, and TLS settings you control.

`Call` fetches and caches the T104 AES key when the interface needs it. `RefreshAESKey` forces a refresh. The AES key is treated as valid for 23 hours, matching URA's 24-hour key life with a refresh margin.

URA's direct-mode order is T101, T104, T103, then T115. `ServerTime` and `RefreshAESKey` already cover T101 and T104. `Login` is the remaining setup call: it returns the signed-in taxpayer, device limits, and dictionary versions, and later envelopes send the taxpayer id from that response. URA marks T103 as optional for later transactions. `Dictionary.Get` returns currencies, units, payment modes, and the other T115 lists. `Lookups.Taxpayer` queries a TIN or NIN/BRN. Public methods are grouped by that job; interface codes stay in these docs, logs, and errors.

`Goods.Register` and `Goods.Update` upload catalogue items through T130 (`operationType` 101 and 102). `Goods.List` reads the registered catalogue through T127 so later invoice lines can match goods code, name, unit, price, and tax flags. `Goods.ByCode` reads enabled goods units through T144.

`Stock.Increase` and `Stock.Reduce` maintain inventory through T131 (`operationType` 101 and 102) after goods are registered. Increase uses stock-in type 101 import, 102 local purchase, 103 manufacture or assembling, or 104 opening stock. Reduce uses adjust type 101 expired, 102 damaged, 103 personal use, 104 others, or 105 raw materials. `Stock.Quantity` reads the current quantity and prewarning level through T128 using the goods id from `Goods.List`. Public methods stay grouped by that job; interface codes remain in these docs, logs, and errors.

`Call` remains available for interface codes that do not yet have a typed method.

## Invoices

`Invoices.Issue` uploads one document through T109. `Invoices.List` reads a page of issued documents through T106, and `Invoices.Details` reads one document by fiscal document number through T108.

**Totals are computed by the caller.** Supply each line's total and tax, the per-category `TaxDetails`, and the `Summary` amounts and item count. The SDK sends them unchanged. It checks required fields and leaves arithmetic, rounding, and industry-specific rules to URA. Line tax and `TaxDetails` may be left empty for receipts and exempt cases where URA allows it.

Amounts, quantities, and rates are decimal strings such as `"1180.00"` and `"0.18"`, so no value passes through floating point. If a response contains a bare JSON number, its exact text is kept.

When left empty, `Issue` fills the seller TIN and device number from `Config`, invoice type `1`, data source `103` (web service API), and mode code `1` (online).

Covered scenarios:

- Online invoices (`InvoiceKind` 1) and receipts (`InvoiceKind` 2) for B2B, B2C, foreign, and B2G buyers.
- Debit notes (`InvoiceType` 4) with the original invoice id and an `Extend` reason.
- Discount lines, deemed and exempt items, excise duty, and split payments.
- Industry-specific fields for export, imported services, airline, fuel (EDC), and high sea or bond sales are carried through as given.

Out of scope:

- Credit notes (T110), credit memos (`InvoiceType` 5), and the T107 query for documents eligible for a credit note. `List` and `Details` can still read existing credit notes.
- Batch upload (T129), offline mode, and agent invoicing.
- The optional envelope `extendField` values for T109.

After a `*TransportError` or `*ProtocolError` from `Issue`, URA may have accepted the invoice. Look it up with `List` by `ReferenceNo` before issuing again. Setting `IsCheckReferenceNo` to `1` asks URA to check that reference for duplicates. If a response carries `ExistInvoiceList`, inspect those entries.

The specification's field tables spell the high sea fields `bondHighSea*`. The SDK uses `highSeaBond*`, which matches the sample payloads and return codes.

## Protocol notes

Online-mode requests follow the v24.0.1 envelope (`data`, `globalInfo`, `returnStateInfo`):

- Non-empty content is Base64 encoded. Encrypted interfaces use AES-ECB with PKCS#7 padding and the T104 session key, then Base64.
- The signature is SHA1withRSA over the Base64 `content` string, which is the algorithm named by URA's integration guidance.
- T104 returns `passowrdDes` (spec spelling). The client RSA-decrypts it and uses the resulting AES key.
- Response decoding follows `dataDescription`: Base64, optional gzip, then AES when `codeType` is ciphertext and `encryptCode` is AES.

URA return code `00` is success. Other return codes become `*ReturnError`. Dial failures, timeouts, and HTTP errors become `*TransportError`.

## Retries

The client retries timeouts and HTTP 5xx. It does not retry invoice upload (`T109`, including `Invoices.Issue`) or batch invoice upload (`T129`) after a timeout or 5xx, because the upload may already have been accepted. Return codes `401` and `402` refresh T104 and retry once, including for invoice upload, because URA rejected the request.

## Secrets

The client never logs the private key or AES key. Decrypted payloads are logged only when `Config.Debug` is true and a `Logger` is set.

## Tests

```bash
go test ./...
```

Tests use a fake HTTP transport, a fixed RSA key, and JSON fixtures under `testdata/`. They do not call the live URA endpoint.
