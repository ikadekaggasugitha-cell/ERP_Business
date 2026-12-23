package httpapi

type lineReq struct {
	LineNo      int32  `json:"lineNo"`
	AccountID   string `json:"accountId"`
	ItemID      string `json:"itemId,omitempty"`
	Quantity    string `json:"quantity,omitempty"`
	UnitPrice   string `json:"unitPrice,omitempty"`
	Amount      string `json:"amount"`
	Description string `json:"description"`
}

type createReq struct {
	InvoiceNo        string    `json:"invoiceNo"`
	VendorID         string    `json:"vendorId"`
	InvoiceDate      string    `json:"invoiceDate"`
	DueDate          string    `json:"dueDate"`
	CurrencyCode     string    `json:"currencyCode"`
	ExchangeRate     string    `json:"exchangeRate,omitempty"`
	TotalAmount      string    `json:"totalAmount"`
	GoodsReceiptRef  string    `json:"goodsReceiptRef,omitempty"`
	PurchaseOrderRef string    `json:"purchaseOrderRef,omitempty"`
	Lines            []lineReq `json:"lines"`
}

type updateReq struct {
	VendorID        string    `json:"vendorId"`
	DueDate         string    `json:"dueDate"`
	CurrencyCode    string    `json:"currencyCode"`
	ExchangeRate    string    `json:"exchangeRate,omitempty"`
	TotalAmount     string    `json:"totalAmount"`
	GoodsReceiptRef string    `json:"goodsReceiptRef,omitempty"`
	Lines           []lineReq `json:"lines"`
}

type debitNoteReq struct {
	DebitNoteNo string `json:"debitNoteNo,omitempty"`
	Amount      string `json:"amount"`
	Reason      string `json:"reason"`
}

type lineDTO struct {
	ID          string  `json:"id"`
	LineNo      int32   `json:"lineNo"`
	AccountID   string  `json:"accountId"`
	Amount      string  `json:"amount"`
	Description *string `json:"description,omitempty"`
}

type invoiceDTO struct {
	ID                string    `json:"id"`
	InvoiceNo         string    `json:"invoiceNo,omitempty"`
	VendorID          string    `json:"vendorId,omitempty"`
	InvoiceDate       string    `json:"invoiceDate"`
	DueDate           string    `json:"dueDate,omitempty"`
	CurrencyCode      string    `json:"currencyCode,omitempty"`
	ExchangeRate      string    `json:"exchangeRate,omitempty"`
	TotalAmount       string    `json:"totalAmount,omitempty"`
	OutstandingAmount string    `json:"outstandingAmount,omitempty"`
	GoodsReceiptRef   *string   `json:"goodsReceiptRef,omitempty"`
	PurchaseOrderRef  *string   `json:"purchaseOrderRef,omitempty"`
	GlJournalRef      *string   `json:"glJournalRef,omitempty"`
	Status            string    `json:"status"`
	RowVersion        int32     `json:"rowVersion"`
	Lines             []lineDTO `json:"lines,omitempty"`
}
