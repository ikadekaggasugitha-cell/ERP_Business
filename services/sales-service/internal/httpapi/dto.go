package httpapi

import (
	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type soLineReq struct {
	LineNo         int32  `json:"lineNo"`
	ItemID         string `json:"itemId"`
	OrderQty       string `json:"orderQty"`
	UnitPrice      string `json:"unitPrice"`
	DiscountAmount string `json:"discountAmount,omitempty"`
	TaxAmount      string `json:"taxAmount,omitempty"`
	NetAmount      string `json:"netAmount,omitempty"`
}

type soMutationReq struct {
	SoNo         string      `json:"soNo"`
	CustomerID   string      `json:"customerId"`
	OrderDate    string      `json:"orderDate"`
	CurrencyCode string      `json:"currencyCode"`
	TotalAmount  string      `json:"totalAmount"`
	Lines        []soLineReq `json:"lines"`
}

type soLineResp struct {
	ID             string `json:"id"`
	LineNo         int32  `json:"lineNo"`
	ItemID         string `json:"itemId"`
	OrderQty       string `json:"orderQty"`
	UnitPrice      string `json:"unitPrice"`
	DiscountAmount string `json:"discountAmount,omitempty"`
	TaxAmount      string `json:"taxAmount,omitempty"`
	NetAmount      string `json:"netAmount,omitempty"`
	DeliveredQty   string `json:"deliveredQty"`
	RowVersion     int32  `json:"rowVersion"`
}

type soDetailResp struct {
	ID                string       `json:"id"`
	OrganizationID    string       `json:"organizationId"`
	SoNo              string       `json:"soNo"`
	CustomerID        string       `json:"customerId"`
	OrderDate         string       `json:"orderDate"`
	CurrencyCode      string       `json:"currencyCode"`
	TotalAmount       string       `json:"totalAmount"`
	Status            string       `json:"status"`
	CreditCheckStatus string       `json:"creditCheckStatus"`
	QuotationID       string       `json:"quotationId,omitempty"`
	CorrelationID     string       `json:"correlationId"`
	RowVersion        int32        `json:"rowVersion"`
	Lines             []soLineResp `json:"lines"`
}

func toSalesOrderResp(d repository.SalesOrderDetail) soDetailResp {
	lines := make([]soLineResp, 0, len(d.Lines))
	for _, l := range d.Lines {
		lines = append(lines, soLineResp{
			ID:             l.ID.String(),
			LineNo:         l.LineNo,
			ItemID:         l.ItemID.String(),
			OrderQty:       platform.FormatNumeric(l.OrderQty, 4),
			UnitPrice:      platform.FormatNumeric(l.UnitPrice, 4),
			DiscountAmount: platform.FormatNumeric(l.DiscountAmount, 4),
			TaxAmount:      platform.FormatNumeric(l.TaxAmount, 4),
			NetAmount:      platform.FormatNumeric(l.NetAmount, 4),
			DeliveredQty:   platform.FormatNumeric(l.DeliveredQty, 4),
			RowVersion:     l.RowVersion,
		})
	}
	var qIDStr string
	if d.Header.QuotationID != nil {
		qIDStr = d.Header.QuotationID.String()
	}
	return soDetailResp{
		ID:                d.Header.ID.String(),
		OrganizationID:    d.Header.OrganizationID.String(),
		SoNo:              d.Header.SoNo,
		CustomerID:        d.Header.CustomerID.String(),
		OrderDate:         platform.FormatDate(d.Header.OrderDate),
		CurrencyCode:      d.Header.CurrencyCode,
		TotalAmount:       platform.FormatNumeric(d.Header.TotalAmount, 4),
		Status:            d.Header.Status,
		CreditCheckStatus: d.Header.CreditCheckStatus,
		QuotationID:       qIDStr,
		CorrelationID:     d.Header.CorrelationID.String(),
		RowVersion:        d.Header.RowVersion,
		Lines:             lines,
	}
}

type deliveryLineResp struct {
	ID           string `json:"id"`
	SoLineID     string `json:"soLineId"`
	LineNo       int32  `json:"lineNo"`
	ItemID       string `json:"itemId"`
	DeliveredQty string `json:"deliveredQty"`
	RowVersion   int32  `json:"rowVersion"`
}

type deliveryResp struct {
	ID             string             `json:"id"`
	OrganizationID string             `json:"organizationId"`
	DeliveryNo     string             `json:"deliveryNo"`
	SalesOrderID   string             `json:"salesOrderId"`
	WarehouseID    string             `json:"warehouseId"`
	DeliveryDate   string             `json:"deliveryDate"`
	Status         string             `json:"status"`
	CorrelationID  string             `json:"correlationId"`
	RowVersion     int32              `json:"rowVersion"`
	Lines          []deliveryLineResp `json:"lines"`
}

func toDeliveryResp(d repository.DeliveryDetail) deliveryResp {
	lines := make([]deliveryLineResp, 0, len(d.Lines))
	for _, l := range d.Lines {
		lines = append(lines, deliveryLineResp{
			ID:           l.ID.String(),
			SoLineID:     l.SoLineID.String(),
			LineNo:       l.LineNo,
			ItemID:       l.ItemID.String(),
			DeliveredQty: platform.FormatNumeric(l.DeliveredQty, 4),
			RowVersion:   l.RowVersion,
		})
	}
	return deliveryResp{
		ID:             d.Header.ID.String(),
		OrganizationID: d.Header.OrganizationID.String(),
		DeliveryNo:     d.Header.DeliveryNo,
		SalesOrderID:   d.Header.SalesOrderID.String(),
		WarehouseID:    d.Header.WarehouseID.String(),
		DeliveryDate:   platform.FormatDate(d.Header.DeliveryDate),
		Status:         d.Header.Status,
		CorrelationID:  d.Header.CorrelationID.String(),
		RowVersion:     d.Header.RowVersion,
		Lines:          lines,
	}
}
