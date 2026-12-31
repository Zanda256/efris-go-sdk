package efris

import (
	"context"
	"errors"
	"strconv"
	"strings"
)

const (
	goodsOpAdd    = "101"
	goodsOpModify = "102"
	goodsQueryMax = 100
)

// GoodsService registers, updates, and looks up the taxpayer catalogue.
// Later invoice lines match these goods by code, name, and unit.
type GoodsService struct {
	client *Client
}

// Goods is one catalogue item for registration or update.
// MeasureUnit and currency come from Dictionary.Get. CommodityCategoryID
// must be a leaf commodity category.
type Goods struct {
	OperationType              string             `json:"operationType,omitempty"`
	GoodsName                  string             `json:"goodsName"`
	GoodsCode                  string             `json:"goodsCode"`
	MeasureUnit                string             `json:"measureUnit"`
	UnitPrice                  string             `json:"unitPrice,omitempty"`
	Currency                   string             `json:"currency"`
	CommodityCategoryID        string             `json:"commodityCategoryId"`
	HaveExciseTax              string             `json:"haveExciseTax"`
	Description                string             `json:"description,omitempty"`
	StockPrewarning            string             `json:"stockPrewarning,omitempty"`
	PieceMeasureUnit           string             `json:"pieceMeasureUnit,omitempty"`
	HavePieceUnit              string             `json:"havePieceUnit,omitempty"`
	PieceUnitPrice             string             `json:"pieceUnitPrice,omitempty"`
	PackageScaledValue         string             `json:"packageScaledValue,omitempty"`
	PieceScaledValue           string             `json:"pieceScaledValue,omitempty"`
	ExciseDutyCode             string             `json:"exciseDutyCode,omitempty"`
	HaveOtherUnit              string             `json:"haveOtherUnit,omitempty"`
	GoodsTypeCode              string             `json:"goodsTypeCode,omitempty"`
	HaveCustomsUnit            string             `json:"haveCustomsUnit,omitempty"`
	CommodityGoodsExtendEntity *GoodsCustomsUnit  `json:"commodityGoodsExtendEntity,omitempty"`
	CustomsUnitList            []GoodsCustomsUnit `json:"customsUnitList,omitempty"`
	GoodsOtherUnits            []GoodsOtherUnit   `json:"goodsOtherUnits,omitempty"`
}

// GoodsCustomsUnit is one customs unit of measure on a catalogue item.
// The extend entity and customs unit list are mutually exclusive when a
// product has more than one customs unit.
type GoodsCustomsUnit struct {
	ID                        string `json:"id,omitempty"`
	CommodityGoodsID          string `json:"commodityGoodsId,omitempty"`
	CustomsMeasureUnit        string `json:"customsMeasureUnit"`
	CustomsUnitPrice          string `json:"customsUnitPrice"`
	PackageScaledValueCustoms string `json:"packageScaledValueCustoms"`
	CustomsScaledValue        string `json:"customsScaledValue"`
}

// GoodsOtherUnit is an extra unit of measure on a catalogue item.
type GoodsOtherUnit struct {
	ID               string `json:"id,omitempty"`
	CommodityGoodsID string `json:"commodityGoodsId,omitempty"`
	OtherUnit        string `json:"otherUnit"`
	OtherPrice       string `json:"otherPrice,omitempty"`
	OtherScaled      string `json:"otherScaled"`
	PackageScaled    string `json:"packageScaled"`
}

// GoodsUploadResult is one T130 item result. URA leaves the outer return
// message empty when every item succeeds. A failed item carries its own
// return code and message. Return code 45 is a partial batch failure.
type GoodsUploadResult struct {
	Goods
	ReturnCode    string `json:"returnCode,omitempty"`
	ReturnMessage string `json:"returnMessage,omitempty"`
}

// GoodsQuery filters a catalogue inquiry. PageNo and PageSize are required.
// PageSize cannot exceed 100. QueryType 0 is an agent goods query and
// requires TIN and BranchID.
type GoodsQuery struct {
	GoodsCode             string `json:"goodsCode,omitempty"`
	GoodsName             string `json:"goodsName,omitempty"`
	CommodityCategoryName string `json:"commodityCategoryName,omitempty"`
	PageNo                string `json:"pageNo"`
	PageSize              string `json:"pageSize"`
	BranchID              string `json:"branchId,omitempty"`
	ServiceMark           string `json:"serviceMark,omitempty"`
	HaveExciseTax         string `json:"haveExciseTax,omitempty"`
	StartDate             string `json:"startDate,omitempty"`
	EndDate               string `json:"endDate,omitempty"`
	CombineKeywords       string `json:"combineKeywords,omitempty"`
	GoodsTypeCode         string `json:"goodsTypeCode,omitempty"`
	TIN                   string `json:"tin,omitempty"`
	QueryType             string `json:"queryType,omitempty"`
}

// GoodsPage is one page of registered goods and services.
type GoodsPage struct {
	Page    GoodsPageInfo `json:"page"`
	Records []GoodsRecord `json:"records"`
}

// GoodsPageInfo is the T127 paging block.
type GoodsPageInfo struct {
	PageNo    string `json:"pageNo"`
	PageSize  string `json:"pageSize"`
	TotalSize string `json:"totalSize"`
	PageCount string `json:"pageCount"`
}

// GoodsRecord is one registered catalogue item. Invoice lines match
// GoodsCode, GoodsName, MeasureUnit, UnitPrice, Currency, and tax flags.
type GoodsRecord struct {
	ID                         string             `json:"id"`
	GoodsName                  string             `json:"goodsName"`
	GoodsCode                  string             `json:"goodsCode"`
	MeasureUnit                string             `json:"measureUnit"`
	UnitPrice                  string             `json:"unitPrice"`
	Currency                   string             `json:"currency"`
	Stock                      string             `json:"stock"`
	StockPrewarning            string             `json:"stockPrewarning"`
	Source                     string             `json:"source"`
	StatusCode                 string             `json:"statusCode"`
	Status                     string             `json:"status,omitempty"`
	CommodityCategoryCode      string             `json:"commodityCategoryCode"`
	CommodityCategoryName      string             `json:"commodityCategoryName"`
	TaxRate                    string             `json:"taxRate"`
	IsZeroRate                 string             `json:"isZeroRate"`
	IsExempt                   string             `json:"isExempt"`
	HaveExciseTax              string             `json:"haveExciseTax"`
	ExciseDutyCode             string             `json:"exciseDutyCode"`
	ExciseDutyName             string             `json:"exciseDutyName"`
	ExciseRate                 string             `json:"exciseRate"`
	Pack                       string             `json:"pack"`
	Stick                      string             `json:"stick"`
	Remarks                    string             `json:"remarks"`
	PackageScaledValue         string             `json:"packageScaledValue"`
	PieceScaledValue           string             `json:"pieceScaledValue"`
	PieceMeasureUnit           string             `json:"pieceMeasureUnit"`
	HavePieceUnit              string             `json:"havePieceUnit"`
	PieceUnitPrice             string             `json:"pieceUnitPrice"`
	Exclusion                  string             `json:"exclusion"`
	HaveOtherUnit              string             `json:"haveOtherUnit"`
	ServiceMark                string             `json:"serviceMark"`
	GoodsTypeCode              string             `json:"goodsTypeCode"`
	UpdateDateStr              string             `json:"updateDateStr"`
	TankNo                     string             `json:"tankNo"`
	HaveCustomsUnit            string             `json:"haveCustomsUnit"`
	CommodityGoodsExtendEntity *GoodsCustomsUnit  `json:"commodityGoodsExtendEntity,omitempty"`
	CustomsUnitList            []GoodsCustomsUnit `json:"customsUnitList,omitempty"`
	GoodsOtherUnits            []GoodsOtherUnit   `json:"goodsOtherUnits,omitempty"`
}

// GoodsByCodeQuery looks up enabled goods by one or more goods codes.
// TIN is the principal taxpayer TIN for an agent query.
type GoodsByCodeQuery struct {
	GoodsCode string `json:"goodsCode"`
	TIN       string `json:"tin,omitempty"`
}

// GoodsUnits is the T144 unit map for one enabled goods code. Invoice lines
// use it to match the registered measure unit, piece unit, and other units.
type GoodsUnits struct {
	GoodsCode          string           `json:"goodsCode"`
	MeasureUnit        string           `json:"measureUnit"`
	HavePieceUnit      string           `json:"havePieceUnit"`
	PieceMeasureUnit   string           `json:"pieceMeasureUnit"`
	HaveOtherUnit      string           `json:"haveOtherUnit"`
	PackageScaledValue string           `json:"packageScaledValue"`
	PieceScaledValue   string           `json:"pieceScaledValue"`
	GoodsOtherUnits    []GoodsOtherUnit `json:"goodsOtherUnits,omitempty"`
}

// Register calls T130 with operation type 101 and adds the given goods.
// Request and response content are AES-encrypted. An empty success payload
// is treated as success. Per-item failures are returned on each result.
func (g *GoodsService) Register(ctx context.Context, items []Goods) ([]GoodsUploadResult, error) {
	return g.upload(ctx, goodsOpAdd, items)
}

// Update calls T130 with operation type 102 and modifies existing goods.
// Request and response content are AES-encrypted.
func (g *GoodsService) Update(ctx context.Context, items []Goods) ([]GoodsUploadResult, error) {
	return g.upload(ctx, goodsOpModify, items)
}

func (g *GoodsService) upload(ctx context.Context, op string, items []Goods) ([]GoodsUploadResult, error) {
	if len(items) == 0 {
		return nil, errors.New("efris: at least one goods item is required")
	}
	payload := make([]Goods, len(items))
	for i, item := range items {
		item.GoodsName = strings.TrimSpace(item.GoodsName)
		item.GoodsCode = strings.TrimSpace(item.GoodsCode)
		item.MeasureUnit = strings.TrimSpace(item.MeasureUnit)
		item.Currency = strings.TrimSpace(item.Currency)
		item.CommodityCategoryID = strings.TrimSpace(item.CommodityCategoryID)
		item.HaveExciseTax = strings.TrimSpace(item.HaveExciseTax)
		if item.GoodsName == "" || item.GoodsCode == "" {
			return nil, errors.New("efris: goods name and goods code are required")
		}
		if item.MeasureUnit == "" || item.Currency == "" || item.CommodityCategoryID == "" || item.HaveExciseTax == "" {
			return nil, errors.New("efris: measure unit, currency, commodity category, and excise flag are required")
		}
		item.OperationType = op
		payload[i] = item
	}
	raw, err := g.client.Call(ctx, "T130", payload)
	if err != nil {
		return nil, err
	}
	if len(raw) == 0 {
		g.client.debug("goods upload", "interface", "T130", "operation", op, "count", len(payload))
		return []GoodsUploadResult{}, nil
	}
	var out []GoodsUploadResult
	if err := decodeJSON("T130", raw, &out); err != nil {
		return nil, err
	}
	g.client.debug("goods upload", "interface", "T130", "operation", op, "count", len(out))
	return out, nil
}

// List calls T127 and returns one page of registered goods and services.
// Request and response content are AES-encrypted. Use the records to match
// later invoice lines to the catalogue.
func (g *GoodsService) List(ctx context.Context, q GoodsQuery) (*GoodsPage, error) {
	q.PageNo = strings.TrimSpace(q.PageNo)
	q.PageSize = strings.TrimSpace(q.PageSize)
	q.TIN = strings.TrimSpace(q.TIN)
	q.BranchID = strings.TrimSpace(q.BranchID)
	q.QueryType = strings.TrimSpace(q.QueryType)
	if q.PageNo == "" || q.PageSize == "" {
		return nil, errors.New("efris: page number and page size are required")
	}
	size, err := strconv.Atoi(q.PageSize)
	if err != nil || size < 1 || size > goodsQueryMax {
		return nil, errors.New("efris: page size must be an integer from 1 to 100")
	}
	if q.QueryType == "0" && (q.TIN == "" || q.BranchID == "") {
		return nil, errors.New("efris: agent goods query requires TIN and branch id")
	}
	raw, err := g.client.Call(ctx, "T127", q)
	if err != nil {
		return nil, err
	}
	var out GoodsPage
	if err := decodeJSON("T127", raw, &out); err != nil {
		return nil, err
	}
	g.client.debug("goods inquiry", "interface", "T127", "records", len(out.Records))
	return &out, nil
}

// ByCode calls T144 and returns unit details for the given goods codes.
// Codes may be passed as separate values; they are sent as a comma-separated
// list. The result includes only goods whose status is enabled.
func (g *GoodsService) ByCode(ctx context.Context, q GoodsByCodeQuery) ([]GoodsUnits, error) {
	codes := splitGoodsCodes(q.GoodsCode)
	if len(codes) == 0 {
		return nil, errors.New("efris: goods code is required")
	}
	q.GoodsCode = strings.Join(codes, ",")
	q.TIN = strings.TrimSpace(q.TIN)
	raw, err := g.client.Call(ctx, "T144", q)
	if err != nil {
		return nil, err
	}
	var out []GoodsUnits
	if err := decodeJSON("T144", raw, &out); err != nil {
		return nil, err
	}
	g.client.debug("goods by code", "interface", "T144", "count", len(out))
	return out, nil
}

func splitGoodsCodes(raw string) []string {
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Succeeded reports whether a T130 item result is a success. An empty
// return code is treated as success, matching URA's empty success payload.
func (r GoodsUploadResult) Succeeded() bool {
	code := strings.TrimSpace(r.ReturnCode)
	return code == "" || code == returnSuccess
}
