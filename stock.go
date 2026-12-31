package efris

import (
	"context"
	"errors"
	"strings"
	"time"
)

const (
	stockOpIncrease = "101"
	stockOpReduce   = "102"

	stockInImport       = "101"
	stockInLocal        = "102"
	stockInManufacture  = "103"
	stockInOpeningStock = "104"

	adjustExpired  = "101"
	adjustDamaged  = "102"
	adjustPersonal = "103"
	adjustOthers   = "104"
	adjustRaw      = "105"
)

// StockService reads stock quantities and maintains inventory after goods
// are registered. Later invoices draw from this stock.
type StockService struct {
	client *Client
}

// StockQuery identifies one registered goods id. BranchID is optional; URA
// uses the main branch when it is empty.
type StockQuery struct {
	ID       string `json:"id"`
	BranchID string `json:"branchId,omitempty"`
}

// StockQuantity is the T128 quantity and prewarning level for one goods id.
type StockQuantity struct {
	Stock           string `json:"stock"`
	StockPrewarning string `json:"stockPrewarning"`
}

// StockHeader is the T131 goodsStockIn block. Increase fills operation type
// 101; Reduce fills operation type 102.
type StockHeader struct {
	OperationType     string `json:"operationType,omitempty"`
	SupplierTIN       string `json:"supplierTin,omitempty"`
	SupplierName      string `json:"supplierName,omitempty"`
	AdjustType        string `json:"adjustType,omitempty"`
	Remarks           string `json:"remarks,omitempty"`
	StockInDate       string `json:"stockInDate,omitempty"`
	StockInType       string `json:"stockInType,omitempty"`
	ProductionBatchNo string `json:"productionBatchNo,omitempty"`
	ProductionDate    string `json:"productionDate,omitempty"`
	BranchID          string `json:"branchId,omitempty"`
	InvoiceNo         string `json:"invoiceNo,omitempty"`
	IsCheckBatchNo    string `json:"isCheckBatchNo,omitempty"`
	RollBackIfError   string `json:"rollBackIfError,omitempty"`
	GoodsTypeCode     string `json:"goodsTypeCode,omitempty"`
}

// StockItem is one T131 goodsStockInItem line. CommodityGoodsID and GoodsCode
// cannot both be empty. Quantity and UnitPrice are required.
type StockItem struct {
	CommodityGoodsID string `json:"commodityGoodsId,omitempty"`
	GoodsCode        string `json:"goodsCode,omitempty"`
	MeasureUnit      string `json:"measureUnit,omitempty"`
	Quantity         string `json:"quantity"`
	UnitPrice        string `json:"unitPrice"`
	Remarks          string `json:"remarks,omitempty"`
	FuelTankID       string `json:"fuelTankId,omitempty"`
	LossQuantity     string `json:"lossQuantity,omitempty"`
	OriginalQuantity string `json:"originalQuantity,omitempty"`
}

// StockMaintain is the T131 request: a header plus one or more item lines.
type StockMaintain struct {
	GoodsStockIn     StockHeader `json:"goodsStockIn"`
	GoodsStockInItem []StockItem `json:"goodsStockInItem"`
}

// StockMaintainResult is one T131 item result. URA leaves the outer return
// message empty when every item succeeds. A failed item carries its own
// return code and message.
type StockMaintainResult struct {
	StockItem
	ReturnCode    string `json:"returnCode,omitempty"`
	ReturnMessage string `json:"returnMessage,omitempty"`
}

// Quantity calls T128 and returns the stock quantity and prewarning level
// for one registered goods id. Request and response content are AES-encrypted.
func (s *StockService) Quantity(ctx context.Context, q StockQuery) (*StockQuantity, error) {
	q.ID = strings.TrimSpace(q.ID)
	q.BranchID = strings.TrimSpace(q.BranchID)
	if q.ID == "" {
		return nil, errors.New("efris: goods id is required")
	}
	raw, err := s.client.Call(ctx, "T128", q)
	if err != nil {
		return nil, err
	}
	var out StockQuantity
	if err := decodeJSON("T128", raw, &out); err != nil {
		return nil, err
	}
	s.client.debug("stock quantity", "interface", "T128", "id", q.ID)
	return &out, nil
}

// Increase calls T131 with operation type 101 and adds stock. StockInType
// 101 is import, 102 local purchase, 103 manufacture or assembling, and 104
// opening stock. Request and response content are AES-encrypted. An empty
// success payload is treated as success.
func (s *StockService) Increase(ctx context.Context, header StockHeader, items []StockItem) ([]StockMaintainResult, error) {
	return s.maintain(ctx, stockOpIncrease, header, items)
}

// Reduce calls T131 with operation type 102 and decreases stock. AdjustType
// 101 is expired goods, 102 damaged goods, 103 personal use, 104 others,
// and 105 raw materials. Multiple adjust types are comma-separated.
// Request and response content are AES-encrypted.
func (s *StockService) Reduce(ctx context.Context, header StockHeader, items []StockItem) ([]StockMaintainResult, error) {
	return s.maintain(ctx, stockOpReduce, header, items)
}

func (s *StockService) maintain(ctx context.Context, op string, header StockHeader, items []StockItem) ([]StockMaintainResult, error) {
	payload, err := prepareStockMaintain(op, header, items)
	if err != nil {
		return nil, err
	}
	raw, err := s.client.Call(ctx, "T131", payload)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		s.client.debug("stock maintain", "interface", "T131", "operation", op, "count", len(payload.GoodsStockInItem))
		return []StockMaintainResult{}, nil
	}
	var out []StockMaintainResult
	if err := decodeJSON("T131", raw, &out); err != nil {
		return nil, err
	}
	s.client.debug("stock maintain", "interface", "T131", "operation", op, "count", len(out))
	return out, nil
}

func prepareStockMaintain(op string, header StockHeader, items []StockItem) (StockMaintain, error) {
	header.SupplierTIN = strings.TrimSpace(header.SupplierTIN)
	header.SupplierName = strings.TrimSpace(header.SupplierName)
	header.AdjustType = strings.TrimSpace(header.AdjustType)
	header.Remarks = strings.TrimSpace(header.Remarks)
	header.StockInDate = strings.TrimSpace(header.StockInDate)
	header.StockInType = strings.TrimSpace(header.StockInType)
	header.ProductionBatchNo = strings.TrimSpace(header.ProductionBatchNo)
	header.ProductionDate = strings.TrimSpace(header.ProductionDate)
	header.BranchID = strings.TrimSpace(header.BranchID)
	header.InvoiceNo = strings.TrimSpace(header.InvoiceNo)
	header.IsCheckBatchNo = strings.TrimSpace(header.IsCheckBatchNo)
	header.RollBackIfError = strings.TrimSpace(header.RollBackIfError)
	header.GoodsTypeCode = strings.TrimSpace(header.GoodsTypeCode)
	header.OperationType = op

	if header.StockInDate != "" && !validStockDate(header.StockInDate) {
		return StockMaintain{}, errors.New("efris: stock-in date must be yyyy-MM-dd")
	}
	if header.ProductionDate != "" && !validStockDate(header.ProductionDate) {
		return StockMaintain{}, errors.New("efris: production date must be yyyy-MM-dd")
	}

	switch op {
	case stockOpIncrease:
		if err := validateStockIncrease(header); err != nil {
			return StockMaintain{}, err
		}
	case stockOpReduce:
		if err := validateStockReduce(header); err != nil {
			return StockMaintain{}, err
		}
	default:
		return StockMaintain{}, errors.New("efris: stock operation type is invalid")
	}

	if len(items) == 0 {
		return StockMaintain{}, errors.New("efris: at least one stock item is required")
	}
	payloadItems := make([]StockItem, len(items))
	for i, item := range items {
		item.CommodityGoodsID = strings.TrimSpace(item.CommodityGoodsID)
		item.GoodsCode = strings.TrimSpace(item.GoodsCode)
		item.MeasureUnit = strings.TrimSpace(item.MeasureUnit)
		item.Quantity = strings.TrimSpace(item.Quantity)
		item.UnitPrice = strings.TrimSpace(item.UnitPrice)
		item.Remarks = strings.TrimSpace(item.Remarks)
		item.FuelTankID = strings.TrimSpace(item.FuelTankID)
		item.LossQuantity = strings.TrimSpace(item.LossQuantity)
		item.OriginalQuantity = strings.TrimSpace(item.OriginalQuantity)
		if item.CommodityGoodsID == "" && item.GoodsCode == "" {
			return StockMaintain{}, errors.New("efris: commodity goods id or goods code is required")
		}
		if item.Quantity == "" || item.UnitPrice == "" {
			return StockMaintain{}, errors.New("efris: quantity and unit price are required")
		}
		payloadItems[i] = item
	}
	return StockMaintain{GoodsStockIn: header, GoodsStockInItem: payloadItems}, nil
}

func validateStockIncrease(header StockHeader) error {
	if header.StockInType == "" {
		return errors.New("efris: stock-in type is required to increase inventory")
	}
	if !validStockInType(header.StockInType) {
		return errors.New("efris: stock-in type is invalid")
	}
	if header.AdjustType != "" {
		return errors.New("efris: adjust type must be empty when increasing inventory")
	}
	if header.StockInType == stockInManufacture {
		if header.SupplierName != "" || header.SupplierTIN != "" {
			return errors.New("efris: manufacture stock-in requires empty supplier name and TIN")
		}
		if header.ProductionBatchNo == "" || header.ProductionDate == "" {
			return errors.New("efris: manufacture stock-in requires production batch number and production date")
		}
		return nil
	}
	if header.SupplierName == "" {
		return errors.New("efris: supplier name is required to increase inventory")
	}
	if header.ProductionBatchNo != "" || header.ProductionDate != "" {
		return errors.New("efris: production batch number and production date must be empty unless stock-in type is manufacture")
	}
	return nil
}

func validateStockReduce(header StockHeader) error {
	if header.AdjustType == "" {
		return errors.New("efris: adjust type is required to reduce inventory")
	}
	if !validAdjustTypes(header.AdjustType) {
		return errors.New("efris: adjust type is invalid")
	}
	if header.StockInType != "" {
		return errors.New("efris: stock-in type must be empty when reducing inventory")
	}
	if header.SupplierName != "" || header.SupplierTIN != "" {
		return errors.New("efris: supplier name and TIN must be empty when reducing inventory")
	}
	if header.ProductionBatchNo != "" || header.ProductionDate != "" {
		return errors.New("efris: production batch number and production date must be empty when reducing inventory")
	}
	if adjustTypeContains(header.AdjustType, adjustOthers) && header.Remarks == "" {
		return errors.New("efris: remarks are required when adjust type is others")
	}
	return nil
}

func validStockInType(v string) bool {
	switch v {
	case stockInImport, stockInLocal, stockInManufacture, stockInOpeningStock:
		return true
	}
	return false
}

func validAdjustTypes(v string) bool {
	parts := strings.Split(v, ",")
	if len(parts) == 0 {
		return false
	}
	for _, p := range parts {
		p = strings.TrimSpace(p)
		switch p {
		case adjustExpired, adjustDamaged, adjustPersonal, adjustOthers, adjustRaw:
		default:
			return false
		}
	}
	return true
}

func adjustTypeContains(v, want string) bool {
	for _, p := range strings.Split(v, ",") {
		if strings.TrimSpace(p) == want {
			return true
		}
	}
	return false
}

func validStockDate(v string) bool {
	_, err := time.Parse("2006-01-02", v)
	return err == nil
}

// Succeeded reports whether a T131 item result is a success. An empty
// return code is treated as success, matching URA's empty success payload.
func (r StockMaintainResult) Succeeded() bool {
	code := strings.TrimSpace(r.ReturnCode)
	return code == "" || code == returnSuccess
}
