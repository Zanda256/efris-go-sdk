package efris

import "context"

// Login is the T103 sign-in result: the registered taxpayer, device, branch,
// tax types, and the dictionary versions URA currently publishes.
type Login struct {
	Device                       DeviceInfo     `json:"device"`
	Taxpayer                     LoginTaxpayer  `json:"taxpayer"`
	TaxpayerBranch               TaxpayerBranch `json:"taxpayerBranch"`
	TaxType                      []TaxType      `json:"taxType"`
	DictionaryVersion            string         `json:"dictionaryVersion"`
	IssueTaxTypeRestrictions     string         `json:"issueTaxTypeRestrictions"`
	TaxpayerBranchVersion        string         `json:"taxpayerBranchVersion"`
	CommodityCategoryVersion     string         `json:"commodityCategoryVersion"`
	ExciseDutyVersion            string         `json:"exciseDutyVersion"`
	SellersLogo                  string         `json:"sellersLogo"`
	WhetherEnableServerStock     string         `json:"whetherEnableServerStock"`
	GoodsStockLimit              string         `json:"goodsStockLimit"`
	ExportCommodityTaxRate       string         `json:"exportCommodityTaxRate"`
	ExportInvoiceExciseDuty      string         `json:"exportInvoiceExciseDuty"`
	MaxGrossAmount               string         `json:"maxGrossAmount"`
	IsAllowBackDate              string         `json:"isAllowBackDate"`
	IsReferenceNumberMandatory   string         `json:"isReferenceNumberMandatory"`
	IsAllowIssueRebate           string         `json:"isAllowIssueRebate"`
	IsDutyFreeTaxpayer           string         `json:"isDutyFreeTaxpayer"`
	IsAllowIssueCreditWithoutFDN string         `json:"isAllowIssueCreditWithoutFDN"`
	PeriodDate                   string         `json:"periodDate"`
	IsTaxCategoryCodeMandatory   string         `json:"isTaxCategoryCodeMandatory"`
	IsAllowIssueInvoice          string         `json:"isAllowIssueInvoice"`
	IsAllowOutOfScopeVAT         string         `json:"isAllowOutOfScopeVAT"`
	CreditMemoPeriodDate         string         `json:"creditMemoPeriodDate"`
	CommGoodsLatestModifyVersion string         `json:"commGoodsLatestModifyVersion"`
	FinancialYearDate            string         `json:"financialYearDate"`
	BuyerModifiedTimes           string         `json:"buyerModifiedTimes"`
	BuyerModificationPeriod      string         `json:"buyerModificationPeriod"`
	AgentFlag                    string         `json:"agentFlag"`
	WebServiceURL                string         `json:"webServiceURL"`
	Environment                  string         `json:"environment"`
	FrequentContactsLimit        string         `json:"frequentContactsLimit"`
	AutoCalculateSectionE        string         `json:"autoCalculateSectionE"`
	AutoCalculateSectionF        string         `json:"autoCalculateSectionF"`
	HSCodeVersion                string         `json:"hsCodeVersion"`
	IssueDebitNote               string         `json:"issueDebitNote"`
	QRCodeURL                    string         `json:"qrCodeURL"`
}

// DeviceInfo is the registered EFRIS device returned by login.
type DeviceInfo struct {
	DeviceModel   string `json:"deviceModel"`
	DeviceNo      string `json:"deviceNo"`
	DeviceStatus  string `json:"deviceStatus"`
	DeviceType    string `json:"deviceType"`
	ValidPeriod   string `json:"validPeriod"`
	OfflineAmount string `json:"offlineAmount"`
	OfflineDays   string `json:"offlineDays"`
	OfflineValue  string `json:"offlineValue"`
}

// LoginTaxpayer is the signed-in taxpayer profile from T103.
type LoginTaxpayer struct {
	ID                           string `json:"id"`
	TIN                          string `json:"tin"`
	NINBRN                       string `json:"ninBrn"`
	LegalName                    string `json:"legalName"`
	BusinessName                 string `json:"businessName"`
	BusinessType                 string `json:"businessType"`
	TaxpayerStatusID             string `json:"taxpayerStatusId"`
	TaxpayerRegistrationStatusID string `json:"taxpayerRegistrationStatusId"`
	TaxpayerType                 string `json:"taxpayerType"`
	DepartmentID                 string `json:"departmentId"`
	ContactName                  string `json:"contactName"`
	ContactEmail                 string `json:"contactEmail"`
	ContactMobile                string `json:"contactMobile"`
	ContactNumber                string `json:"contactNumber"`
	PlaceOfBusiness              string `json:"placeOfBusiness"`
}

// TaxpayerBranch is the branch attached to the signed-in device.
type TaxpayerBranch struct {
	BranchCode      string `json:"branchCode"`
	BranchName      string `json:"branchName"`
	BranchType      string `json:"branchType"`
	ContactName     string `json:"contactName"`
	ContactEmail    string `json:"contactEmail"`
	ContactMobile   string `json:"contactMobile"`
	ContactNumber   string `json:"contactNumber"`
	PlaceOfBusiness string `json:"placeOfBusiness"`
}

// TaxType is one tax registration returned by login.
type TaxType struct {
	TaxTypeName      string `json:"taxTypeName"`
	TaxTypeCode      string `json:"taxTypeCode"`
	RegistrationDate string `json:"registrationDate"`
	CancellationDate string `json:"cancellationDate"`
}

// Login calls T103 and returns the signed-in taxpayer, device, and dictionary
// versions. The request is unencrypted. The response is decrypted with the
// T104 AES key. Call fetches that key when it is missing.
//
// URA marks T103 as optional for later transactions. Call it to read device
// limits and dictionary versions, and to send the returned taxpayer id on
// later envelopes. ServerTime and RefreshAESKey already cover clock sync and
// the AES session key, so Login does not repeat those calls itself.
func (c *Client) Login(ctx context.Context) (*Login, error) {
	raw, err := c.Call(ctx, "T103", nil)
	if err != nil {
		return nil, err
	}
	var out Login
	if err := decodeJSON("T103", raw, &out); err != nil {
		return nil, err
	}
	c.setTaxpayerID(out.Taxpayer.ID)
	c.debug("login", "interface", "T103", "tin", out.Taxpayer.TIN)
	return &out, nil
}
