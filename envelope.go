package efris

// Envelope is the outer EFRIS JSON message: data, globalInfo, and returnStateInfo.
type Envelope struct {
	Data            Data            `json:"data"`
	GlobalInfo      GlobalInfo      `json:"globalInfo"`
	ReturnStateInfo ReturnStateInfo `json:"returnStateInfo"`
}

// Data carries the inner payload, its signature, and encoding flags.
type Data struct {
	Content         string          `json:"content"`
	Signature       string          `json:"signature"`
	DataDescription DataDescription `json:"dataDescription"`
}

// DataDescription declares how content is encoded.
// codeType: 0 plain text, 1 ciphertext.
// encryptCode: 1 RSA, 2 AES. It applies when codeType is 1.
// zipCode: 0 uncompressed, 1 compressed.
type DataDescription struct {
	CodeType    string `json:"codeType"`
	EncryptCode string `json:"encryptCode"`
	ZipCode     string `json:"zipCode"`
}

// GlobalInfo identifies the caller, device, and interface.
type GlobalInfo struct {
	AppID          string      `json:"appId"`
	Version        string      `json:"version"`
	DataExchangeID string      `json:"dataExchangeId"`
	InterfaceCode  string      `json:"interfaceCode"`
	RequestCode    string      `json:"requestCode"`
	RequestTime    string      `json:"requestTime"`
	ResponseCode   string      `json:"responseCode"`
	UserName       string      `json:"userName"`
	DeviceMAC      string      `json:"deviceMAC"`
	DeviceNo       string      `json:"deviceNo"`
	TIN            string      `json:"tin"`
	BRN            string      `json:"brn"`
	TaxpayerID     string      `json:"taxpayerID"`
	Longitude      string      `json:"longitude"`
	Latitude       string      `json:"latitude"`
	AgentType      string      `json:"agentType"`
	ExtendField    ExtendField `json:"extendField"`
}

// ExtendField holds optional envelope metadata.
type ExtendField struct {
	ResponseDateFormat string `json:"responseDateFormat"`
	ResponseTimeFormat string `json:"responseTimeFormat"`
	ReferenceNo        string `json:"referenceNo,omitempty"`
	OperatorName       string `json:"operatorName,omitempty"`
}

// ReturnStateInfo is the URA result. Success is returnCode "00".
type ReturnStateInfo struct {
	ReturnCode    string `json:"returnCode"`
	ReturnMessage string `json:"returnMessage"`
}

const (
	codeTypePlain  = "0"
	codeTypeCipher = "1"
	encryptRSA     = "1"
	encryptAES     = "2"
	zipNone        = "0"
	zipGzip        = "1"

	returnSuccess     = "00"
	returnKeyMissing  = "401"
	returnKeyExpired  = "402"
	requestCodeClient = "TP"
	responseCodeURA   = "TA"
)
