package efris

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
)

func sampleGoods() Goods {
	return Goods{
		GoodsName:           "Test Apple",
		GoodsCode:           "ITEM001",
		MeasureUnit:         "101",
		UnitPrice:           "1000.00",
		Currency:            "101",
		CommodityCategoryID: "10111301",
		HaveExciseTax:       "102",
		Description:         "catalogue item",
		StockPrewarning:     "10",
		HavePieceUnit:       "102",
		HaveOtherUnit:       "102",
		GoodsTypeCode:       "101",
		HaveCustomsUnit:     "102",
	}
}

func TestGoodsRegisterEncryptsAndDecodesFixture(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	got, err := client.Goods.Register(context.Background(), []Goods{sampleGoods()})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].GoodsCode != "ITEM001" || !got[0].Succeeded() {
		t.Fatalf("register = %#v", got)
	}
	env := fake.envelope("T130")
	if env.Data.DataDescription.CodeType != codeTypeCipher || env.Data.DataDescription.EncryptCode != encryptAES {
		t.Fatalf("T130 request description = %#v", env.Data.DataDescription)
	}
	plain, err := aesDecrypt(testAESKey, env.Data.Content)
	if err != nil {
		t.Fatal(err)
	}
	var req []Goods
	if err := json.Unmarshal(plain, &req); err != nil {
		t.Fatal(err)
	}
	if len(req) != 1 || req[0].OperationType != "101" || req[0].GoodsCode != "ITEM001" {
		t.Fatalf("request = %#v", req)
	}
	if fake.count("T104") != 1 || fake.count("T130") != 1 {
		t.Fatalf("calls T104=%d T130=%d", fake.count("T104"), fake.count("T130"))
	}
}

func TestGoodsUpdateSetsModifyOperation(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	got, err := client.Goods.Update(context.Background(), []Goods{sampleGoods()})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].OperationType != "102" {
		t.Fatalf("update = %#v", got)
	}
	plain, err := aesDecrypt(testAESKey, fake.envelope("T130").Data.Content)
	if err != nil {
		t.Fatal(err)
	}
	var req []Goods
	if err := json.Unmarshal(plain, &req); err != nil {
		t.Fatal(err)
	}
	if req[0].OperationType != "102" {
		t.Fatalf("operationType = %s", req[0].OperationType)
	}
}

func TestGoodsRegisterAcceptsEmptySuccessPayload(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)
	item := sampleGoods()
	item.GoodsCode = "EMPTY"

	got, err := client.Goods.Register(context.Background(), []Goods{item})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("empty success payload = %#v", got)
	}
}

func TestGoodsRegisterKeepsItemReturnCode(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)
	item := sampleGoods()
	item.GoodsCode = "FAILITEM"

	got, err := client.Goods.Register(context.Background(), []Goods{item})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ReturnCode != "602" || got[0].Succeeded() {
		t.Fatalf("item result = %#v", got)
	}
}

func TestGoodsRegisterRequiresItems(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	_, err := client.Goods.Register(context.Background(), nil)
	if err == nil {
		t.Fatal("expected empty register to fail")
	}
	if fake.count("T130") != 0 {
		t.Fatalf("T130 calls = %d, want 0", fake.count("T130"))
	}
}

func TestGoodsRegisterReturnErrorKeepsInterfaceCode(t *testing.T) {
	fake := newFakeURA(t)
	fake.failRet["T130"] = []string{"45"}
	client := testClient(t, fake, nil)

	_, err := client.Goods.Register(context.Background(), []Goods{sampleGoods()})
	var ret *ReturnError
	if !errors.As(err, &ret) {
		t.Fatalf("error type = %T, want ReturnError: %v", err, err)
	}
	if ret.InterfaceCode != "T130" || ret.Code != "45" {
		t.Fatalf("return error = %#v", ret)
	}
}

func TestGoodsListDecryptsFixture(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	got, err := client.Goods.List(context.Background(), GoodsQuery{PageNo: "1", PageSize: "10", GoodsCode: "ITEM001"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Records) != 1 || got.Records[0].GoodsCode != "ITEM001" || got.Records[0].GoodsName != "Test Apple" {
		t.Fatalf("list = %#v", got)
	}
	if got.Records[0].MeasureUnit != "101" || got.Records[0].TaxRate != "0.18" {
		t.Fatalf("record = %#v", got.Records[0])
	}
	env := fake.envelope("T127")
	if env.Data.DataDescription.CodeType != codeTypeCipher || env.Data.DataDescription.EncryptCode != encryptAES {
		t.Fatalf("T127 request description = %#v", env.Data.DataDescription)
	}
	plain, err := aesDecrypt(testAESKey, env.Data.Content)
	if err != nil {
		t.Fatal(err)
	}
	var req GoodsQuery
	if err := json.Unmarshal(plain, &req); err != nil {
		t.Fatal(err)
	}
	if req.PageNo != "1" || req.PageSize != "10" || req.GoodsCode != "ITEM001" {
		t.Fatalf("request = %#v", req)
	}
}

func TestGoodsListRequiresPaging(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	_, err := client.Goods.List(context.Background(), GoodsQuery{})
	if err == nil {
		t.Fatal("expected missing paging to fail")
	}
	if fake.count("T127") != 0 {
		t.Fatalf("T127 calls = %d, want 0", fake.count("T127"))
	}
}

func TestGoodsListRejectsOversizedPage(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	_, err := client.Goods.List(context.Background(), GoodsQuery{PageNo: "1", PageSize: "101"})
	if err == nil {
		t.Fatal("expected oversized page to fail")
	}
	if fake.count("T127") != 0 {
		t.Fatalf("T127 calls = %d, want 0", fake.count("T127"))
	}
}

func TestGoodsListAgentQueryRequiresTINAndBranch(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	_, err := client.Goods.List(context.Background(), GoodsQuery{PageNo: "1", PageSize: "10", QueryType: "0"})
	if err == nil {
		t.Fatal("expected agent query without TIN and branch to fail")
	}
	if fake.count("T127") != 0 {
		t.Fatalf("T127 calls = %d, want 0", fake.count("T127"))
	}
}

func TestGoodsByCodeDecryptsFixture(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	got, err := client.Goods.ByCode(context.Background(), GoodsByCodeQuery{GoodsCode: "ITEM001, ITEM002"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].GoodsCode != "ITEM001" || got[0].MeasureUnit != "101" {
		t.Fatalf("by code = %#v", got)
	}
	if len(got[0].GoodsOtherUnits) != 1 || got[0].GoodsOtherUnits[0].OtherUnit != "AF" {
		t.Fatalf("other units = %#v", got[0].GoodsOtherUnits)
	}
	env := fake.envelope("T144")
	if env.Data.DataDescription.CodeType != codeTypeCipher {
		t.Fatalf("T144 request codeType = %s, want cipher", env.Data.DataDescription.CodeType)
	}
	plain, err := aesDecrypt(testAESKey, env.Data.Content)
	if err != nil {
		t.Fatal(err)
	}
	var req GoodsByCodeQuery
	if err := json.Unmarshal(plain, &req); err != nil {
		t.Fatal(err)
	}
	if req.GoodsCode != "ITEM001,ITEM002" {
		t.Fatalf("request = %#v", req)
	}
}

func TestGoodsByCodeRequiresGoodsCode(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	_, err := client.Goods.ByCode(context.Background(), GoodsByCodeQuery{})
	if err == nil {
		t.Fatal("expected missing goods code to fail")
	}
	if fake.count("T144") != 0 {
		t.Fatalf("T144 calls = %d, want 0", fake.count("T144"))
	}
}

func TestGoodsByCodeReturnError(t *testing.T) {
	fake := newFakeURA(t)
	fake.failRet["T144"] = []string{"41"}
	client := testClient(t, fake, nil)

	_, err := client.Goods.ByCode(context.Background(), GoodsByCodeQuery{GoodsCode: "ITEM001"})
	var ret *ReturnError
	if !errors.As(err, &ret) {
		t.Fatalf("error type = %T, want ReturnError: %v", err, err)
	}
	if ret.InterfaceCode != "T144" || ret.Code != "41" {
		t.Fatalf("return error = %#v", ret)
	}
}

func TestGoodsFixturesAreValidJSON(t *testing.T) {
	for _, path := range []string{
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
