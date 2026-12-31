package efris

import "context"

// DictionaryService reads URA system dictionaries.
type DictionaryService struct {
	client *Client
}

// Dictionary is the T115 system dictionary: currencies, units, payment modes,
// and the other code lists later invoice and goods calls must match.
type Dictionary struct {
	CreditNoteMaximumInvoicingDays DictionaryParam  `json:"creditNoteMaximumInvoicingDays"`
	CreditNoteValuePercentLimit    DictionaryParam  `json:"creditNoteValuePercentLimit"`
	CurrencyType                   []DictionaryItem `json:"currencyType"`
	RateUnit                       []DictionaryItem `json:"rateUnit"`
	PayWay                         []DictionaryItem `json:"payWay"`
	CountryCode                    []DictionaryItem `json:"countryCode"`
	DeliveryTerms                  []DictionaryItem `json:"deliveryTerms"`
	Sector                         []Sector         `json:"sector"`
	Format                         DictionaryFormat `json:"format"`
	CustomsPackUnitList            []CustomsUnit    `json:"customsPackUnitList"`
	CustomsPieceUnitList           []CustomsUnit    `json:"customsPieceUnitList"`
}

// DictionaryParam is a named system parameter such as a credit-note day limit.
type DictionaryParam struct {
	Value string `json:"value"`
	Name  string `json:"name"`
}

// DictionaryItem is one code and display name from a T115 list.
type DictionaryItem struct {
	Value       string `json:"value"`
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

// Sector is one T115 sector entry.
type Sector struct {
	Code         string `json:"code"`
	Name         string `json:"name"`
	ParentClass  string `json:"parentClass"`
	RequiredFill string `json:"requiredFill"`
}

// DictionaryFormat is the date and time format URA expects.
type DictionaryFormat struct {
	DateFormat string `json:"dateFormat"`
	TimeFormat string `json:"timeFormat"`
}

// CustomsUnit is a customs pack or piece unit and its validity window.
type CustomsUnit struct {
	Value           string `json:"value"`
	Name            string `json:"name"`
	ValidPeriodFrom string `json:"validPeriodFrom"`
	PeriodTo        string `json:"periodTo"`
}

// Get calls T115 and returns the current system dictionary. The request is
// unencrypted. The response is decrypted with the T104 AES key, and gzip is
// applied when URA sets zipCode. Compare Login.DictionaryVersion with a local
// copy before calling; URA says an unchanged version does not need a refresh.
func (d *DictionaryService) Get(ctx context.Context) (*Dictionary, error) {
	raw, err := d.client.Call(ctx, "T115", nil)
	if err != nil {
		return nil, err
	}
	var out Dictionary
	if err := decodeJSON("T115", raw, &out); err != nil {
		return nil, err
	}
	d.client.debug("dictionary", "interface", "T115", "currencies", len(out.CurrencyType))
	return &out, nil
}
