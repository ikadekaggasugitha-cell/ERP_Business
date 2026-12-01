package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/hrdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (h *Handler) handleCreatePosition(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "hr:write")
	if !ok {
		return
	}
	var req struct {
		Code              string `json:"code"`
		Title             string `json:"title"`
		OrganizationRefID string `json:"organizationRefId"`
		ParentPositionID  string `json:"parentPositionId"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.Title) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code dan title wajib diisi"))
		return
	}
	orgRefID := scope[0]
	var err error
	if strings.TrimSpace(req.OrganizationRefID) != "" {
		orgRefID, err = httpx.ParseUUIDParam("organizationRefId", req.OrganizationRefID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		if orgRefID == platform.SystemOrgID || !hrOrgInScope(scope, orgRefID) {
			httpx.WriteError(w, r, httpx.Forbidden("organizationRefId di luar scope organisasi"))
			return
		}
	}
	var parentID *uuid.UUID
	if strings.TrimSpace(req.ParentPositionID) != "" {
		p, err := httpx.ParseUUIDParam("parentPositionId", req.ParentPositionID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		parentID = &p
	}
	row, err := h.store.CreatePosition(r.Context(), scope, hrdb.CreatePositionParams{
		OrganizationID:    scope[0],
		Code:              strings.TrimSpace(req.Code),
		Title:             strings.TrimSpace(req.Title),
		OrganizationRefID: orgRefID,
		ParentPositionID:  parentID,
		CreatedBy:         user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, row.RowVersion, map[string]any{
		"id":                row.ID.String(),
		"organizationId":    row.OrganizationID.String(),
		"code":              row.Code,
		"title":             row.Title,
		"organizationRefId": row.OrganizationRefID.String(),
		"rowVersion":        row.RowVersion,
	})
}

func (h *Handler) handleListPositions(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "hr:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := h.store.ListPositionsWithCount(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		item := map[string]any{
			"id":                row.ID.String(),
			"organizationId":    row.OrganizationID.String(),
			"code":              row.Code,
			"title":             row.Title,
			"organizationRefId": row.OrganizationRefID.String(),
			"rowVersion":        row.RowVersion,
		}
		if row.ParentPositionID != nil {
			item["parentPositionId"] = row.ParentPositionID.String()
		}
		out = append(out, item)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (h *Handler) handleCreateEmployment(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "hr:write")
	if !ok {
		return
	}
	empID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		PositionID     string `json:"positionId"`
		EmploymentType string `json:"employmentType"`
		EffectiveFrom  string `json:"effectiveFrom"`
		EffectiveTo    string `json:"effectiveTo"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	posID, err := httpx.ParseUUIDParam("positionId", req.PositionID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	effFrom, err := platform.ParseDate(req.EffectiveFrom)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("effectiveFrom harus YYYY-MM-DD"))
		return
	}
	effTo, err := platform.ParseOptionalDate(&req.EffectiveTo)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("effectiveTo harus YYYY-MM-DD"))
		return
	}
	row, err := h.store.CreateEmployment(r.Context(), scope, hrdb.CreateEmploymentParams{
		OrganizationID: scope[0],
		EmployeeID:     empID,
		PositionID:     posID,
		EmploymentType: strings.TrimSpace(req.EmploymentType),
		EffectiveFrom:  effFrom,
		EffectiveTo:    effTo,
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, row.RowVersion, map[string]any{
		"id":             row.ID.String(),
		"employeeId":     row.EmployeeID.String(),
		"positionId":     row.PositionID.String(),
		"employmentType": row.EmploymentType,
		"effectiveFrom":  platform.FormatDate(row.EffectiveFrom),
		"effectiveTo":    platform.FormatDate(row.EffectiveTo),
		"rowVersion":     row.RowVersion,
	})
}

func (h *Handler) handleListEmployments(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "hr:read")
	if !ok {
		return
	}
	empID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := h.store.ListEmploymentsByEmployee(r.Context(), scope, empID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":             row.ID.String(),
			"employeeId":     row.EmployeeID.String(),
			"positionId":     row.PositionID.String(),
			"employmentType": row.EmploymentType,
			"effectiveFrom":  platform.FormatDate(row.EffectiveFrom),
			"effectiveTo":    platform.FormatDate(row.EffectiveTo),
			"rowVersion":     row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(1, max(1, len(out)), len(out)),
	})
}

func (h *Handler) handleCreateCompensation(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "hr:write")
	if !ok {
		return
	}
	empID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		ComponentCode string `json:"componentCode"`
		Amount        string `json:"amount"`
		EffectiveFrom string `json:"effectiveFrom"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.ComponentCode) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("componentCode wajib diisi"))
		return
	}
	amtNum, err := platform.ParseNumeric(req.Amount)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("amount tidak valid"))
		return
	}
	amtRat := platform.NumericToRat(amtNum)
	if amtRat == nil || amtRat.Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("amount harus >= 0"))
		return
	}
	effFrom, err := platform.ParseDate(req.EffectiveFrom)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("effectiveFrom harus YYYY-MM-DD"))
		return
	}
	row, err := h.store.CreateCompensation(r.Context(), scope, hrdb.CreateCompensationParams{
		OrganizationID: scope[0],
		EmployeeID:     empID,
		ComponentCode:  strings.ToUpper(strings.TrimSpace(req.ComponentCode)),
		Amount:         amtNum,
		EffectiveFrom:  effFrom,
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, row.RowVersion, map[string]any{
		"id":            row.ID.String(),
		"employeeId":    row.EmployeeID.String(),
		"componentCode": row.ComponentCode,
		"amount":        platform.FormatNumeric(row.Amount, 4),
		"effectiveFrom": platform.FormatDate(row.EffectiveFrom),
		"rowVersion":    row.RowVersion,
	})
}

func (h *Handler) handleListCompensations(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "hr:read")
	if !ok {
		return
	}
	empID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rows, err := h.store.ListCompensationsByEmployee(r.Context(), scope, empID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":            row.ID.String(),
			"employeeId":    row.EmployeeID.String(),
			"componentCode": row.ComponentCode,
			"amount":        platform.FormatNumeric(row.Amount, 4),
			"effectiveFrom": platform.FormatDate(row.EffectiveFrom),
			"rowVersion":    row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(1, max(1, len(out)), len(out)),
	})
}
