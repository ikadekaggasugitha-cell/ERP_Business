package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

type cashForecastLineDTO struct {
	ID             uuid.UUID `json:"id"`
	OrganizationID uuid.UUID `json:"organizationId"`
	SourceType     string    `json:"sourceType"`
	SourceRef      string    `json:"sourceRef"`
	Direction      string    `json:"direction"`
	Amount         string    `json:"amount"`
	CurrencyCode   string    `json:"currencyCode"`
	ExpectedDate   string    `json:"expectedDate"`
	Status         string    `json:"status"`
	Description    *string   `json:"description,omitempty"`
	RowVersion     int32     `json:"rowVersion"`
}

type cashForecastLineReq struct {
	SourceType   string  `json:"sourceType"`
	SourceRef    string  `json:"sourceRef"`
	Direction    string  `json:"direction"`
	Amount       string  `json:"amount"`
	CurrencyCode string  `json:"currencyCode"`
	ExpectedDate string  `json:"expectedDate"`
	Status       string  `json:"status"`
	Description  *string `json:"description"`
}

func treasuryMustJSON(v any) []byte {
	b, _ := json.Marshal(v)
	return b
}

func normalizeCurrency(raw string) (string, error) {
	c := strings.ToUpper(strings.TrimSpace(raw))
	if c == "" {
		return "IDR", nil
	}
	if len(c) != 3 {
		return "", httpx.BadRequest("currencyCode harus 3 huruf")
	}
	for _, ch := range c {
		if ch < 'A' || ch > 'Z' {
			return "", httpx.BadRequest("currencyCode harus 3 huruf")
		}
	}
	return c, nil
}

func validateCashForecastLineReq(req cashForecastLineReq, requireSource bool) (sourceType, sourceRef, direction, currency, status string, amount pgtype.Numeric, expectedDate pgtype.Date, err error) {
	if requireSource {
		sourceType = strings.ToUpper(strings.TrimSpace(req.SourceType))
		switch sourceType {
		case "PO", "SO", "AP", "AR", "PAYMENT", "LOAN", "OTHER":
		default:
			return "", "", "", "", "", amount, expectedDate, httpx.BadRequest("sourceType harus PO, SO, AP, AR, PAYMENT, LOAN, atau OTHER")
		}
		sourceRef = strings.TrimSpace(req.SourceRef)
		if sourceRef == "" || len(sourceRef) > 100 {
			return "", "", "", "", "", amount, expectedDate, httpx.BadRequest("sourceRef wajib diisi (maks 100 karakter)")
		}
	}
	direction = strings.TrimSpace(req.Direction)
	if direction != "Inflow" && direction != "Outflow" {
		return "", "", "", "", "", amount, expectedDate, httpx.BadRequest("direction harus Inflow atau Outflow")
	}
	amt, e := platform.ParseNumeric(req.Amount)
	if e != nil || platform.NumericToRat(amt).Sign() <= 0 {
		return "", "", "", "", "", amount, expectedDate, httpx.BadRequest("amount harus > 0")
	}
	currency, e = normalizeCurrency(req.CurrencyCode)
	if e != nil {
		return "", "", "", "", "", amount, expectedDate, e
	}
	expectedDate, e = platform.ParseDate(strings.TrimSpace(req.ExpectedDate))
	if e != nil {
		return "", "", "", "", "", amount, expectedDate, httpx.BadRequest("expectedDate harus YYYY-MM-DD")
	}
	status = strings.TrimSpace(req.Status)
	if status == "" {
		status = "Open"
	}
	if status != "Open" && status != "Settled" && status != "Cancelled" {
		return "", "", "", "", "", amount, expectedDate, httpx.BadRequest("status harus Open, Settled, atau Cancelled")
	}
	return sourceType, sourceRef, direction, currency, status, amt, expectedDate, nil
}

func (s *Server) createCashForecastLine(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
	if !ok {
		return
	}
	var req cashForecastLineReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	sourceType, sourceRef, direction, currency, status, amount, expectedDate, err := validateCashForecastLineReq(req, true)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.CreateCashForecastLineAndEmit(r.Context(), scope, treasurydb.CreateCashForecastLineParams{
		OrganizationID: scope[0],
		SourceType:     sourceType,
		SourceRef:      sourceRef,
		Direction:      direction,
		Amount:         amount,
		CurrencyCode:   currency,
		ExpectedDate:   expectedDate,
		Status:         status,
		Description:    req.Description,
		CreatedBy:      actor,
	}, treasurydb.InsertOutboxParams{
		AggregateType: "CashForecastLine",
		EventType:     "treasury.cash_forecast_line.created",
		Payload: treasuryMustJSON(map[string]any{
			"sourceType": sourceType, "sourceRef": sourceRef, "direction": direction,
			"amount": platform.FormatNumeric(amount, 4), "currencyCode": currency,
			"expectedDate": platform.FormatDate(expectedDate), "status": status,
		}),
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "sourceRef sudah terdaftar untuk sourceType ini"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, row.RowVersion, cashForecastLineDTO{
		ID: row.ID, OrganizationID: scope[0], SourceType: row.SourceType, SourceRef: row.SourceRef,
		Direction: row.Direction, Amount: platform.FormatNumeric(row.Amount, 4),
		CurrencyCode: row.CurrencyCode, ExpectedDate: platform.FormatDate(row.ExpectedDate),
		Status: row.Status, Description: row.Description, RowVersion: row.RowVersion,
	})
}

func (s *Server) listCashForecastLines(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "treasury:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var sourceType, status, direction *string
	if v := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("sourceType"))); v != "" && v != "ALL" {
		sourceType = &v
	}
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		status = &v
	}
	if v := strings.TrimSpace(r.URL.Query().Get("direction")); v != "" && v != "ALL" {
		direction = &v
	}
	rows, total, err := s.repo.ListCashForecastLinesWithCount(r.Context(), scope, treasurydb.ListCashForecastLinesParams{
		Limit: limit, Offset: offset, SourceType: sourceType, Status: status, Direction: direction,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]cashForecastLineDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, cashForecastLineDTO{
			ID: row.ID, OrganizationID: row.OrganizationID, SourceType: row.SourceType, SourceRef: row.SourceRef,
			Direction: row.Direction, Amount: platform.FormatNumeric(row.Amount, 4),
			CurrencyCode: row.CurrencyCode, ExpectedDate: platform.FormatDate(row.ExpectedDate),
			Status: row.Status, Description: row.Description, RowVersion: row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getCashForecastLine(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "treasury:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetCashForecastLine(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "cash forecast line tidak ditemukan"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, cashForecastLineDTO{
		ID: row.ID, OrganizationID: row.OrganizationID, SourceType: row.SourceType, SourceRef: row.SourceRef,
		Direction: row.Direction, Amount: platform.FormatNumeric(row.Amount, 4),
		CurrencyCode: row.CurrencyCode, ExpectedDate: platform.FormatDate(row.ExpectedDate),
		Status: row.Status, Description: row.Description, RowVersion: row.RowVersion,
	})
}

func (s *Server) updateCashForecastLine(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req cashForecastLineReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	_, _, direction, currency, status, amount, expectedDate, err := validateCashForecastLineReq(req, false)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	newVer, err := s.repo.UpdateCashForecastLineAndEmit(r.Context(), scope, treasurydb.UpdateCashForecastLineParams{
		Direction: direction, Amount: amount, CurrencyCode: currency, ExpectedDate: expectedDate,
		Status: status, Description: req.Description, UpdatedBy: &actor, ID: id, RowVersion: ver,
	}, treasurydb.InsertOutboxParams{
		AggregateType: "CashForecastLine",
		EventType:     "treasury.cash_forecast_line.updated",
		Payload: treasuryMustJSON(map[string]any{
			"id": id.String(), "direction": direction, "amount": platform.FormatNumeric(amount, 4),
			"currencyCode": currency, "expectedDate": platform.FormatDate(expectedDate), "status": status,
		}),
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, map[string]any{
		"id": id.String(), "direction": direction, "amount": platform.FormatNumeric(amount, 4),
		"currencyCode": currency, "expectedDate": platform.FormatDate(expectedDate),
		"status": status, "description": req.Description, "rowVersion": newVer,
	})
}

func (s *Server) deleteCashForecastLine(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	n, err := s.repo.SoftDeleteCashForecastLineAndEmit(r.Context(), scope, treasurydb.SoftDeleteCashForecastLineParams{
		ID: id, RowVersion: ver, UpdatedBy: &actor,
	}, treasurydb.InsertOutboxParams{
		AggregateType:  "CashForecastLine",
		EventType:      "treasury.cash_forecast_line.deleted",
		Payload:        treasuryMustJSON(map[string]any{"id": id.String()}),
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "cash forecast line tidak ditemukan atau rowVersion tidak cocok"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
