package efris

// requestEncrypted reports whether the interface request content is AES-encrypted
// in online mode, per API documentation v24.0.1. Unknown codes default to
// encrypted so later business interfaces stay usable through Call.
func requestEncrypted(code string) bool {
	if encrypted, ok := requestEncrypt[code]; ok {
		return encrypted
	}
	return true
}

// needsAES reports whether a call needs a T104 session key, either to encrypt
// the request or to decrypt the documented response.
func needsAES(code string) bool {
	if requestEncrypted(code) {
		return true
	}
	if encrypted, ok := responseEncrypt[code]; ok {
		return encrypted
	}
	return true
}

func invoiceUpload(code string) bool {
	return code == "T109" || code == "T129"
}

func keyExpired(code string) bool {
	return code == returnKeyMissing || code == returnKeyExpired
}

// Flags from URA API documentation v24.0.1, "Request Encrypted" / "Response Encrypted".
var requestEncrypt = map[string]bool{
	"T101": false, "T102": false, "T103": false, "T104": false, "T105": true,
	"T106": true, "T107": true, "T108": true, "T109": true, "T110": true,
	"T111": true, "T112": true, "T113": true, "T114": true, "T115": false,
	"T116": true, "T117": true, "T118": true, "T119": true, "T120": true,
	"T121": true, "T122": true, "T123": false, "T124": false, "T125": false,
	"T126": true, "T127": true, "T128": true, "T129": true, "T130": true,
	"T131": true, "T132": true, "T133": true, "T134": true, "T135": false,
	"T136": false, "T137": true, "T138": false, "T139": true, "T144": true,
	"T145": true, "T146": true, "T147": true, "T148": true, "T149": true,
	"T160": true, "T162": false, "T163": true, "T164": true, "T166": true,
	"T167": true, "T168": false, "T169": true, "T170": true, "T171": false,
	"T172": true, "T173": false, "T175": true, "T176": false, "T177": false,
	"T178": true, "T179": true, "T180": true, "T181": true, "T182": true,
	"T183": true, "T184": true, "T185": false, "T187": true, "T189": true,
	"T190": true, "T191": true, "T192": true,
}

var responseEncrypt = map[string]bool{
	"T101": false, "T102": false, "T103": true, "T104": false, "T105": false,
	"T106": true, "T107": true, "T108": true, "T109": true, "T110": true,
	"T111": true, "T112": true, "T113": false, "T114": false, "T115": true,
	"T116": true, "T117": true, "T118": true, "T119": true, "T120": false,
	"T121": true, "T122": true, "T123": false, "T124": false, "T125": false,
	"T126": true, "T127": true, "T128": true, "T129": true, "T130": true,
	"T131": true, "T132": false, "T133": true, "T134": true, "T135": true,
	"T136": false, "T137": true, "T138": true, "T139": true, "T144": true,
	"T145": true, "T146": true, "T147": true, "T148": true, "T149": true,
	"T160": true, "T162": true, "T163": false, "T164": false, "T166": false,
	"T167": true, "T168": true, "T169": true, "T170": true, "T171": true,
	"T172": false, "T173": true, "T175": false, "T176": false, "T177": false,
	"T178": false, "T179": true, "T180": true, "T181": false, "T182": true,
	"T183": true, "T184": true, "T185": false, "T187": true, "T189": false,
	"T190": false, "T191": true, "T192": true,
}
