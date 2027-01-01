package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/ar-service/internal/ardb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func arMustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func (s *Server) listCreditAccounts(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "ar:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var customerID *uuid.UUID
	if v := strings.TrimSpace(r.URL.Query().Get("customerId")); v != "" {
		id, err := httpx.ParseUUIDParam("customerId", v)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		customerID = &id
	}
	var status *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		status = &v
	}
	items, total, err := s.repo.ListCreditAccountsWithCount(r.Context(), scope, customerID, status, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: items,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getCreditAccount(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "ar:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	dto, err := s.repo.GetCreditAccount(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func (s *Server) createCreditAccount(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "ar:write")
	if !ok {
		return
	}
	var req struct {
		CustomerID        string `json:"customerId"`
		CreditControlArea string `json:"creditControlArea"`
		CreditLimit       string `json:"creditLimit"`
		CurrencyCode      string `json:"currencyCode"`
		RiskCategory      string `json:"riskCategory"`
	}
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	customerID, err := httpx.ParseUUIDParam("customerId", req.CustomerID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	area := strings.TrimSpace(req.CreditControlArea)
	if area == "" {
		area = "DEFAULT"
	}
	limitNum, err := platform.ParseNumeric(req.CreditLimit)
	if err != nil || platform.NumericToRat(limitNum).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("creditLimit harus >= 0"))
		return
	}
	curr := strings.ToUpper(strings.TrimSpace(req.CurrencyCode))
	if curr == "" {
		curr = "IDR"
	}
	if len(curr) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("currencyCode harus 3 huruf"))
		return
	}
	risk := strings.TrimSpace(req.RiskCategory)
	if risk == "" {
		risk = "Low"
	}
	if risk != "Low" && risk != "Medium" && risk != "High" {
		httpx.WriteError(w, r, httpx.BadRequest("riskCategory harus Low, Medium, atau High"))
		return
	}
	dto, err := s.repo.CreateCreditAccountAndEmit(r.Context(), scope, ardb.CreateCreditAccountParams{
		OrganizationID: scope[0], CustomerID: customerID, CreditControlArea: area,
		CreditLimit: limitNum, CurrencyCode: curr, RiskCategory: risk, CreatedBy: user,
	}, ardb.InsertOutboxParams{
		AggregateType: "CreditAccount", EventType: "ar.credit_account.created",
		Payload: arMustJSON(map[string]any{
			"customerId": customerID.String(), "creditControlArea": area,
			"creditLimit": platform.FormatNumeric(limitNum, 4), "currencyCode": curr,
		}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "credit account pelanggan sudah ada untuk area ini"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, dto.RowVersion, dto)
}

func (s *Server) updateCreditAccount(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "ar:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rv, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		CreditLimit  string `json:"creditLimit"`
		RiskCategory string `json:"riskCategory"`
		Status       string `json:"status"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	limitNum, err := platform.ParseNumeric(req.CreditLimit)
	if err != nil || platform.NumericToRat(limitNum).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("creditLimit harus >= 0"))
		return
	}
	risk := strings.TrimSpace(req.RiskCategory)
	if risk != "Low" && risk != "Medium" && risk != "High" {
		httpx.WriteError(w, r, httpx.BadRequest("riskCategory harus Low, Medium, atau High"))
		return
	}
	status := strings.TrimSpace(req.Status)
	if status != "Active" && status != "Blocked" {
		httpx.WriteError(w, r, httpx.BadRequest("status harus Active atau Blocked"))
		return
	}
	dto, err := s.repo.UpdateCreditAccountAndEmit(r.Context(), scope, ardb.UpdateCreditAccountParams{
		CreditLimit: limitNum, RiskCategory: risk, Status: status, UpdatedBy: &user,
		ID: id, RowVersion: rv,
	}, ardb.InsertOutboxParams{
		AggregateType: "CreditAccount", EventType: "ar.credit_account.updated",
		Payload: arMustJSON(map[string]any{
			"id": id.String(), "creditLimit": platform.FormatNumeric(limitNum, 4),
			"riskCategory": risk, "status": status,
		}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func (s *Server) getCreditExposure(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "ar:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	dto, err := s.repo.GetCreditExposure(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, dto)
}

func (s *Server) listCreditBlockedDocuments(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "ar:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var customerID *uuid.UUID
	if v := strings.TrimSpace(r.URL.Query().Get("customerId")); v != "" {
		id, err := httpx.ParseUUIDParam("customerId", v)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		customerID = &id
	}
	var status *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		status = &v
	}
	items, total, err := s.repo.ListCreditBlockedDocumentsWithCount(r.Context(), scope, status, customerID, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: items,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getCreditBlockedDocument(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "ar:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	dto, err := s.repo.GetCreditBlockedDocument(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func (s *Server) createCreditBlockedDocument(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "ar:write")
	if !ok {
		return
	}
	var req struct {
		CustomerID        string `json:"customerId"`
		CreditControlArea string `json:"creditControlArea"`
		SourceService     string `json:"sourceService"`
		DocumentType      string `json:"documentType"`
		DocumentID        string `json:"documentId"`
		DocumentNo        string `json:"documentNo"`
		ExposureAmount    string `json:"exposureAmount"`
		CurrencyCode      string `json:"currencyCode"`
		BlockReason       string `json:"blockReason"`
	}
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	customerID, err := httpx.ParseUUIDParam("customerId", req.CustomerID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	docID, err := httpx.ParseUUIDParam("documentId", req.DocumentID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	docNo := strings.TrimSpace(req.DocumentNo)
	if docNo == "" {
		httpx.WriteError(w, r, httpx.BadRequest("documentNo wajib diisi"))
		return
	}
	docType := strings.TrimSpace(req.DocumentType)
	if docType != "SalesOrder" && docType != "Delivery" {
		httpx.WriteError(w, r, httpx.BadRequest("documentType harus SalesOrder atau Delivery"))
		return
	}
	expNum, err := platform.ParseNumeric(req.ExposureAmount)
	if err != nil || platform.NumericToRat(expNum).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("exposureAmount harus >= 0"))
		return
	}
	area := strings.TrimSpace(req.CreditControlArea)
	if area == "" {
		area = "DEFAULT"
	}
	src := strings.TrimSpace(req.SourceService)
	if src == "" {
		src = "sales-service"
	}
	curr := strings.ToUpper(strings.TrimSpace(req.CurrencyCode))
	if curr == "" {
		curr = "IDR"
	}
	if len(curr) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("currencyCode harus 3 huruf"))
		return
	}
	dto, err := s.repo.CreateCreditBlockedDocumentAndEmit(r.Context(), scope, ardb.CreateCreditBlockedDocumentParams{
		OrganizationID: scope[0], CreditControlArea: area, CustomerID: customerID,
		SourceService: src, DocumentType: docType, DocumentID: docID, DocumentNo: docNo,
		ExposureAmount: expNum, CurrencyCode: curr, BlockReason: strings.TrimSpace(req.BlockReason),
		CreatedBy: user,
	}, ardb.InsertOutboxParams{
		AggregateType: "CreditBlockedDocument", EventType: "ar.credit_document.blocked",
		Payload: arMustJSON(map[string]any{
			"customerId": customerID.String(), "documentType": docType,
			"documentId": docID.String(), "documentNo": docNo,
			"exposureAmount": platform.FormatNumeric(expNum, 4),
		}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "dokumen sudah tercatat sebagai blocked document"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, dto.RowVersion, dto)
}

func (s *Server) releaseCreditBlockedDocument(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "credit:release")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rv, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	dto, err := s.repo.ReleaseCreditBlockedDocumentAndEmit(r.Context(), scope, id, rv, user, ardb.InsertOutboxParams{
		AggregateType: "CreditBlockedDocument", EventType: "ar.credit_document.released",
		Payload:        arMustJSON(map[string]any{"id": id.String(), "releasedBy": user.String()}),
		OrganizationID: scope[0], CorrelationID: httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}
