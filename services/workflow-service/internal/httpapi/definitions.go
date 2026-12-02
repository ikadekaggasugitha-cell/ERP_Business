package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/workflow-service/internal/workflowdb"
)

type stepReq struct {
	StepOrder      int32           `json:"stepOrder"`
	ApproverRule   json.RawMessage `json:"approverRule"`
	EscalationRule json.RawMessage `json:"escalationRule"`
}

type defReq struct {
	Code         string    `json:"code"`
	DocumentType string    `json:"documentType"`
	Steps        []stepReq `json:"steps"`
}

func (s *Server) createDef(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "workflow:write")
	if !ok {
		return
	}
	var req defReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	code := strings.TrimSpace(req.Code)
	docType := strings.TrimSpace(req.DocumentType)
	if code == "" || docType == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code dan documentType wajib diisi"))
		return
	}
	steps := make([]workflowdb.CreateWorkflowStepParams, 0, len(req.Steps))
	for i, st := range req.Steps {
		order := st.StepOrder
		if order <= 0 {
			order = int32(i + 1)
		}
		rule := st.ApproverRule
		if len(rule) == 0 {
			rule = json.RawMessage(`{"role":"manager"}`)
		}
		steps = append(steps, workflowdb.CreateWorkflowStepParams{
			StepOrder:      order,
			ApproverRule:   rule,
			EscalationRule: st.EscalationRule,
		})
	}
	created, err := s.repo.CreateDefinition(r.Context(), scope, workflowdb.CreateWorkflowDefinitionParams{
		OrganizationID: scope[0],
		Code:           code,
		DocumentType:   docType,
		Version:        1,
		IsActive:       true,
		CreatedBy:      actor,
	}, steps)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode definisi workflow sudah ada"))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, created.RowVersion, map[string]any{
		"id":           created.ID,
		"code":         code,
		"documentType": docType,
		"rowVersion":   created.RowVersion,
	})
}

func (s *Server) listDefs(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "workflow:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var docType *string
	if dt := strings.TrimSpace(r.URL.Query().Get("documentType")); dt != "" {
		docType = &dt
	}
	rows, total, err := s.repo.ListDefinitionsWithCount(r.Context(), scope, workflowdb.ListWorkflowDefinitionsParams{
		Limit:        limit,
		Offset:       offset,
		DocumentType: docType,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, d := range rows {
		out = append(out, map[string]any{
			"id":             d.ID,
			"organizationId": d.OrganizationID,
			"code":           d.Code,
			"documentType":   d.DocumentType,
			"version":        d.Version,
			"isActive":       d.IsActive,
			"rowVersion":     d.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}
