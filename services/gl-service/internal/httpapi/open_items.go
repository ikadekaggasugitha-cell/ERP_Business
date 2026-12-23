package httpapi

import (
	"math/big"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type clearReq struct {
	ClearingDate    string `json:"clearingDate"`
	Amount          string `json:"amount,omitempty"`
	OffsetAccountID string `json:"offsetAccountId"`
	Description     string `json:"description,omitempty"`
}

type openItemDTO struct {
	ID                        string  `json:"id"`
	OrganizationID            string  `json:"organizationId"`
	AccountID                 string  `json:"accountId"`
	SourceModule              string  `json:"sourceModule"`
	SourceDocumentID          *string `json:"sourceDocumentId,omitempty"`
	SourceDocumentRef         string  `json:"sourceDocumentRef"`
	Side                      string  `json:"side"`
	JournalEntryID            *string `json:"journalEntryId,omitempty"`
	LineNo                    *int32  `json:"lineNo,omitempty"`
	CurrencyCode              string  `json:"currencyCode"`
	ExchangeRate              string  `json:"exchangeRate"`
	OriginalAmount            string  `json:"originalAmount"`
	RemainingAmount           string  `json:"remainingAmount"`
	OriginalFunctionalAmount  string  `json:"originalFunctionalAmount"`
	RemainingFunctionalAmount string  `json:"remainingFunctionalAmount"`
	BusinessPartnerID         *string `json:"businessPartnerId,omitempty"`
	DueDate                   *string `json:"dueDate,omitempty"`
	Status                    string  `json:"status"`
	RowVersion                int32   `json:"rowVersion"`
}

type grIrClearingDTO struct {
	ID              string  `json:"id"`
	OrganizationID  string  `json:"organizationId"`
	GoodsReceiptID  *string `json:"goodsReceiptId,omitempty"`
	GoodsReceiptRef string  `json:"goodsReceiptRef"`
	PoRef           *string `json:"poRef,omitempty"`
	VendorID        *string `json:"vendorId,omitempty"`
	CurrencyCode    string  `json:"currencyCode"`
	ExchangeRate    string  `json:"exchangeRate"`
	ReceiptAmount   string  `json:"receiptAmount"`
	ClearedAmount   string  `json:"clearedAmount"`
	RemainingAmount string  `json:"remainingAmount"`
	ReceiptDate     string  `json:"receiptDate"`
	JournalEntryID  *string `json:"journalEntryId,omitempty"`
	Status          string  `json:"status"`
	RowVersion      int32   `json:"rowVersion"`
}

type clearingDocumentDTO struct {
	ID                string  `json:"id"`
	OrganizationID    string  `json:"organizationId"`
	OpenItemID        string  `json:"openItemId"`
	GrIrClearingID    *string `json:"grIrClearingId,omitempty"`
	ClearingType      string  `json:"clearingType"`
	ClearingDate      string  `json:"clearingDate"`
	SourceDocumentRef *string `json:"sourceDocumentRef,omitempty"`
	JournalEntryID    *string `json:"journalEntryId,omitempty"`
	FxJournalEntryID  *string `json:"fxJournalEntryId,omitempty"`
	ClearingAmount    string  `json:"clearingAmount"`
	DiscountAmount    string  `json:"discountAmount"`
	FunctionalAmount  string  `json:"functionalAmount"`
	RemainingAmount   string  `json:"remainingAmount"`
	FxGainLossAmount  string  `json:"fxGainLossAmount"`
	RowVersion        int32   `json:"rowVersion"`
}

type clearingResultDTO struct {
	OpenItem         openItemDTO         `json:"openItem"`
	GrIrClearing     *grIrClearingDTO    `json:"grIrClearing,omitempty"`
	ClearingDocument clearingDocumentDTO `json:"clearingDocument"`
	JournalEntryID   string              `json:"journalEntryId"`
	JournalNo        string              `json:"journalNo"`
	RowVersion       int32               `json:"rowVersion"`
}

func uuidPtrString(id *uuid.UUID) *string {
	if id == nil {
		return nil
	}
	s := id.String()
	return &s
}

func openItemDTOFromModel(m gldb.GlOpenItem) openItemDTO {
	return openItemDTO{
		ID:                        m.ID.String(),
		OrganizationID:            m.OrganizationID.String(),
		AccountID:                 m.AccountID.String(),
		SourceModule:              m.SourceModule,
		SourceDocumentID:          uuidPtrString(m.SourceDocumentID),
		SourceDocumentRef:         m.SourceDocumentRef,
		Side:                      m.Side,
		JournalEntryID:            uuidPtrString(m.JournalEntryID),
		LineNo:                    m.LineNo,
		CurrencyCode:              m.CurrencyCode,
		ExchangeRate:              formatExchangeRate(m.ExchangeRate),
		OriginalAmount:            platform.FormatNumeric(m.OriginalAmount, 4),
		RemainingAmount:           platform.FormatNumeric(m.RemainingAmount, 4),
		OriginalFunctionalAmount:  platform.FormatNumeric(m.OriginalFunctionalAmount, 4),
		RemainingFunctionalAmount: platform.FormatNumeric(m.RemainingFunctionalAmount, 4),
		BusinessPartnerID:         uuidPtrString(m.BusinessPartnerID),
		DueDate:                   platform.FormatOptionalDate(m.DueDate),
		Status:                    m.Status,
		RowVersion:                m.RowVersion,
	}
}

func grIrClearingDTOFromModel(m gldb.GlGrIrClearing) grIrClearingDTO {
	return grIrClearingDTO{
		ID:              m.ID.String(),
		OrganizationID:  m.OrganizationID.String(),
		GoodsReceiptID:  uuidPtrString(m.GoodsReceiptID),
		GoodsReceiptRef: m.GoodsReceiptRef,
		PoRef:           m.PoRef,
		VendorID:        uuidPtrString(m.VendorID),
		CurrencyCode:    m.CurrencyCode,
		ExchangeRate:    formatExchangeRate(m.ExchangeRate),
		ReceiptAmount:   platform.FormatNumeric(m.ReceiptAmount, 4),
		ClearedAmount:   platform.FormatNumeric(m.ClearedAmount, 4),
		RemainingAmount: platform.FormatNumeric(m.RemainingAmount, 4),
		ReceiptDate:     platform.FormatDate(m.ReceiptDate),
		JournalEntryID:  uuidPtrString(m.JournalEntryID),
		Status:          m.Status,
		RowVersion:      m.RowVersion,
	}
}

func clearingDocumentDTOFromModel(m gldb.GlClearingDocument) clearingDocumentDTO {
	return clearingDocumentDTO{
		ID:                m.ID.String(),
		OrganizationID:    m.OrganizationID.String(),
		OpenItemID:        m.OpenItemID.String(),
		GrIrClearingID:    uuidPtrString(m.GrIrClearingID),
		ClearingType:      m.ClearingType,
		ClearingDate:      platform.FormatDate(m.ClearingDate),
		SourceDocumentRef: m.SourceDocumentRef,
		JournalEntryID:    uuidPtrString(m.JournalEntryID),
		FxJournalEntryID:  uuidPtrString(m.FxJournalEntryID),
		ClearingAmount:    platform.FormatNumeric(m.ClearingAmount, 4),
		DiscountAmount:    platform.FormatNumeric(m.DiscountAmount, 4),
		FunctionalAmount:  platform.FormatNumeric(m.FunctionalAmount, 4),
		RemainingAmount:   platform.FormatNumeric(m.RemainingAmount, 4),
		FxGainLossAmount:  platform.FormatNumeric(m.FxGainLossAmount, 4),
		RowVersion:        m.RowVersion,
	}
}

func clearingResultToDTO(res repository.ClearOpenItemResult, targetRowVersion int32) clearingResultDTO {
	out := clearingResultDTO{
		OpenItem:         openItemDTOFromModel(res.OpenItem),
		ClearingDocument: clearingDocumentDTOFromModel(res.ClearingDocument),
		JournalEntryID:   res.JournalEntry.ID.String(),
		JournalNo:        res.JournalEntry.JournalNo,
		RowVersion:       targetRowVersion,
	}
	if res.GrIrClearing != nil {
		gr := grIrClearingDTOFromModel(*res.GrIrClearing)
		out.GrIrClearing = &gr
	}
	return out
}

func requireClearingWrite(w http.ResponseWriter, r *http.Request) ([]uuid.UUID, uuid.UUID, bool) {
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	user, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return nil, uuid.Nil, false
	}
	if !httpx.HasPermission(r.Context(), "gl.create") && !httpx.HasPermission(r.Context(), "gl:write") {
		httpx.WriteError(w, r, httpx.Forbidden("izin gl.create atau gl:write dibutuhkan"))
		return nil, uuid.Nil, false
	}
	return scope, user, true
}

func optionalQueryString(r *http.Request, key string) *string {
	v := strings.TrimSpace(r.URL.Query().Get(key))
	if v == "" {
		return nil
	}
	return &v
}

func optionalQueryUUID(r *http.Request, field string) (*uuid.UUID, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(field))
	if raw == "" {
		return nil, nil
	}
	id, err := httpx.ParseUUIDParam(field, raw)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func parseClearReq(req clearReq) (pgtype.Date, *big.Rat, uuid.UUID, string, error) {
	clearingDate, err := platform.ParseDate(req.ClearingDate)
	if err != nil {
		return pgtype.Date{}, nil, uuid.Nil, "", httpx.BadRequest("clearingDate harus YYYY-MM-DD")
	}
	offsetID, err := httpx.ParseUUIDParam("offsetAccountId", req.OffsetAccountID)
	if err != nil {
		return pgtype.Date{}, nil, uuid.Nil, "", err
	}
	if offsetID == uuid.Nil {
		return pgtype.Date{}, nil, uuid.Nil, "", httpx.BadRequest("offsetAccountId tidak valid")
	}
	var amount *big.Rat
	if raw := strings.TrimSpace(req.Amount); raw != "" {
		num, err := platform.ParseNumeric(raw)
		if err != nil {
			return pgtype.Date{}, nil, uuid.Nil, "", httpx.BadRequest("amount harus angka desimal valid")
		}
		amount = platform.NumericToRat(num)
		if amount.Sign() <= 0 {
			return pgtype.Date{}, nil, uuid.Nil, "", httpx.BadRequest("amount harus > 0")
		}
	}
	return clearingDate, amount, offsetID, strings.TrimSpace(req.Description), nil
}

func (s *Server) listOpenItems(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "gl.read")
	if !ok {
		return
	}
	accountID, err := optionalQueryUUID(r, "accountId")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListOpenItems(r.Context(), scope, gldb.ListOpenItemsParams{
		Limit:             limit,
		Offset:            offset,
		AccountID:         accountID,
		Status:            optionalQueryString(r, "status"),
		SourceModule:      optionalQueryString(r, "sourceModule"),
		SourceDocumentRef: optionalQueryString(r, "sourceDocumentRef"),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]openItemDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, openItemDTOFromModel(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) clearOpenItem(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireClearingWrite(w, r)
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req clearReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	clearingDate, amount, offsetID, desc, err := parseClearReq(req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := s.repo.ClearOpenItem(r.Context(), scope, repository.ClearOpenItemParams{
		OrganizationID:  scope[0],
		OpenItemID:      id,
		RowVersion:      rowVer,
		OffsetAccountID: offsetID,
		Amount:          amount,
		ClearingDate:    clearingDate,
		Description:     desc,
		CorrelationID:   httpx.CorrelationUUID(r),
		Actor:           user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, res.OpenItem.RowVersion,
		clearingResultToDTO(res, res.OpenItem.RowVersion))
}

func (s *Server) listGRIRClearings(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "gl.read")
	if !ok {
		return
	}
	vendorID, err := optionalQueryUUID(r, "vendorId")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListGRIRClearings(r.Context(), scope, gldb.ListGRIRClearingsParams{
		Limit:    limit,
		Offset:   offset,
		Status:   optionalQueryString(r, "status"),
		VendorID: vendorID,
		GrRef:    optionalQueryString(r, "grRef"),
		PoRef:    optionalQueryString(r, "poRef"),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]grIrClearingDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, grIrClearingDTOFromModel(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) clearGRIRClearing(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := requireClearingWrite(w, r)
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req clearReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	clearingDate, amount, offsetID, desc, err := parseClearReq(req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := s.repo.ClearGRIRClearing(r.Context(), scope, repository.ClearGRIRClearingParams{
		OrganizationID:  scope[0],
		GrIrClearingID:  id,
		RowVersion:      rowVer,
		OffsetAccountID: offsetID,
		Amount:          amount,
		ClearingDate:    clearingDate,
		Description:     desc,
		CorrelationID:   httpx.CorrelationUUID(r),
		Actor:           user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	targetVer := res.OpenItem.RowVersion
	if res.GrIrClearing != nil {
		targetVer = res.GrIrClearing.RowVersion
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, targetVer,
		clearingResultToDTO(res, targetVer))
}
