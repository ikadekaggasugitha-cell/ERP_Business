package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/financialclose-service/internal/fcldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func (s *Server) listTemplates(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "financialclose:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListTemplates(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, t := range rows {
		out = append(out, templateDTO(t))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createTemplate(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "financialclose:write")
	if !ok {
		return
	}
	var req struct {
		Code                     string    `json:"code"`
		Name                     string    `json:"name"`
		FinancialOrganizationRef uuid.UUID `json:"financialOrganizationRef"`
		Tasks                    []struct {
			TaskOrder   int32  `json:"taskOrder"`
			TaskName    string `json:"taskName"`
			IsMandatory *bool  `json:"isMandatory,omitempty"`
		} `json:"tasks"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.Name) == "" || req.FinancialOrganizationRef == uuid.Nil {
		httpx.WriteError(w, r, httpx.BadRequest("code, name, and financialOrganizationRef are required"))
		return
	}
	tasks := make([]fcldb.CreateTaskTemplateParams, 0, len(req.Tasks))
	for _, t := range req.Tasks {
		mand := true
		if t.IsMandatory != nil {
			mand = *t.IsMandatory
		}
		tasks = append(tasks, fcldb.CreateTaskTemplateParams{
			OrganizationID: scope[0], TaskOrder: t.TaskOrder, TaskName: strings.TrimSpace(t.TaskName),
			IsMandatory: mand, CreatedBy: user,
		})
	}
	created, err := s.repo.CreateTemplate(r.Context(), scope, fcldb.CreateChecklistTemplateParams{
		OrganizationID: scope[0], Code: strings.TrimSpace(req.Code), Name: strings.TrimSpace(req.Name),
		FinancialOrganizationRef: req.FinancialOrganizationRef, CreatedBy: user,
	}, tasks)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{"id": created.ID, "rowVersion": created.RowVersion})
}

func (s *Server) listRuns(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "financialclose:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var status *string
	if st := strings.TrimSpace(r.URL.Query().Get("status")); st != "" {
		status = &st
	}
	rows, total, err := s.repo.ListClosingRuns(r.Context(), scope, status, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, run := range rows {
		out = append(out, runDTO(run))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{Data: out, Page: httpx.NewPageMeta(int(page), int(size), int(total))})
}

func (s *Server) createRun(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "financialclose:write")
	if !ok {
		return
	}
	var req struct {
		FinancialOrganizationRef uuid.UUID  `json:"financialOrganizationRef"`
		FiscalPeriodRef          uuid.UUID  `json:"fiscalPeriodRef"`
		RunType                  string     `json:"runType"`
		TemplateID               *uuid.UUID `json:"templateId,omitempty"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()
	if req.FinancialOrganizationRef == uuid.Nil || req.FiscalPeriodRef == uuid.Nil {
		httpx.WriteError(w, r, httpx.BadRequest("financialOrganizationRef and fiscalPeriodRef are required"))
		return
	}
	rt := httpx.DefaultString(req.RunType, "PeriodEnd")
	if rt != "PeriodEnd" && rt != "YearEnd" {
		httpx.WriteError(w, r, httpx.Unprocessable("INVALID_RUN_TYPE", "runType must be PeriodEnd or YearEnd"))
		return
	}
	created, err := s.repo.CreateClosingRun(r.Context(), scope, fcldb.CreateClosingRunParams{
		OrganizationID: scope[0], FinancialOrganizationRef: req.FinancialOrganizationRef,
		FiscalPeriodRef: req.FiscalPeriodRef, RunType: rt, CreatedBy: user,
	}, req.TemplateID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, map[string]any{
		"id": created.ID, "status": created.Status, "rowVersion": created.RowVersion,
	})
}

func (s *Server) getRun(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "financialclose:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	run, tasks, err := s.repo.GetClosingRun(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	taskDTOs := make([]map[string]any, 0, len(tasks))
	for _, t := range tasks {
		taskDTOs = append(taskDTOs, taskDTO(t))
	}
	httpx.WriteIDResponse(w, http.StatusOK, run.RowVersion, map[string]any{"run": runDTO(run), "tasks": taskDTOs})
}

func (s *Server) completeTask(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "financialclose:write")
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
	idemKey, reqHash, release, done := httpx.BeginIdempotentOptional(w, r, s.idem, scope, nil)
	if done {
		return
	}
	defer release()
	next, err := s.repo.CompleteTask(r.Context(), scope, id, rowVer, user)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, next, map[string]any{"id": id, "status": "Completed", "rowVersion": next})
}

func (s *Server) transitionRun(w http.ResponseWriter, r *http.Request, target string) {
	scope, user, ok := httpx.RequireWrite(w, r, "financialclose:write")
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
	idemKey, reqHash, release, done := httpx.BeginIdempotentOptional(w, r, s.idem, scope, nil)
	if done {
		return
	}
	defer release()
	next, err := s.repo.TransitionClosingRunAndEmit(r.Context(), scope, id, rowVer, target, user, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, next, map[string]any{"id": id, "status": target, "rowVersion": next})
}
