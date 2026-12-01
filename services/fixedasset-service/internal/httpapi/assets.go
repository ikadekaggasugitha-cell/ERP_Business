package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/fixedasset-service/internal/fadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) listAssets(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "fixedasset:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var status *string
	if st := strings.TrimSpace(r.URL.Query().Get("status")); st != "" {
		status = &st
	}
	rows, total, err := s.repo.ListAssets(r.Context(), scope, status, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, a := range rows {
		out = append(out, assetDTO(a))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createAsset(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "fixedasset:write")
	if !ok {
		return
	}
	var req struct {
		AssetNo                      string     `json:"assetNo"`
		Name                         string     `json:"name"`
		AssetCategoryID              uuid.UUID  `json:"assetCategoryId"`
		FinancialOrganizationRef     uuid.UUID  `json:"financialOrganizationRef"`
		AcquisitionDate              string     `json:"acquisitionDate"`
		AcquisitionCost              string     `json:"acquisitionCost"`
		SalvageValue                 string     `json:"salvageValue"`
		UsefulLifeMonths             int32      `json:"usefulLifeMonths"`
		DepreciationMethod           string     `json:"depreciationMethod"`
		AssetAccountID               uuid.UUID  `json:"assetAccountId"`
		AccumDepreciationAccountID   uuid.UUID  `json:"accumDepreciationAccountId"`
		DepreciationExpenseAccountID uuid.UUID  `json:"depreciationExpenseAccountId"`
		CostCenterRef                *uuid.UUID `json:"costCenterRef,omitempty"`
		ParentAssetID                *uuid.UUID `json:"parentAssetId,omitempty"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if strings.TrimSpace(req.AssetNo) == "" || strings.TrimSpace(req.Name) == "" || req.AssetCategoryID == uuid.Nil || req.FinancialOrganizationRef == uuid.Nil {
		httpx.WriteError(w, r, httpx.BadRequest("assetNo, name, assetCategoryId, and financialOrganizationRef are required"))
		return
	}
	if req.UsefulLifeMonths <= 0 {
		httpx.WriteError(w, r, httpx.Unprocessable("INVALID_LIFE", "usefulLifeMonths must be > 0"))
		return
	}
	acqDate, err := platform.ParseDate(req.AcquisitionDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("acquisitionDate must be YYYY-MM-DD"))
		return
	}
	cost, err := platform.ParseNumeric(req.AcquisitionCost)
	if err != nil || platform.NumericToRat(cost).Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("acquisitionCost must be > 0"))
		return
	}
	salvage, err := platform.ParseOptionalNumeric(req.SalvageValue)
	if err != nil || platform.NumericToRat(salvage).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("salvageValue must be >= 0"))
		return
	}
	if platform.NumericToRat(salvage).Cmp(platform.NumericToRat(cost)) > 0 {
		httpx.WriteError(w, r, httpx.Unprocessable("INVALID_SALVAGE", "salvageValue cannot exceed acquisitionCost"))
		return
	}
	method := httpx.DefaultString(req.DepreciationMethod, "StraightLine")
	if !validMethod(method) {
		httpx.WriteError(w, r, httpx.Unprocessable("INVALID_METHOD", "invalid depreciationMethod"))
		return
	}
	created, err := s.repo.CreateAsset(r.Context(), scope, fadb.CreateFixedAssetParams{
		OrganizationID: scope[0], AssetNo: strings.TrimSpace(req.AssetNo), Name: strings.TrimSpace(req.Name),
		AssetCategoryID: req.AssetCategoryID, FinancialOrganizationRef: req.FinancialOrganizationRef,
		AcquisitionDate: acqDate, AcquisitionCost: cost, SalvageValue: salvage, UsefulLifeMonths: req.UsefulLifeMonths,
		DepreciationMethod: method, AssetAccountID: req.AssetAccountID, AccumDepreciationAccountID: req.AccumDepreciationAccountID,
		DepreciationExpenseAccountID: req.DepreciationExpenseAccountID, CostCenterRef: req.CostCenterRef,
		NetBookValue: cost, ParentAssetID: req.ParentAssetID, Status: "Draft", CreatedBy: user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{
		"id": created.ID, "assetNo": strings.TrimSpace(req.AssetNo), "status": created.Status, "rowVersion": created.RowVersion,
	})
}

func (s *Server) getAsset(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "fixedasset:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	a, err := s.repo.GetAsset(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, a.RowVersion, assetDTO(a))
}

func (s *Server) updateAssetDraft(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "fixedasset:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		Name               string     `json:"name"`
		SalvageValue       string     `json:"salvageValue"`
		UsefulLifeMonths   int32      `json:"usefulLifeMonths"`
		DepreciationMethod string     `json:"depreciationMethod"`
		CostCenterRef      *uuid.UUID `json:"costCenterRef,omitempty"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("name is required"))
		return
	}
	if req.UsefulLifeMonths <= 0 {
		httpx.WriteError(w, r, httpx.Unprocessable("INVALID_LIFE", "usefulLifeMonths must be > 0"))
		return
	}
	salvage, err := platform.ParseOptionalNumeric(req.SalvageValue)
	if err != nil || platform.NumericToRat(salvage).Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("salvageValue must be >= 0"))
		return
	}
	method := httpx.DefaultString(req.DepreciationMethod, "StraightLine")
	if !validMethod(method) {
		httpx.WriteError(w, r, httpx.Unprocessable("INVALID_METHOD", "invalid depreciationMethod"))
		return
	}
	next, err := s.repo.UpdateAssetDraft(r.Context(), scope, fadb.UpdateFixedAssetDraftParams{
		ID: id, RowVersion: rowVer, Name: strings.TrimSpace(req.Name),
		SalvageValue: salvage, UsefulLifeMonths: req.UsefulLifeMonths,
		DepreciationMethod: method, CostCenterRef: req.CostCenterRef, UpdatedBy: &user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, next, map[string]any{"id": id, "rowVersion": next})
}

func (s *Server) deleteAssetDraft(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "fixedasset:write")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := s.repo.DeleteAssetDraft(r.Context(), scope, fadb.DeleteFixedAssetDraftParams{
		ID: id, RowVersion: rowVer, UpdatedBy: &user,
	}); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listDepreciationEntries(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "fixedasset:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.repo.ListDepreciationEntries(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, depreciationEntryDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(1, len(out), len(out))})
}

func (s *Server) listTransactions(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "fixedasset:read")
	if !ok {
		return
	}
	id, err := httpx.ParsePathUUID(r, "id")
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := s.repo.ListTransactions(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, transactionDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(1, len(out), len(out))})
}
