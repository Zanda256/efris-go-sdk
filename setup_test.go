package efris

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
)

func TestLoginDecryptsFixtureAndStoresTaxpayerID(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	got, err := client.Login(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if got.Taxpayer.TIN != "1000000001" || got.Taxpayer.LegalName != "Test Seller" {
		t.Fatalf("login taxpayer = %#v", got.Taxpayer)
	}
	if got.Device.DeviceNo != "DEV-1" || got.DictionaryVersion != "3" {
		t.Fatalf("login = %#v", got)
	}
	if got.Taxpayer.ID != "112312313213213213" {
		t.Fatalf("taxpayer id = %s", got.Taxpayer.ID)
	}
	if fake.count("T101") != 1 || fake.count("T104") != 1 || fake.count("T103") != 1 {
		t.Fatalf("calls T101=%d T104=%d T103=%d", fake.count("T101"), fake.count("T104"), fake.count("T103"))
	}
	env := fake.envelope("T103")
	if env.Data.DataDescription.CodeType != codeTypePlain {
		t.Fatalf("T103 request codeType = %s, want plain", env.Data.DataDescription.CodeType)
	}
	if env.Data.Content != "" {
		t.Fatalf("T103 content = %q, want empty", env.Data.Content)
	}

	if _, err := client.Call(context.Background(), "T119", TaxpayerQuery{TIN: "1000000002"}); err != nil {
		t.Fatal(err)
	}
	if gotID := fake.taxpayerID("T119"); gotID != "112312313213213213" {
		t.Fatalf("taxpayerID after login = %s", gotID)
	}
}

func TestLoginReturnErrorKeepsInterfaceCode(t *testing.T) {
	fake := newFakeURA(t)
	fake.failRet["T103"] = []string{"400"}
	client := testClient(t, fake, nil)

	_, err := client.Login(context.Background())
	var ret *ReturnError
	if !errors.As(err, &ret) {
		t.Fatalf("error type = %T, want ReturnError: %v", err, err)
	}
	if ret.InterfaceCode != "T103" || ret.Code != "400" {
		t.Fatalf("return error = %#v", ret)
	}
}

func TestDictionaryGetDecryptsGzipFixture(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	got, err := client.Dictionary.Get(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(got.CurrencyType) == 0 || got.CurrencyType[0].Name != "UGX" {
		t.Fatalf("dictionary currencies = %#v", got.CurrencyType)
	}
	if got.Format.DateFormat != "dd/MM/yyyy" {
		t.Fatalf("date format = %s", got.Format.DateFormat)
	}
	if len(got.RateUnit) == 0 || got.PayWay[1].Name != "Cash" {
		t.Fatalf("dictionary = %#v", got)
	}
	env := fake.envelope("T115")
	if env.Data.DataDescription.CodeType != codeTypePlain {
		t.Fatalf("T115 request codeType = %s, want plain", env.Data.DataDescription.CodeType)
	}
	if fake.count("T104") != 1 || fake.count("T115") != 1 {
		t.Fatalf("calls T104=%d T115=%d", fake.count("T104"), fake.count("T115"))
	}
}

func TestLookupsTaxpayerEncryptsAndDecodesFixture(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	got, err := client.Lookups.Taxpayer(context.Background(), TaxpayerQuery{TIN: "1000000002"})
	if err != nil {
		t.Fatal(err)
	}
	if got.TIN != "1000000002" || got.LegalName != "Test Taxpayer" || got.GovernmentTIN != "0" {
		t.Fatalf("taxpayer = %#v", got)
	}
	env := fake.envelope("T119")
	if env.Data.DataDescription.CodeType != codeTypeCipher || env.Data.DataDescription.EncryptCode != encryptAES {
		t.Fatalf("T119 request description = %#v", env.Data.DataDescription)
	}
	plain, err := aesDecrypt(testAESKey, env.Data.Content)
	if err != nil {
		t.Fatal(err)
	}
	var req TaxpayerQuery
	if err := json.Unmarshal(plain, &req); err != nil {
		t.Fatal(err)
	}
	if req.TIN != "1000000002" {
		t.Fatalf("request = %#v", req)
	}
}

func TestLookupsTaxpayerRequiresIdentifier(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	_, err := client.Lookups.Taxpayer(context.Background(), TaxpayerQuery{})
	if err == nil {
		t.Fatal("expected missing identifier to fail")
	}
	if fake.count("T119") != 0 {
		t.Fatalf("T119 calls = %d, want 0", fake.count("T119"))
	}
}

func TestLookupsTaxpayerReturnError(t *testing.T) {
	fake := newFakeURA(t)
	fake.failRet["T119"] = []string{"2261"}
	client := testClient(t, fake, nil)

	_, err := client.Lookups.Taxpayer(context.Background(), TaxpayerQuery{TIN: "1000000002"})
	var ret *ReturnError
	if !errors.As(err, &ret) {
		t.Fatalf("error type = %T, want ReturnError: %v", err, err)
	}
	if ret.InterfaceCode != "T119" || ret.Code != "2261" {
		t.Fatalf("return error = %#v", ret)
	}
}

func TestLookupsTaxpayerByNINBRN(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	got, err := client.Lookups.Taxpayer(context.Background(), TaxpayerQuery{NINBRN: "8000000001"})
	if err != nil {
		t.Fatal(err)
	}
	if got.LegalName != "Test Taxpayer" {
		t.Fatalf("taxpayer = %#v", got)
	}
}

func TestFixturesAreValidJSON(t *testing.T) {
	for _, path := range []string{
		"testdata/t103_login.json",
		"testdata/t115_dictionary.json",
		"testdata/t119_taxpayer.json",
		"testdata/t127_goods.json",
		"testdata/t130_upload.json",
		"testdata/t144_goods_units.json",
	} {
		raw, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !json.Valid(raw) {
			t.Fatalf("%s is not valid JSON", path)
		}
	}
}
