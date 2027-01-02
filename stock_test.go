package efris

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"testing"
)

func sampleStockItem() StockItem {
	return StockItem{
		CommodityGoodsID: "287700992426868373",
		GoodsCode:        "ITEM001",
		MeasureUnit:      "101",
		Quantity:         "100",
		UnitPrice:        "6999",
		Remarks:          "opening stock",
	}
}

func sampleIncreaseHeader() StockHeader {
	return StockHeader{
		SupplierTIN:  "1000000002",
		SupplierName: "Test Supplier",
		Remarks:      "Increase inventory",
		StockInDate:  "2026-12-30",
		StockInType:  "102",
		BranchID:     "2020090132456",
	}
}

func TestStockQuantityDecryptsFixture(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	got, err := client.Stock.Quantity(context.Background(), StockQuery{
		ID:       "290707933831281139",
		BranchID: "298324457142214047",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Stock != "12" || got.StockPrewarning != "10" {
		t.Fatalf("quantity = %#v", got)
	}
	env := fake.envelope("T128")
	if env.Data.DataDescription.CodeType != codeTypeCipher || env.Data.DataDescription.EncryptCode != encryptAES {
		t.Fatalf("T128 request description = %#v", env.Data.DataDescription)
	}
	plain, err := aesDecrypt(testAESKey, env.Data.Content)
	if err != nil {
		t.Fatal(err)
	}
	var req StockQuery
	if err := json.Unmarshal(plain, &req); err != nil {
		t.Fatal(err)
	}
	if req.ID != "290707933831281139" || req.BranchID != "298324457142214047" {
		t.Fatalf("request = %#v", req)
	}
	if fake.count("T104") != 1 || fake.count("T128") != 1 {
		t.Fatalf("calls T104=%d T128=%d", fake.count("T104"), fake.count("T128"))
	}
}

func TestStockQuantityRequiresGoodsID(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	_, err := client.Stock.Quantity(context.Background(), StockQuery{})
	if err == nil {
		t.Fatal("expected missing goods id to fail")
	}
	if fake.count("T128") != 0 {
		t.Fatalf("T128 calls = %d, want 0", fake.count("T128"))
	}
}

func TestStockQuantityReturnErrorKeepsInterfaceCode(t *testing.T) {
	fake := newFakeURA(t)
	fake.failRet["T128"] = []string{"41"}
	client := testClient(t, fake, nil)

	_, err := client.Stock.Quantity(context.Background(), StockQuery{ID: "290707933831281139"})
	var ret *ReturnError
	if !errors.As(err, &ret) {
		t.Fatalf("error type = %T, want ReturnError: %v", err, err)
	}
	if ret.InterfaceCode != "T128" || ret.Code != "41" {
		t.Fatalf("return error = %#v", ret)
	}
}

func TestStockIncreaseEncryptsAndDecodesFixture(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	got, err := client.Stock.Increase(context.Background(), sampleIncreaseHeader(), []StockItem{sampleStockItem()})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].GoodsCode != "ITEM001" || !got[0].Succeeded() {
		t.Fatalf("increase = %#v", got)
	}
	env := fake.envelope("T131")
	if env.Data.DataDescription.CodeType != codeTypeCipher || env.Data.DataDescription.EncryptCode != encryptAES {
		t.Fatalf("T131 request description = %#v", env.Data.DataDescription)
	}
	plain, err := aesDecrypt(testAESKey, env.Data.Content)
	if err != nil {
		t.Fatal(err)
	}
	var req StockMaintain
	if err := json.Unmarshal(plain, &req); err != nil {
		t.Fatal(err)
	}
	if req.GoodsStockIn.OperationType != "101" || req.GoodsStockIn.StockInType != "102" {
		t.Fatalf("header = %#v", req.GoodsStockIn)
	}
	if req.GoodsStockIn.AdjustType != "" || len(req.GoodsStockInItem) != 1 || req.GoodsStockInItem[0].GoodsCode != "ITEM001" {
		t.Fatalf("request = %#v", req)
	}
}

func TestStockIncreaseAcceptsEmptySuccessPayload(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)
	item := sampleStockItem()
	item.GoodsCode = "EMPTY"

	got, err := client.Stock.Increase(context.Background(), sampleIncreaseHeader(), []StockItem{item})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("empty success payload = %#v", got)
	}
}

func TestStockIncreaseKeepsItemReturnCode(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)
	item := sampleStockItem()
	item.GoodsCode = "FAILITEM"

	got, err := client.Stock.Increase(context.Background(), sampleIncreaseHeader(), []StockItem{item})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ReturnCode != "601" || got[0].Succeeded() {
		t.Fatalf("item result = %#v", got)
	}
}

func TestStockIncreaseRequiresStockInTypeAndSupplier(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	header := sampleIncreaseHeader()
	header.StockInType = ""
	if _, err := client.Stock.Increase(context.Background(), header, []StockItem{sampleStockItem()}); err == nil {
		t.Fatal("expected missing stock-in type to fail")
	}

	header = sampleIncreaseHeader()
	header.SupplierName = ""
	if _, err := client.Stock.Increase(context.Background(), header, []StockItem{sampleStockItem()}); err == nil {
		t.Fatal("expected missing supplier name to fail")
	}
	if fake.count("T131") != 0 {
		t.Fatalf("T131 calls = %d, want 0", fake.count("T131"))
	}
}

func TestStockIncreaseManufactureRequiresBatch(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	header := StockHeader{
		StockInType:       "103",
		ProductionBatchNo: "1200983",
		ProductionDate:    "2026-12-30",
	}
	got, err := client.Stock.Increase(context.Background(), header, []StockItem{sampleStockItem()})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("manufacture increase = %#v", got)
	}

	header.SupplierName = "Test Supplier"
	if _, err := client.Stock.Increase(context.Background(), header, []StockItem{sampleStockItem()}); err == nil {
		t.Fatal("expected manufacture stock-in with supplier name to fail")
	}
}

func TestStockReduceSetsAdjustOperation(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	got, err := client.Stock.Reduce(context.Background(), StockHeader{
		AdjustType: "101",
		Remarks:    "expired goods",
	}, []StockItem{sampleStockItem()})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("reduce = %#v", got)
	}
	plain, err := aesDecrypt(testAESKey, fake.envelope("T131").Data.Content)
	if err != nil {
		t.Fatal(err)
	}
	var req StockMaintain
	if err := json.Unmarshal(plain, &req); err != nil {
		t.Fatal(err)
	}
	if req.GoodsStockIn.OperationType != "102" || req.GoodsStockIn.AdjustType != "101" {
		t.Fatalf("header = %#v", req.GoodsStockIn)
	}
	if req.GoodsStockIn.StockInType != "" || req.GoodsStockIn.SupplierName != "" {
		t.Fatalf("reduce header kept increase fields: %#v", req.GoodsStockIn)
	}
}

func TestStockReduceRequiresAdjustType(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	_, err := client.Stock.Reduce(context.Background(), StockHeader{}, []StockItem{sampleStockItem()})
	if err == nil {
		t.Fatal("expected missing adjust type to fail")
	}
	if fake.count("T131") != 0 {
		t.Fatalf("T131 calls = %d, want 0", fake.count("T131"))
	}
}

func TestStockReduceOthersRequiresRemarks(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	_, err := client.Stock.Reduce(context.Background(), StockHeader{AdjustType: "104"}, []StockItem{sampleStockItem()})
	if err == nil {
		t.Fatal("expected others adjust without remarks to fail")
	}
	if fake.count("T131") != 0 {
		t.Fatalf("T131 calls = %d, want 0", fake.count("T131"))
	}
}

func TestStockMaintainRequiresItemsAndIdentity(t *testing.T) {
	fake := newFakeURA(t)
	client := testClient(t, fake, nil)

	if _, err := client.Stock.Increase(context.Background(), sampleIncreaseHeader(), nil); err == nil {
		t.Fatal("expected empty items to fail")
	}
	item := sampleStockItem()
	item.CommodityGoodsID = ""
	item.GoodsCode = ""
	if _, err := client.Stock.Increase(context.Background(), sampleIncreaseHeader(), []StockItem{item}); err == nil {
		t.Fatal("expected missing goods identity to fail")
	}
	if fake.count("T131") != 0 {
		t.Fatalf("T131 calls = %d, want 0", fake.count("T131"))
	}
}

func TestStockMaintainReturnErrorKeepsInterfaceCode(t *testing.T) {
	fake := newFakeURA(t)
	fake.failRet["T131"] = []string{"45"}
	client := testClient(t, fake, nil)

	_, err := client.Stock.Increase(context.Background(), sampleIncreaseHeader(), []StockItem{sampleStockItem()})
	var ret *ReturnError
	if !errors.As(err, &ret) {
		t.Fatalf("error type = %T, want ReturnError: %v", err, err)
	}
	if ret.InterfaceCode != "T131" || ret.Code != "45" {
		t.Fatalf("return error = %#v", ret)
	}
}

func TestStockFixturesAreValidJSON(t *testing.T) {
	for _, path := range []string{
		"testdata/t128_stock.json",
		"testdata/t131_maintain.json",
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
