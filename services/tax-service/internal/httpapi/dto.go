package httpapi

type taxCodeReq struct {
	Code        string `json:"code"`
	Rate        string `json:"rate"`
	TaxType     string `json:"taxType"`
	GLAccountID string `json:"glAccountId"`
}

type taxCodeDTO struct {
	ID          string `json:"id"`
	Code        string `json:"code,omitempty"`
	Rate        string `json:"rate,omitempty"`
	TaxType     string `json:"taxType,omitempty"`
	GLAccountID string `json:"glAccountId,omitempty"`
	RowVersion  int32  `json:"rowVersion"`
}

type taxInvoiceReq struct {
	SourceDocumentRef string `json:"sourceDocumentRef"`
	TaxCodeID         string `json:"taxCodeId"`
	BaseAmount        string `json:"baseAmount"`
	TaxAmount         string `json:"taxAmount"`
	EfakturNo         string `json:"efakturNo"`
}

type reportReq struct {
	EfakturNo string `json:"efakturNo"`
	NTTE      string `json:"ntte,omitempty"`
}

type taxInvoiceDTO struct {
	ID                string `json:"id"`
	TaxCodeID         string `json:"taxCodeId,omitempty"`
	SourceDocumentRef string `json:"sourceDocumentRef,omitempty"`
	BaseAmount        string `json:"baseAmount,omitempty"`
	TaxAmount         string `json:"taxAmount,omitempty"`
	EfakturNo         string `json:"efakturNo,omitempty"`
	EfakturStatus     string `json:"efakturStatus,omitempty"`
	RowVersion        int32  `json:"rowVersion"`
}

type withholdingCalcReq struct {
	TaxType     string `json:"taxType"`            // PPH21, PPH23, PPH26, PPH4_2
	Category    string `json:"category,omitempty"` // e.g. SERVICES, DIVIDEND, RENT, CONSTRUCTION, UMKM
	GrossAmount string `json:"grossAmount"`
	HasNPWP     *bool  `json:"hasNpwp,omitempty"`    // default true; false triggers statutory non-NPWP surcharge
	CustomRate  string `json:"customRate,omitempty"` // optional percentage override (e.g. "2.00")
}
