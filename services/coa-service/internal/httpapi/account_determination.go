package httpapi

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/coa-service/internal/coadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type accountDeterminationReq struct {
	ChartOfAccountsID      string `json:"chartOfAccountsId"`
	TransactionKey         string `json:"transactionKey"`
	ValuationClass         string `json:"valuationClass"`
	MovementType           string `json:"movementType"`
	PlantID                string `json:"plantId"`
	AccountAssignmentGroup string `json:"accountAssignmentGroup"`
	AccountID              string `json:"accountId"`
	IsActive               *bool  `json:"isActive"`
}

type accountDeterminationDTO struct {
	ID                     string  `json:"id"`
	ChartOfAccountsID      string  `json:"chartOfAccountsId"`
	TransactionKey         string  `json:"transactionKey"`
	ValuationClass         *string `json:"valuationClass,omitempty"`
	MovementType           *string `json:"movementType,omitempty"`
	PlantID                *string `json:"plantId,omitempty"`
	AccountAssignmentGroup *string `json:"accountAssignmentGroup,omitempty"`
	AccountID              string  `json:"accountId"`
	IsActive               bool    `json:"isActive"`
	RowVersion             int32   `json:"rowVersion"`
}

func optionalTrim(s string) *string {
	v := strings.TrimSpace(s)
	if v == "" {
		return nil
	}
	return &v
}

func validateOptionalLen(field string, v *string, max int) error {
	if v != nil && len(*v) > max {
		return httpx.BadRequest(field + " terlalu panjang (maks " + strconv.Itoa(max) + ")")
	}
	return nil
}

func determinationDTO(
	id, coaID uuid.UUID, key string, valClass, movType *string, plantID *uuid.UUID, aag *string,
	accountID uuid.UUID, active bool, rowVer int32,
) accountDeterminationDTO {
	d := accountDeterminationDTO{
		ID:                     id.String(),
		ChartOfAccountsID:      coaID.String(),
		TransactionKey:         key,
		ValuationClass:         valClass,
		MovementType:           movType,
		AccountAssignmentGroup: aag,
		AccountID:              accountID.String(),
		IsActive:               active,
		RowVersion:             rowVer,
	}
	if plantID != nil {
		s := plantID.String()
		d.PlantID = &s
	}
	return d
}

func (s *Server) requireDeterminationAccount(ctx context.Context, scope []uuid.UUID, accountID, coaID uuid.UUID) error {
	acct, err := s.repo.GetByID(ctx, scope, accountID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return httpx.BadRequest("accountId tidak ditemukan")
		}
		return httpx.MapDBError(err, "")
	}
	if acct.ChartOfAccountsID != coaID {
		return httpx.BadRequest("accountId tidak berada pada chartOfAccountsId yang dipilih")
	}
	return nil
}

func parseOptionalPlant(raw string) (*uuid.UUID, error) {
	v := strings.TrimSpace(raw)
	if v == "" {
		return nil, nil
	}
	p, err := httpx.ParseUUIDParam("plantId", v)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

func (s *Server) listAccountDeterminations(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "coa:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var coaFilter *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("chartOfAccountsId")); raw != "" {
		v, err := httpx.ParseUUIDParam("chartOfAccountsId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		coaFilter = &v
	}
	var keyFilter *string
	if raw := strings.ToUpper(strings.TrimSpace(r.URL.Query().Get("transactionKey"))); raw != "" {
		keyFilter = &raw
	}
	rows, total, err := s.repo.ListAccountDeterminations(r.Context(), scope, coaFilter, keyFilter, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]accountDeterminationDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, determinationDTO(row.ID, row.ChartOfAccountsID, row.TransactionKey,
			row.ValuationClass, row.MovementType, row.PlantID, row.AccountAssignmentGroup,
			row.AccountID, row.IsActive, row.RowVersion))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getAccountDetermination(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "coa:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.GetAccountDetermination(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, determinationDTO(row.ID, row.ChartOfAccountsID,
		row.TransactionKey, row.ValuationClass, row.MovementType, row.PlantID, row.AccountAssignmentGroup,
		row.AccountID, row.IsActive, row.RowVersion))
}

func (s *Server) createAccountDetermination(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "coa:write")
	if !ok {
		return
	}
	var req accountDeterminationReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	coaID, err := httpx.ParseUUIDParam("chartOfAccountsId", req.ChartOfAccountsID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	accountID, err := httpx.ParseUUIDParam("accountId", req.AccountID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	key := strings.ToUpper(strings.TrimSpace(req.TransactionKey))
	if key == "" || len(key) > 20 {
		httpx.WriteError(w, r, httpx.BadRequest("transactionKey wajib diisi (maks 20 karakter)"))
		return
	}
	valClass := optionalTrim(req.ValuationClass)
	movType := optionalTrim(req.MovementType)
	aag := optionalTrim(req.AccountAssignmentGroup)
	plantID, err := parseOptionalPlant(req.PlantID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	for _, chk := range []struct {
		field string
		v     *string
		max   int
	}{
		{"valuationClass", valClass, 20},
		{"movementType", movType, 10},
		{"accountAssignmentGroup", aag, 50},
	} {
		if err := validateOptionalLen(chk.field, chk.v, chk.max); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
	}
	if err := s.requireDeterminationAccount(r.Context(), scope, accountID, coaID); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	created, err := s.repo.CreateAccountDetermination(r.Context(), scope, coadb.CreateAccountDeterminationParams{
		OrganizationID:         scope[0],
		ChartOfAccountsID:      coaID,
		TransactionKey:         key,
		ValuationClass:         valClass,
		MovementType:           movType,
		PlantID:                plantID,
		AccountAssignmentGroup: aag,
		AccountID:              accountID,
		IsActive:               active,
		CreatedBy:              user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kombinasi aturan akuntansi sudah ada"))
		return
	}
	dto := determinationDTO(created.ID, created.ChartOfAccountsID, created.TransactionKey,
		created.ValuationClass, created.MovementType, created.PlantID, created.AccountAssignmentGroup,
		created.AccountID, created.IsActive, created.RowVersion)
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, dto)
}

func (s *Server) updateAccountDetermination(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "coa:write")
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
	var req accountDeterminationReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	existing, err := s.repo.GetAccountDetermination(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	accountID, err := httpx.ParseUUIDParam("accountId", req.AccountID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	key := strings.ToUpper(strings.TrimSpace(req.TransactionKey))
	if key == "" || len(key) > 20 {
		httpx.WriteError(w, r, httpx.BadRequest("transactionKey wajib diisi (maks 20 karakter)"))
		return
	}
	valClass := optionalTrim(req.ValuationClass)
	movType := optionalTrim(req.MovementType)
	aag := optionalTrim(req.AccountAssignmentGroup)
	plantID, err := parseOptionalPlant(req.PlantID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	for _, chk := range []struct {
		field string
		v     *string
		max   int
	}{
		{"valuationClass", valClass, 20},
		{"movementType", movType, 10},
		{"accountAssignmentGroup", aag, 50},
	} {
		if err := validateOptionalLen(chk.field, chk.v, chk.max); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
	}
	if err := s.requireDeterminationAccount(r.Context(), scope, accountID, existing.ChartOfAccountsID); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	active := existing.IsActive
	if req.IsActive != nil {
		active = *req.IsActive
	}
	n, err := s.repo.UpdateAccountDetermination(r.Context(), scope, coadb.UpdateAccountDeterminationParams{
		ID:                     id,
		TransactionKey:         key,
		ValuationClass:         valClass,
		MovementType:           movType,
		PlantID:                plantID,
		AccountAssignmentGroup: aag,
		AccountID:              accountID,
		IsActive:               active,
		UpdatedBy:              &user,
		RowVersion:             rowVer,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kombinasi aturan akuntansi sudah ada"))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau aturan sudah dihapus"))
		return
	}
	updated, err := s.repo.GetAccountDetermination(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, updated.RowVersion, determinationDTO(updated.ID, updated.ChartOfAccountsID,
		updated.TransactionKey, updated.ValuationClass, updated.MovementType, updated.PlantID,
		updated.AccountAssignmentGroup, updated.AccountID, updated.IsActive, updated.RowVersion))
}

func (s *Server) softDeleteAccountDetermination(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "coa:write")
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
	if _, err := s.repo.GetAccountDetermination(r.Context(), scope, id); err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	n, err := s.repo.SoftDeleteAccountDetermination(r.Context(), scope, coadb.SoftDeleteAccountDeterminationParams{
		ID:         id,
		RowVersion: rowVer,
		UpdatedBy:  &user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau aturan sudah dihapus"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) resolveAccountDetermination(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "coa:read")
	if !ok {
		return
	}
	q := r.URL.Query()
	coaID, err := httpx.ParseUUIDParam("chartOfAccountsId", q.Get("chartOfAccountsId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	key := strings.ToUpper(strings.TrimSpace(q.Get("transactionKey")))
	if key == "" {
		httpx.WriteError(w, r, httpx.BadRequest("transactionKey wajib diisi"))
		return
	}
	plantID, err := parseOptionalPlant(q.Get("plantId"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	row, err := s.repo.ResolveAccountDetermination(r.Context(), scope, coadb.ResolveAccountDeterminationParams{
		ChartOfAccountsID:      coaID,
		TransactionKey:         key,
		ValuationClass:         optionalTrim(q.Get("valuationClass")),
		MovementType:           optionalTrim(q.Get("movementType")),
		PlantID:                plantID,
		AccountAssignmentGroup: optionalTrim(q.Get("accountAssignmentGroup")),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("aturan akuntansi tidak ditemukan untuk kombinasi ini"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, determinationDTO(row.ID, row.ChartOfAccountsID,
		row.TransactionKey, row.ValuationClass, row.MovementType, row.PlantID, row.AccountAssignmentGroup,
		row.AccountID, row.IsActive, row.RowVersion))
}
