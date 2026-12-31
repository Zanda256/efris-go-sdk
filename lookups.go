package efris

import (
	"context"
	"errors"
	"strings"
)

// LookupService reads taxpayer registration data.
type LookupService struct {
	client *Client
}

// TaxpayerQuery identifies a taxpayer by TIN, NIN/BRN, or both. At least one
// identifier is required.
type TaxpayerQuery struct {
	TIN    string `json:"tin"`
	NINBRN string `json:"ninBrn"`
}

// Taxpayer is the T119 lookup result for one TIN or NIN/BRN.
type Taxpayer struct {
	TIN            string `json:"tin"`
	NINBRN         string `json:"ninBrn"`
	LegalName      string `json:"legalName"`
	BusinessName   string `json:"businessName"`
	ContactNumber  string `json:"contactNumber"`
	ContactEmail   string `json:"contactEmail"`
	Address        string `json:"address"`
	TaxpayerType   string `json:"taxpayerType"`
	TaxpayerStatus string `json:"taxpayerStatus"`
	GovernmentTIN  string `json:"governmentTIN"`
}

type taxpayerLookupResponse struct {
	Taxpayer Taxpayer `json:"taxpayer"`
}

// Taxpayer calls T119 and returns the taxpayer registered to the given TIN or
// NIN/BRN. Request and response content are AES-encrypted. Use it to validate
// a buyer TIN before a later invoice upload.
func (l *LookupService) Taxpayer(ctx context.Context, q TaxpayerQuery) (*Taxpayer, error) {
	q.TIN = strings.TrimSpace(q.TIN)
	q.NINBRN = strings.TrimSpace(q.NINBRN)
	if q.TIN == "" && q.NINBRN == "" {
		return nil, errors.New("efris: TIN or NIN/BRN is required")
	}
	raw, err := l.client.Call(ctx, "T119", q)
	if err != nil {
		return nil, err
	}
	var out taxpayerLookupResponse
	if err := decodeJSON("T119", raw, &out); err != nil {
		return nil, err
	}
	l.client.debug("taxpayer lookup", "interface", "T119", "tin", out.Taxpayer.TIN)
	return &out.Taxpayer, nil
}
