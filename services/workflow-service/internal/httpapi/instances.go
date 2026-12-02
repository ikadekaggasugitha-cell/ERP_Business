package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/workflow-service/internal/workflowdb"
)

type createInstanceReq struct {
	DefinitionID string `json:"definitionId"`
	DocumentRef  string `json:"documentRef"`
	AssigneeID   string `json:"assigneeId"`
}

func (s *Server) createInstance(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "workflow:write")
	if !ok {
		return
	}
	var req createInstanceReq
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	defID, err := httpx.ParseUUIDParam("definitionId", req.DefinitionID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	docRef := strings.TrimSpace(req.DocumentRef)
	if docRef == "" {
		httpx.WriteError(w, r, httpx.BadRequest("documentRef wajib diisi"))
		return
	}
	if strings.TrimSpace(req.AssigneeID) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("assigneeId wajib diisi dan tidak boleh sama dengan requester"))
		return
	}
	assigneeID, err := httpx.ParseUUIDParam("assigneeId", req.AssigneeID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if assigneeID == actor {
		httpx.WriteError(w, r, &httpx.APIError{Status: http.StatusForbidden, Code: "SOD_VIOLATION", Message: "assigneeId tidak boleh sama dengan requester (SoD)"})
		return
	}
	step := int32(1)
	payload, _ := json.Marshal(map[string]any{
		"definitionId": defID,
		"documentRef":  docRef,
		"requesterId":  actor,
		"assigneeId":   assigneeID,
	})
	ev := workflowdb.InsertOutboxParams{
		AggregateType:  "WorkflowInstance",
		EventType:      "workflow.approval.requested",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	}
	created, taskID, err := s.repo.CreateAndEmit(r.Context(), scope, workflowdb.CreateWorkflowInstanceParams{
		OrganizationID: scope[0],
		DefinitionID:   defID,
		DocumentRef:    docRef,
		CurrentStep:    &step,
		CreatedBy:      actor,
	}, assigneeID, ev)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, created.RowVersion, map[string]any{
		"id":          created.ID,
		"taskId":      taskID,
		"documentRef": docRef,
		"status":      created.Status,
		"rowVersion":  created.RowVersion,
	})
}

func (s *Server) listInstances(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "workflow:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var stPtr *string
	if st := strings.TrimSpace(r.URL.Query().Get("status")); st != "" {
		stPtr = &st
	}
	rows, total, err := s.repo.ListWithCount(r.Context(), scope, workflowdb.ListWorkflowInstancesParams{
		Limit:  limit,
		Offset: offset,
		Status: stPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, i := range rows {
		out = append(out, map[string]any{
			"id":             i.ID,
			"organizationId": i.OrganizationID,
			"definitionId":   i.DefinitionID,
			"documentRef":    i.DocumentRef,
			"status":         i.Status,
			"currentStep":    i.CurrentStep,
			"rowVersion":     i.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getInstance(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "workflow:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	inst, tasks, err := s.repo.GetWithTasks(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("workflow instance tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, inst.RowVersion, map[string]any{
		"id":             inst.ID,
		"organizationId": inst.OrganizationID,
		"definitionId":   inst.DefinitionID,
		"documentRef":    inst.DocumentRef,
		"status":         inst.Status,
		"currentStep":    inst.CurrentStep,
		"rowVersion":     inst.RowVersion,
		"tasks":          formatTasks(tasks),
	})
}
