package efris

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

func invoiceFake(t *testing.T) *fakeURA {
	t.Helper()
	fake := newFakeURA(t)
	fake.responses["T106"] = mustFixture(t, "testdata/t106_invoices.json")
	fake.responses["T108"] = mustFixture(t, "testdata/t108_details.json")
	fake.responses["T109"] = mustFixture(t, "testdata/t109_invoice.json")
	return fake
}

func strictDecode(t *testing.T, raw []byte, dest any) {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dest); err != nil {
		t.Fatal(err)
	}
}

func sampleInvoice(t *testing.T) Invoice {
	t.Helper()
	var inv Invoice
	strictDecode(t, mustFixture(t, "testdata/t109_request.json"), &inv)
	return inv
}

func sentInvoiceRequest(t *testing.T, fake *fakeURA, code string) []byte {
	t.Helper()
	env := fake.envelope(code)
	if env.Data.DataDescription.CodeType != codeTypeCipher || env.Data.DataDescription.EncryptCode != encryptAES {
		t.Fatalf("%s request description = %#v", code, env.Data.DataDescription)
	}
	plain, err := aesDecrypt(testAESKey, env.Data.Content)
	if err != nil {
		t.Fatal(err)
	}
	return plain
}

func assertSameJSON(t *testing.T, got, want []byte) {
	t.Helper()
	var g, w any
	if err := json.Unmarshal(got, &g); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(want, &w); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(g, w) {
		t.Fatalf("request = %s\nwant %s", got, want)
	}
}

func TestInvoiceFixturesHaveNoUnknownFields(t *testing.T) {
	strictDecode(t, mustFixture(t, "testdata/t106_invoices.json"), &InvoicePage{})
	strictDecode(t, mustFixture(t, "testdata/t108_details.json"), &InvoiceDetails{})
	strictDecode(t, mustFixture(t, "testdata/t109_invoice.json"), &InvoiceDetails{})
}

func TestInvoicesIssueEncryptsAndDecodesFixture(t *testing.T) {
	fake := invoiceFake(t)
	client := testClient(t, fake, nil)

	inv := sampleInvoice(t)
	inv.SellerDetails.TIN = ""
	inv.BasicInformation.DeviceNo = ""
	inv.BasicInformation.InvoiceType = ""
	inv.BasicInformation.DataSource = ""
	inv.Summary.ModeCode = ""

	got, err := client.Invoices.Issue(context.Background(), inv)
	if err != nil {
		t.Fatal(err)
	}
	assertSameJSON(t, sentInvoiceRequest(t, fake, "T109"), mustFixture(t, "testdata/t109_request.json"))
	if got.BasicInformation.InvoiceNo != "322000150744" || got.BasicInformation.AntifakeCode != "31359767222004350398" {
		t.Fatalf("basic information = %#v", got.BasicInformation)
	}
	if got.Summary.QRCode == "" || got.Summary.GrossAmount != "2360.00" {
		t.Fatalf("summary = %#v", got.Summary)
	}
	if got.GoodsDetails[0].Qty != "2.50000000" || got.GoodsDetails[1].Total != "-590.00" {
		t.Fatalf("goods = %#v", got.GoodsDetails)
	}
	if got.TaxDetails[0].TaxCategory != "A: Standard (18%)" || got.PayWay[0].PaymentAmount != "2360.00" {
		t.Fatalf("tax = %#v pay = %#v", got.TaxDetails, got.PayWay)
	}
}

func TestInvoicesIssueKeepsExactDecimals(t *testing.T) {
	fake := invoiceFake(t)
	fake.responses["T109"] = mustFixture(t, "testdata/t109_numeric.json")
	client := testClient(t, fake, nil)

	const big = "9999999999999999.9999"
	inv := sampleInvoice(t)
	inv.Summary.GrossAmount = big
	got, err := client.Invoices.Issue(context.Background(), inv)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(sentInvoiceRequest(t, fake, "T109"), []byte(`"grossAmount":"`+big+`"`)) {
		t.Fatal("request amount was altered")
	}
	item, sum := got.GoodsDetails[0], got.Summary
	if item.Qty != "1.00000001" || item.UnitPrice != "0.10" || item.Total != "123456789012.3456" || item.OrderNumber != "0" {
		t.Fatalf("item = %#v", item)
	}
	if sum.NetAmount != big || sum.GrossAmount != big || sum.TaxAmount != "0.00" || got.TaxDetails[0].NetAmount != big {
		t.Fatalf("summary = %#v tax = %#v", sum, got.TaxDetails)
	}
	if len(got.ExistInvoiceList) != 1 || got.ExistInvoiceList[0].InvoiceNo != "322000150744" {
		t.Fatalf("existing = %#v", got.ExistInvoiceList)
	}
}

func TestInvoicesIssueAcceptsReceiptAndDebitNote(t *testing.T) {
	fake := invoiceFake(t)
	client := testClient(t, fake, nil)

	receipt := sampleInvoice(t)
	receipt.BasicInformation.InvoiceKind = "2"
	receipt.TaxDetails = nil
	for i := range receipt.GoodsDetails {
		receipt.GoodsDetails[i].TaxRate, receipt.GoodsDetails[i].Tax = "", ""
	}
	if _, err := client.Invoices.Issue(context.Background(), receipt); err != nil {
		t.Fatal(err)
	}

	debit := sampleInvoice(t)
	debit.BasicInformation.InvoiceType = "4"
	debit.BasicInformation.OriInvoiceID = "159078217852531032"
	debit.Extend = &InvoiceExtend{ReasonCode: "102"}
	if _, err := client.Invoices.Issue(context.Background(), debit); err != nil {
		t.Fatal(err)
	}
	var sent Invoice
	strictDecode(t, sentInvoiceRequest(t, fake, "T109"), &sent)
	if !reflect.DeepEqual(sent, debit) {
		t.Fatalf("debit note = %#v", sent)
	}
}

func TestInvoicesIssueValidates(t *testing.T) {
	cases := map[string]func(*Invoice){
		"other tin":       func(i *Invoice) { i.SellerDetails.TIN = "1000000009" },
		"other device":    func(i *Invoice) { i.BasicInformation.DeviceNo = "DEV-2" },
		"legal name":      func(i *Invoice) { i.SellerDetails.LegalName = "" },
		"email":           func(i *Invoice) { i.SellerDetails.EmailAddress = "" },
		"reference":       func(i *Invoice) { i.SellerDetails.ReferenceNo = "" },
		"date":            func(i *Invoice) { i.BasicInformation.IssuedDate = "30/12/2026 18:00:00" },
		"operator":        func(i *Invoice) { i.BasicInformation.Operator = "" },
		"currency":        func(i *Invoice) { i.BasicInformation.Currency = "" },
		"kind":            func(i *Invoice) { i.BasicInformation.InvoiceKind = "" },
		"credit note":     func(i *Invoice) { i.BasicInformation.InvoiceType = "2" },
		"credit memo":     func(i *Invoice) { i.BasicInformation.InvoiceType = "5" },
		"stray original":  func(i *Invoice) { i.BasicInformation.OriInvoiceID = "1" },
		"debit original":  func(i *Invoice) { i.BasicInformation.InvoiceType = "4" },
		"offline":         func(i *Invoice) { i.Summary.ModeCode = "0" },
		"invoice number":  func(i *Invoice) { i.BasicInformation.InvoiceNo = "1" },
		"buyer type":      func(i *Invoice) { i.BuyerDetails.BuyerType = "" },
		"no items":        func(i *Invoice) { i.GoodsDetails = nil },
		"item total":      func(i *Invoice) { i.GoodsDetails[0].Total = "" },
		"item quantity":   func(i *Invoice) { i.GoodsDetails[0].Qty = "" },
		"tax amount":      func(i *Invoice) { i.TaxDetails[0].TaxAmount = "" },
		"summary":         func(i *Invoice) { i.Summary.GrossAmount = "" },
		"payment amount":  func(i *Invoice) { i.PayWay[0].PaymentAmount = "" },
		"discount flag":   func(i *Invoice) { i.GoodsDetails[0].DiscountFlag = "" },
		"item order":      func(i *Invoice) { i.GoodsDetails[0].OrderNumber = "" },
		"summary counter": func(i *Invoice) { i.Summary.ItemCount = "" },
	}
	fake := invoiceFake(t)
	client := testClient(t, fake, nil)
	for name, mutate := range cases {
		inv := sampleInvoice(t)
		mutate(&inv)
		if _, err := client.Invoices.Issue(context.Background(), inv); err == nil {
			t.Errorf("%s: expected validation error", name)
		}
	}
	if len(fake.calls) != 0 {
		t.Fatalf("calls = %v, want none", fake.calls)
	}
}

func TestInvoicesIssueDoesNotRetryTimeout(t *testing.T) {
	tripper := &timeoutOnce{code: "T109"}
	client := testClient(t, invoiceFake(t), func(c *Config) {
		tripper.base = c.HTTPClient.Transport
		c.HTTPClient = &http.Client{Transport: tripper}
		c.MaxRetries = 3
	})
	_, err := client.Invoices.Issue(context.Background(), sampleInvoice(t))
	var te *TransportError
	if !errors.As(err, &te) || !te.Timeout() || te.Op != "T109" {
		t.Fatalf("error = %v, want T109 timeout", err)
	}
	if tripper.seen != 1 {
		t.Fatalf("T109 attempts = %d, want 1", tripper.seen)
	}
}

func TestInvoicesIssueDoesNotRetry5xx(t *testing.T) {
	for _, status := range []int{500, 502, 503, 504} {
		fake := invoiceFake(t)
		fake.failHTTP["T109"] = []int{status}
		client := testClient(t, fake, func(c *Config) { c.MaxRetries = 3 })
		_, err := client.Invoices.Issue(context.Background(), sampleInvoice(t))
		var te *TransportError
		if !errors.As(err, &te) || te.StatusCode != status || te.Op != "T109" {
			t.Fatalf("error = %v, want HTTP %d", err, status)
		}
		if n := fake.count("T109"); n != 1 {
			t.Fatalf("HTTP %d: T109 calls = %d, want 1", status, n)
		}
	}
}

func TestInvoicesIssueRetriesAfterKeyRefresh(t *testing.T) {
	fake := invoiceFake(t)
	fake.failRet["T109"] = []string{"402"}
	client := testClient(t, fake, nil)
	if _, err := client.Invoices.Issue(context.Background(), sampleInvoice(t)); err != nil {
		t.Fatal(err)
	}
	if fake.count("T109") != 2 || fake.count("T104") != 2 {
		t.Fatalf("T109=%d T104=%d", fake.count("T109"), fake.count("T104"))
	}
}

func TestInvoicesListAndDetails(t *testing.T) {
	fake := invoiceFake(t)
	fake.failHTTP["T106"] = []int{503}
	client := testClient(t, fake, nil)
	ctx := context.Background()

	page, err := client.Invoices.List(ctx, InvoiceQuery{
		InvoiceKind: "1", PageNo: "1", PageSize: "10",
		StartDate: "2026-12-01", EndDate: "2026-12-31", ReferenceNo: "REF-0001",
	})
	if err != nil {
		t.Fatal(err)
	}
	if fake.count("T106") != 2 {
		t.Fatalf("T106 calls = %d, want 2", fake.count("T106"))
	}
	assertSameJSON(t, sentInvoiceRequest(t, fake, "T106"), []byte(`{"invoiceKind":"1","pageNo":"1","pageSize":"10","startDate":"2026-12-01","endDate":"2026-12-31","referenceNo":"REF-0001"}`))
	if page.Page.TotalSize != "1" || len(page.Records) != 1 || page.Records[0].GrossAmount != "2360.00" {
		t.Fatalf("page = %#v", page)
	}

	got, err := client.Invoices.Details(ctx, InvoiceDetailsQuery{InvoiceNo: " " + page.Records[0].InvoiceNo})
	if err != nil {
		t.Fatal(err)
	}
	assertSameJSON(t, sentInvoiceRequest(t, fake, "T108"), []byte(`{"invoiceNo":"322000150744"}`))
	if got.GoodsDetails[0].InvoiceItemID != "231242354564645210" || got.Custom == nil || got.Custom.SADNumber != "8379" {
		t.Fatalf("details = %#v", got)
	}
}

func TestInvoicesReadValidation(t *testing.T) {
	fake := invoiceFake(t)
	client := testClient(t, fake, nil)
	ctx := context.Background()
	for _, q := range []InvoiceQuery{
		{PageNo: "1", PageSize: "10"},
		{InvoiceKind: "1", PageSize: "10"},
		{InvoiceKind: "1", PageNo: "1", PageSize: "101"},
		{InvoiceKind: "1", PageNo: "1", PageSize: "10", StartDate: "01/12/2026"},
		{InvoiceKind: "1", PageNo: "1", PageSize: "10", QueryType: "0", BuyerTIN: "1000000002"},
	} {
		if _, err := client.Invoices.List(ctx, q); err == nil {
			t.Errorf("List(%#v): expected validation error", q)
		}
	}
	if _, err := client.Invoices.Details(ctx, InvoiceDetailsQuery{}); err == nil {
		t.Error("expected missing invoice number to fail")
	}
	if len(fake.calls) != 0 {
		t.Fatalf("calls = %v, want none", fake.calls)
	}
}

func TestInvoicesErrorsKeepInterfaceCode(t *testing.T) {
	ctx := context.Background()
	calls := map[string]func(*Client) error{
		"T109": func(c *Client) error { _, err := c.Invoices.Issue(ctx, sampleInvoice(t)); return err },
		"T106": func(c *Client) error {
			_, err := c.Invoices.List(ctx, InvoiceQuery{InvoiceKind: "1", PageNo: "1", PageSize: "10"})
			return err
		},
		"T108": func(c *Client) error {
			_, err := c.Invoices.Details(ctx, InvoiceDetailsQuery{InvoiceNo: "1"})
			return err
		},
	}
	for code, call := range calls {
		fake := invoiceFake(t)
		fake.failRet[code] = []string{"1600"}
		client := testClient(t, fake, nil)
		var ret *ReturnError
		if err := call(client); !errors.As(err, &ret) || ret.InterfaceCode != code || ret.Code != "1600" {
			t.Errorf("%s: error = %v, want ReturnError", code, err)
		}
		for _, body := range []string{"", `[]`} {
			fake.mu.Lock()
			fake.responses[code] = []byte(body)
			fake.mu.Unlock()
			var pe *ProtocolError
			if err := call(client); !errors.As(err, &pe) || pe.InterfaceCode != code {
				t.Errorf("%s body %q: error = %v, want ProtocolError", code, body, err)
			}
		}
	}

	client := testClient(t, newFakeURA(t), nil)
	var pe *ProtocolError
	if err := calls["T109"](client); !errors.As(err, &pe) || pe.InterfaceCode != "T109" {
		t.Errorf("missing invoice number: error = %v, want ProtocolError", err)
	}
}
