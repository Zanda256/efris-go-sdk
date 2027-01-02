package efris

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

const (
	invoiceQueryMax       = 100
	invoiceTypeNormal     = "1"
	invoiceTypeDebitNote  = "4"
	invoiceSourceWebAPI   = "103"
	invoiceModeOnline     = "1"
	invoiceIndustryAir    = "109"
	invoiceQueryInput     = "0"
	invoiceDiscountLine   = "0"
	invoiceCheckReference = "1"
)

// InvoicesService issues invoices and receipts and reads issued documents.
type InvoicesService struct {
	client *Client
}

// InvoicePage is one page of issued invoices, newest first.
type InvoicePage struct {
	Page    InvoicePageInfo `json:"page"`
	Records []InvoiceRecord `json:"records"`
}

// Invoice is the T109 request. The caller computes every line total, line
// tax, tax detail, and summary amount; the client sends them unchanged.
// Amounts, quantities, and rates are decimal strings.
type Invoice struct {
	SellerDetails        InvoiceSeller        `json:"sellerDetails"`
	BasicInformation     InvoiceInfo          `json:"basicInformation"`
	BuyerDetails         InvoiceBuyer         `json:"buyerDetails"`
	BuyerExtend          *InvoiceBuyerExtend  `json:"buyerExtend,omitempty"`
	GoodsDetails         []InvoiceItem        `json:"goodsDetails"`
	TaxDetails           []InvoiceTax         `json:"taxDetails,omitempty"`
	Summary              InvoiceSummary       `json:"summary"`
	PayWay               []InvoicePayment     `json:"payWay,omitempty"`
	Extend               *InvoiceExtend       `json:"extend,omitempty"`
	ImportServicesSeller *InvoiceImportSeller `json:"importServicesSeller,omitempty"`
	AirlineGoodsDetails  []InvoiceItem        `json:"airlineGoodsDetails,omitempty"`
	EDCDetails           *InvoiceEDC          `json:"edcDetails,omitempty"`
}

// InvoiceDetails is an issued document returned by T109 or T108.
// BasicInformation holds the fiscal document number and antifake code, and
// Summary.QRCode holds the QR code content.
type InvoiceDetails struct {
	Invoice
	Custom           *InvoiceCustoms          `json:"custom,omitempty"`
	ExistInvoiceList []ExistingInvoice        `json:"existInvoiceList,omitempty"`
	AgentEntity      *InvoiceAgent            `json:"agentEntity,omitempty"`
	CreditNoteExtend *InvoiceCreditNoteExtend `json:"creditNoteExtend,omitempty"`
}

// InvoiceQuery filters an invoice inquiry. InvoiceKind, PageNo, and
// PageSize are required. InvoiceKind 1 is invoice and 2 is receipt.
// PageSize cannot exceed 100. StartDate and EndDate use yyyy-MM-dd.
// InvoiceType accepts comma-separated codes. QueryType 1 (the default)
// reads output invoices; 0 reads input invoices and requires empty buyer
// filters.
type InvoiceQuery struct {
	OriInvoiceNo              string `json:"oriInvoiceNo,omitempty"`
	InvoiceNo                 string `json:"invoiceNo,omitempty"`
	DeviceNo                  string `json:"deviceNo,omitempty"`
	BuyerTIN                  string `json:"buyerTin,omitempty"`
	BuyerNINBRN               string `json:"buyerNinBrn,omitempty"`
	BuyerLegalName            string `json:"buyerLegalName,omitempty"`
	CombineKeywords           string `json:"combineKeywords,omitempty"`
	InvoiceType               string `json:"invoiceType,omitempty"`
	InvoiceKind               string `json:"invoiceKind"`
	IsInvalid                 string `json:"isInvalid,omitempty"`
	IsRefund                  string `json:"isRefund,omitempty"`
	StartDate                 string `json:"startDate,omitempty"`
	EndDate                   string `json:"endDate,omitempty"`
	PageNo                    string `json:"pageNo"`
	PageSize                  string `json:"pageSize"`
	ReferenceNo               string `json:"referenceNo,omitempty"`
	BranchName                string `json:"branchName,omitempty"`
	QueryType                 string `json:"queryType,omitempty"`
	DataSource                string `json:"dataSource,omitempty"`
	SellerTINOrNIN            string `json:"sellerTinOrNin,omitempty"`
	SellerLegalOrBusinessName string `json:"sellerLegalOrBusinessName,omitempty"`
}

// InvoicePageInfo is the T106 paging block.
type InvoicePageInfo struct {
	PageNo    string `json:"pageNo"`
	PageSize  string `json:"pageSize"`
	TotalSize string `json:"totalSize"`
	PageCount string `json:"pageCount"`
}

// InvoiceRecord is one T106 result. Pass InvoiceNo to Details. BusinessName
// appears only in the T106 field table.
type InvoiceRecord struct {
	ID                  string `json:"id"`
	InvoiceNo           string `json:"invoiceNo"`
	OriInvoiceID        string `json:"oriInvoiceId"`
	OriInvoiceNo        string `json:"oriInvoiceNo"`
	IssuedDate          string `json:"issuedDate"`
	BusinessName        string `json:"businessName"`
	BuyerTIN            string `json:"buyerTin"`
	BuyerLegalName      string `json:"buyerLegalName"`
	BuyerNINBRN         string `json:"buyerNinBrn"`
	Currency            string `json:"currency"`
	GrossAmount         string `json:"grossAmount"`
	TaxAmount           string `json:"taxAmount"`
	DataSource          string `json:"dataSource"`
	IsInvalid           string `json:"isInvalid"`
	IsRefund            string `json:"isRefund"`
	InvoiceType         string `json:"invoiceType"`
	InvoiceKind         string `json:"invoiceKind"`
	InvoiceIndustryCode string `json:"invoiceIndustryCode"`
	BranchName          string `json:"branchName"`
	DeviceNo            string `json:"deviceNo"`
	UploadingTime       string `json:"uploadingTime"`
	ReferenceNo         string `json:"referenceNo"`
	Operator            string `json:"operator"`
	UserName            string `json:"userName"`
}

// InvoiceDetailsQuery identifies one invoice by its fiscal document number.
type InvoiceDetailsQuery struct {
	InvoiceNo string `json:"invoiceNo"`
}

// InvoiceSeller is the sellerDetails block. Issue fills an empty TIN from
// Config.TIN. IsCheckReferenceNo "1" asks URA to check ReferenceNo for
// duplicates. PassportNumber, BranchName, and BranchCode are response
// fields.
type InvoiceSeller struct {
	TIN                string `json:"tin"`
	NINBRN             string `json:"ninBrn,omitempty"`
	PassportNumber     string `json:"passportNumber,omitempty"`
	LegalName          string `json:"legalName"`
	BusinessName       string `json:"businessName,omitempty"`
	Address            string `json:"address,omitempty"`
	MobilePhone        string `json:"mobilePhone,omitempty"`
	LinePhone          string `json:"linePhone,omitempty"`
	EmailAddress       string `json:"emailAddress"`
	PlaceOfBusiness    string `json:"placeOfBusiness,omitempty"`
	ReferenceNo        string `json:"referenceNo,omitempty"`
	BranchID           string `json:"branchId,omitempty"`
	IsCheckReferenceNo string `json:"isCheckReferenceNo,omitempty"`
	BranchName         string `json:"branchName,omitempty"`
	BranchCode         string `json:"branchCode,omitempty"`
}

// InvoiceInfo is the basicInformation block. On a request, IssuedDate uses
// yyyy-MM-dd HH:mm:ss and Currency is a T115 currencyType name such as UGX.
// InvoiceType 1 is invoice or receipt and 4 is debit note, which requires
// OriInvoiceID. InvoiceKind 1 is invoice and 2 is receipt. Issue fills an
// empty DeviceNo from Config.DeviceNo, an empty InvoiceType with 1, and an
// empty DataSource with 103 (web service API). InvoiceNo and AntifakeCode
// must be empty on a request. Response dates use dd/MM/yyyy HH:mm:ss.
type InvoiceInfo struct {
	InvoiceID           string `json:"invoiceId,omitempty"`
	InvoiceNo           string `json:"invoiceNo,omitempty"`
	OriInvoiceNo        string `json:"oriInvoiceNo,omitempty"`
	AntifakeCode        string `json:"antifakeCode,omitempty"`
	DeviceNo            string `json:"deviceNo"`
	IssuedDate          string `json:"issuedDate"`
	OriIssuedDate       string `json:"oriIssuedDate,omitempty"`
	OriGrossAmount      string `json:"oriGrossAmount,omitempty"`
	Operator            string `json:"operator"`
	Currency            string `json:"currency"`
	OriInvoiceID        string `json:"oriInvoiceId,omitempty"`
	InvoiceType         string `json:"invoiceType"`
	InvoiceKind         string `json:"invoiceKind"`
	DataSource          string `json:"dataSource"`
	IsInvalid           string `json:"isInvalid,omitempty"`
	IsRefund            string `json:"isRefund,omitempty"`
	InvoiceIndustryCode string `json:"invoiceIndustryCode,omitempty"`
	IsBatch             string `json:"isBatch,omitempty"`
	CurrencyRate        string `json:"currencyRate,omitempty"`
}

// InvoiceBuyer is the buyerDetails block. BuyerType 0 is B2B, 1 B2C, 2
// foreigner, and 3 B2G.
type InvoiceBuyer struct {
	BuyerTIN          string `json:"buyerTin,omitempty"`
	BuyerNINBRN       string `json:"buyerNinBrn,omitempty"`
	BuyerPassportNum  string `json:"buyerPassportNum,omitempty"`
	BuyerLegalName    string `json:"buyerLegalName,omitempty"`
	BuyerBusinessName string `json:"buyerBusinessName,omitempty"`
	BuyerAddress      string `json:"buyerAddress,omitempty"`
	BuyerEmail        string `json:"buyerEmail,omitempty"`
	BuyerMobilePhone  string `json:"buyerMobilePhone,omitempty"`
	BuyerLinePhone    string `json:"buyerLinePhone,omitempty"`
	BuyerPlaceOfBusi  string `json:"buyerPlaceOfBusi,omitempty"`
	BuyerType         string `json:"buyerType"`
	BuyerCitizenship  string `json:"buyerCitizenship,omitempty"`
	BuyerSector       string `json:"buyerSector,omitempty"`
	BuyerReferenceNo  string `json:"buyerReferenceNo,omitempty"`
	NonResidentFlag   string `json:"nonResidentFlag,omitempty"`
	DeliveryTermsCode string `json:"deliveryTermsCode,omitempty"`
}

// InvoiceBuyerExtend is the optional buyerExtend block.
type InvoiceBuyerExtend struct {
	PropertyType              string `json:"propertyType,omitempty"`
	District                  string `json:"district,omitempty"`
	MunicipalityCounty        string `json:"municipalityCounty,omitempty"`
	DivisionSubcounty         string `json:"divisionSubcounty,omitempty"`
	Town                      string `json:"town,omitempty"`
	CellVillage               string `json:"cellVillage,omitempty"`
	EffectiveRegistrationDate string `json:"effectiveRegistrationDate,omitempty"`
	MeterStatus               string `json:"meterStatus,omitempty"`
}

// InvoiceItem is one goodsDetails or airlineGoodsDetails line. ItemCode and
// Item match a registered goods item, and UnitOfMeasure is a T115 rateUnit
// value. The caller computes Total and Tax. TaxRate is a fraction such as
// "0.18", "0" for zero-rated, or "-" for exempt. OrderNumber starts at "0".
// DiscountFlag 0 is a discount line, 1 a discounted item, and 2 a normal
// item. DeemedFlag and ExciseFlag are 1 for yes and 2 for no.
// HighSeaBondFlag, HighSeaBondCode, and HighSeaBondNo use the names in the
// sample payloads and return codes; the field table calls them
// bondHighSea*.
type InvoiceItem struct {
	InvoiceItemID     string `json:"invoiceItemId,omitempty"`
	Item              string `json:"item"`
	ItemCode          string `json:"itemCode,omitempty"`
	Qty               string `json:"qty,omitempty"`
	UnitOfMeasure     string `json:"unitOfMeasure,omitempty"`
	UnitPrice         string `json:"unitPrice,omitempty"`
	Total             string `json:"total"`
	TaxRate           string `json:"taxRate,omitempty"`
	Tax               string `json:"tax,omitempty"`
	DiscountTotal     string `json:"discountTotal,omitempty"`
	DiscountTaxRate   string `json:"discountTaxRate,omitempty"`
	OrderNumber       string `json:"orderNumber"`
	DiscountFlag      string `json:"discountFlag,omitempty"`
	DeemedFlag        string `json:"deemedFlag,omitempty"`
	ExciseFlag        string `json:"exciseFlag,omitempty"`
	CategoryID        string `json:"categoryId,omitempty"`
	CategoryName      string `json:"categoryName,omitempty"`
	GoodsCategoryID   string `json:"goodsCategoryId,omitempty"`
	GoodsCategoryName string `json:"goodsCategoryName,omitempty"`
	ExciseRate        string `json:"exciseRate,omitempty"`
	ExciseRule        string `json:"exciseRule,omitempty"`
	ExciseTax         string `json:"exciseTax,omitempty"`
	Pack              string `json:"pack,omitempty"`
	Stick             string `json:"stick,omitempty"`
	ExciseUnit        string `json:"exciseUnit,omitempty"`
	ExciseCurrency    string `json:"exciseCurrency,omitempty"`
	ExciseRateName    string `json:"exciseRateName,omitempty"`
	VATApplicableFlag string `json:"vatApplicableFlag,omitempty"`
	DeemedExemptCode  string `json:"deemedExemptCode,omitempty"`
	VATProjectID      string `json:"vatProjectId,omitempty"`
	VATProjectName    string `json:"vatProjectName,omitempty"`
	HSCode            string `json:"hsCode,omitempty"`
	HSName            string `json:"hsName,omitempty"`
	TotalWeight       string `json:"totalWeight,omitempty"`
	PieceQty          string `json:"pieceQty,omitempty"`
	PieceMeasureUnit  string `json:"pieceMeasureUnit,omitempty"`
	HighSeaBondFlag   string `json:"highSeaBondFlag,omitempty"`
	HighSeaBondCode   string `json:"highSeaBondCode,omitempty"`
	HighSeaBondNo     string `json:"highSeaBondNo,omitempty"`
}

// InvoiceTax is one taxDetails entry computed by the caller.
// TaxCategoryCode 01 is standard, 02 zero-rated, 03 exempt, 04 deemed, 05
// excise duty, and 11 VAT not applicable. TaxCategory appears only in
// responses.
type InvoiceTax struct {
	TaxCategoryCode string `json:"taxCategoryCode,omitempty"`
	TaxCategory     string `json:"taxCategory,omitempty"`
	NetAmount       string `json:"netAmount"`
	TaxRate         string `json:"taxRate"`
	TaxAmount       string `json:"taxAmount"`
	GrossAmount     string `json:"grossAmount"`
	ExciseUnit      string `json:"exciseUnit,omitempty"`
	ExciseCurrency  string `json:"exciseCurrency,omitempty"`
	TaxRateName     string `json:"taxRateName,omitempty"`
}

// InvoiceSummary is the summary block computed by the caller. ItemCount is
// the number of goods lines excluding discount lines. Issue fills an empty
// ModeCode with 1 (online). QRCode is returned by URA.
type InvoiceSummary struct {
	NetAmount      string `json:"netAmount"`
	TaxAmount      string `json:"taxAmount"`
	GrossAmount    string `json:"grossAmount"`
	OriGrossAmount string `json:"oriGrossAmount,omitempty"`
	ItemCount      string `json:"itemCount"`
	ModeCode       string `json:"modeCode"`
	Remarks        string `json:"remarks,omitempty"`
	QRCode         string `json:"qrCode,omitempty"`
}

// InvoicePayment is one payWay entry. PaymentMode comes from the T115
// payWay list, for example 102 for cash. OrderNumber is a lowercase letter
// starting at "a".
type InvoicePayment struct {
	PaymentMode   string `json:"paymentMode"`
	PaymentAmount string `json:"paymentAmount"`
	OrderNumber   string `json:"orderNumber"`
}

// InvoiceExtend is the extend block, required for debit notes. Debit note
// ReasonCode 101 is an increase in value, 102 a buyer request, and 103
// others.
type InvoiceExtend struct {
	Reason     string `json:"reason,omitempty"`
	ReasonCode string `json:"reasonCode,omitempty"`
}

// InvoiceImportSeller is the importServicesSeller block for imported
// services (industry 104).
type InvoiceImportSeller struct {
	ImportBusinessName      string `json:"importBusinessName,omitempty"`
	ImportEmailAddress      string `json:"importEmailAddress,omitempty"`
	ImportContactNumber     string `json:"importContactNumber,omitempty"`
	ImportAddress           string `json:"importAddress,omitempty"`
	ImportInvoiceDate       string `json:"importInvoiceDate,omitempty"`
	ImportAttachmentName    string `json:"importAttachmentName,omitempty"`
	ImportAttachmentContent string `json:"importAttachmentContent,omitempty"`
}

// InvoiceEDC is the edcDetails block for fuel invoices (industry 110).
type InvoiceEDC struct {
	TankNo                 string `json:"tankNo,omitempty"`
	PumpNo                 string `json:"pumpNo,omitempty"`
	NozzleNo               string `json:"nozzleNo,omitempty"`
	ControllerNo           string `json:"controllerNo,omitempty"`
	AcquisitionEquipmentNo string `json:"acquisitionEquipmentNo,omitempty"`
	LevelGaugeNo           string `json:"levelGaugeNo,omitempty"`
	MVRN                   string `json:"mvrn,omitempty"`
	UpdateTimes            string `json:"updateTimes,omitempty"`
}

// InvoiceCustoms is the custom block returned by T108.
type InvoiceCustoms struct {
	SADNumber          string `json:"sadNumber,omitempty"`
	Office             string `json:"office,omitempty"`
	CIF                string `json:"cif,omitempty"`
	WarehouseNumber    string `json:"wareHouseNumber,omitempty"`
	WarehouseName      string `json:"wareHouseName,omitempty"`
	DestinationCountry string `json:"destinationCountry,omitempty"`
	OriginCountry      string `json:"originCountry,omitempty"`
	ImportExportFlag   string `json:"importExportFlag,omitempty"`
	ConfirmStatus      string `json:"confirmStatus,omitempty"`
	ValuationMethod    string `json:"valuationMethod,omitempty"`
	PRN                string `json:"prn,omitempty"`
	ExportRegime       string `json:"exportRegime,omitempty"`
}

// InvoiceAgent is the agentEntity block returned in responses.
type InvoiceAgent struct {
	TIN          string `json:"tin,omitempty"`
	LegalName    string `json:"legalName,omitempty"`
	BusinessName string `json:"businessName,omitempty"`
	Address      string `json:"address,omitempty"`
}

// InvoiceCreditNoteExtend is the creditNoteExtend block returned by T108.
type InvoiceCreditNoteExtend struct {
	PreGrossAmount string `json:"preGrossAmount,omitempty"`
	PreTaxAmount   string `json:"preTaxAmount,omitempty"`
	PreNetAmount   string `json:"preNetAmount,omitempty"`
}

// ExistingInvoice is one existInvoiceList entry in a T109 response. The
// specification shows this block only in its sample response.
type ExistingInvoice struct {
	InvoiceNo    string `json:"invoiceNo,omitempty"`
	AntifakeCode string `json:"antifakeCode,omitempty"`
	QRCode       string `json:"qrCode,omitempty"`
}

// Issue calls T109 and uploads one online invoice, receipt, or debit note.
// Request and response content are AES-encrypted.
//
// The caller supplies computed totals, tax details, and the summary. Issue
// checks required fields and leaves arithmetic and industry-specific rules
// to URA.
//
// Issue never retries after a timeout or HTTP 5xx, because URA may have
// accepted the invoice. After a *TransportError or *ProtocolError, look the
// invoice up with List before issuing it again. Return codes 401 and 402
// refresh the AES key and retry once.
func (s *InvoicesService) Issue(ctx context.Context, inv Invoice) (*InvoiceDetails, error) {
	payload, err := prepareInvoice(inv, s.client.cfg.TIN, s.client.cfg.DeviceNo)
	if err != nil {
		return nil, err
	}
	raw, err := s.client.Call(ctx, "T109", payload)
	if err != nil {
		return nil, err
	}
	var out InvoiceDetails
	if err := decodeInvoice("T109", raw, &out); err != nil {
		return nil, err
	}
	if out.BasicInformation.InvoiceNo == "" && len(out.ExistInvoiceList) == 0 {
		return nil, &ProtocolError{InterfaceCode: "T109", Err: errors.New("response is missing invoice number")}
	}
	s.client.debug("invoice upload", "interface", "T109", "invoiceNo", out.BasicInformation.InvoiceNo)
	return &out, nil
}

// List calls T106 and returns one page of issued documents, newest first.
// Request and response content are AES-encrypted.
func (s *InvoicesService) List(ctx context.Context, q InvoiceQuery) (*InvoicePage, error) {
	q.PageNo = strings.TrimSpace(q.PageNo)
	q.PageSize = strings.TrimSpace(q.PageSize)
	q.InvoiceKind = strings.TrimSpace(q.InvoiceKind)
	q.QueryType = strings.TrimSpace(q.QueryType)
	q.StartDate = strings.TrimSpace(q.StartDate)
	q.EndDate = strings.TrimSpace(q.EndDate)
	if !validInvoiceKind(q.InvoiceKind) {
		return nil, errors.New("efris: invoice kind must be 1 (invoice) or 2 (receipt)")
	}
	if q.PageNo == "" || q.PageSize == "" {
		return nil, errors.New("efris: page number and page size are required")
	}
	size, err := strconv.Atoi(q.PageSize)
	if err != nil || size < 1 || size > invoiceQueryMax {
		return nil, errors.New("efris: page size must be an integer from 1 to 100")
	}
	for _, d := range []string{q.StartDate, q.EndDate} {
		if d != "" && !validStockDate(d) {
			return nil, errors.New("efris: invoice query dates must be yyyy-MM-dd")
		}
	}
	if q.QueryType == invoiceQueryInput && (q.BuyerTIN != "" || q.BuyerNINBRN != "" || q.BuyerLegalName != "") {
		return nil, errors.New("efris: input invoice query requires empty buyer filters")
	}
	raw, err := s.client.Call(ctx, "T106", q)
	if err != nil {
		return nil, err
	}
	var out InvoicePage
	if err := decodeInvoice("T106", raw, &out); err != nil {
		return nil, err
	}
	s.client.debug("invoice inquiry", "interface", "T106", "records", len(out.Records))
	return &out, nil
}

// Details calls T108 and returns one issued document by fiscal document
// number. Request and response content are AES-encrypted.
func (s *InvoicesService) Details(ctx context.Context, q InvoiceDetailsQuery) (*InvoiceDetails, error) {
	q.InvoiceNo = strings.TrimSpace(q.InvoiceNo)
	if q.InvoiceNo == "" {
		return nil, errors.New("efris: invoice number is required")
	}
	raw, err := s.client.Call(ctx, "T108", q)
	if err != nil {
		return nil, err
	}
	var out InvoiceDetails
	if err := decodeInvoice("T108", raw, &out); err != nil {
		return nil, err
	}
	s.client.debug("invoice details", "interface", "T108", "invoiceNo", q.InvoiceNo)
	return &out, nil
}

type invoiceField struct {
	name  string
	value string
}

func requireInvoiceFields(prefix string, fields ...invoiceField) error {
	for _, f := range fields {
		if strings.TrimSpace(f.value) == "" {
			return fmt.Errorf("efris: %s%s is required", prefix, f.name)
		}
	}
	return nil
}

func validInvoiceKind(v string) bool {
	return v == "1" || v == "2"
}

func defaultString(v, fallback string) string {
	if v = strings.TrimSpace(v); v == "" {
		return fallback
	}
	return v
}

func prepareInvoice(inv Invoice, tin, deviceNo string) (Invoice, error) {
	seller, info, sum := &inv.SellerDetails, &inv.BasicInformation, &inv.Summary
	seller.TIN = defaultString(seller.TIN, tin)
	info.DeviceNo = defaultString(info.DeviceNo, deviceNo)
	info.InvoiceType = defaultString(info.InvoiceType, invoiceTypeNormal)
	info.DataSource = defaultString(info.DataSource, invoiceSourceWebAPI)
	info.InvoiceKind = strings.TrimSpace(info.InvoiceKind)
	info.IssuedDate = strings.TrimSpace(info.IssuedDate)
	sum.ModeCode = defaultString(sum.ModeCode, invoiceModeOnline)

	if seller.TIN != tin {
		return Invoice{}, errors.New("efris: seller TIN must match the client TIN")
	}
	if info.DeviceNo != deviceNo {
		return Invoice{}, errors.New("efris: invoice device number must match the client device number")
	}
	if err := requireInvoiceFields("seller ",
		invoiceField{"legal name", seller.LegalName},
		invoiceField{"email address", seller.EmailAddress}); err != nil {
		return Invoice{}, err
	}
	if seller.IsCheckReferenceNo == invoiceCheckReference && strings.TrimSpace(seller.ReferenceNo) == "" {
		return Invoice{}, errors.New("efris: seller reference number is required when duplicate checking is on")
	}

	if err := requireInvoiceFields("invoice ",
		invoiceField{"issued date", info.IssuedDate},
		invoiceField{"operator", info.Operator},
		invoiceField{"currency", info.Currency}); err != nil {
		return Invoice{}, err
	}
	if _, err := time.Parse("2006-01-02 15:04:05", info.IssuedDate); err != nil {
		return Invoice{}, errors.New("efris: invoice issued date must be yyyy-MM-dd HH:mm:ss")
	}
	if !validInvoiceKind(info.InvoiceKind) {
		return Invoice{}, errors.New("efris: invoice kind must be 1 (invoice) or 2 (receipt)")
	}
	switch info.InvoiceType {
	case invoiceTypeNormal:
		if info.OriInvoiceID != "" {
			return Invoice{}, errors.New("efris: original invoice id must be empty for an invoice or receipt")
		}
	case invoiceTypeDebitNote:
		if strings.TrimSpace(info.OriInvoiceID) == "" || inv.Extend == nil {
			return Invoice{}, errors.New("efris: debit note requires original invoice id and extend reason")
		}
	default:
		return Invoice{}, errors.New("efris: invoice type must be 1 (invoice or receipt) or 4 (debit note)")
	}
	if sum.ModeCode != invoiceModeOnline {
		return Invoice{}, errors.New("efris: only online mode code 1 is supported")
	}
	if info.InvoiceNo != "" || info.AntifakeCode != "" {
		return Invoice{}, errors.New("efris: invoice number and antifake code must be empty when issuing")
	}

	switch inv.BuyerDetails.BuyerType {
	case "0", "1", "2", "3":
	default:
		return Invoice{}, errors.New("efris: buyer type must be 0, 1, 2, or 3")
	}

	if len(inv.GoodsDetails) == 0 {
		if info.InvoiceIndustryCode != invoiceIndustryAir || len(inv.AirlineGoodsDetails) == 0 {
			return Invoice{}, errors.New("efris: at least one invoice item is required")
		}
		inv.GoodsDetails = []InvoiceItem{}
	}
	for i, item := range inv.GoodsDetails {
		prefix := fmt.Sprintf("invoice item %d ", i)
		if err := requireInvoiceFields(prefix,
			invoiceField{"name", item.Item},
			invoiceField{"total", item.Total},
			invoiceField{"order number", item.OrderNumber},
			invoiceField{"discount flag", item.DiscountFlag},
			invoiceField{"deemed flag", item.DeemedFlag},
			invoiceField{"excise flag", item.ExciseFlag}); err != nil {
			return Invoice{}, err
		}
		if item.DiscountFlag == invoiceDiscountLine {
			continue
		}
		if err := requireInvoiceFields(prefix,
			invoiceField{"quantity", item.Qty},
			invoiceField{"unit of measure", item.UnitOfMeasure},
			invoiceField{"unit price", item.UnitPrice}); err != nil {
			return Invoice{}, err
		}
	}
	for i, tax := range inv.TaxDetails {
		if err := requireInvoiceFields(fmt.Sprintf("invoice tax %d ", i),
			invoiceField{"net amount", tax.NetAmount},
			invoiceField{"tax rate", tax.TaxRate},
			invoiceField{"tax amount", tax.TaxAmount},
			invoiceField{"gross amount", tax.GrossAmount}); err != nil {
			return Invoice{}, err
		}
	}
	if err := requireInvoiceFields("invoice summary ",
		invoiceField{"net amount", sum.NetAmount},
		invoiceField{"tax amount", sum.TaxAmount},
		invoiceField{"gross amount", sum.GrossAmount},
		invoiceField{"item count", sum.ItemCount}); err != nil {
		return Invoice{}, err
	}
	for i, p := range inv.PayWay {
		if err := requireInvoiceFields(fmt.Sprintf("invoice payment %d ", i),
			invoiceField{"mode", p.PaymentMode},
			invoiceField{"amount", p.PaymentAmount},
			invoiceField{"order number", p.OrderNumber}); err != nil {
			return Invoice{}, err
		}
	}
	return inv, nil
}

// decodeInvoice decodes an invoice response. Every leaf field is a string,
// so bare JSON numbers are kept as their exact source text.
func decodeInvoice(code string, raw json.RawMessage, dest any) error {
	err := decodeJSON(code, raw, dest)
	if err == nil || len(raw) == 0 {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var tree any
	if dec.Decode(&tree) != nil {
		return err
	}
	normalized, mErr := json.Marshal(stringifyNumbers(tree))
	if mErr != nil {
		return err
	}
	return decodeJSON(code, normalized, dest)
}

func stringifyNumbers(v any) any {
	switch t := v.(type) {
	case json.Number:
		return t.String()
	case map[string]any:
		for k, e := range t {
			t[k] = stringifyNumbers(e)
		}
	case []any:
		for i, e := range t {
			t[i] = stringifyNumbers(e)
		}
	}
	return v
}
