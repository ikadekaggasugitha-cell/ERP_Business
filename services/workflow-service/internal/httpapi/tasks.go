package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/workflow-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/workflow-service/internal/workflowdb"
)

func (s *Server) listTasks(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "workflow:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var instPtr, assigneePtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("instanceId")); raw != "" {
		uid, err := httpx.ParseUUIDParam("instanceId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		instPtr = &uid
	}
	if raw := strings.TrimSpace(r.URL.Query().Get("assigneeId")); raw != "" {
		uid, err := httpx.ParseUUIDParam("assigneeId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		assigneePtr = &uid
	}
	var pendingOnly *bool
	switch strings.ToLower(strings.TrimSpace(r.URL.Query().Get("status"))) {
	case "pending":
		t := true
		pendingOnly = &t
	case "decided":
		f := false
		pendingOnly = &f
	}
	rows, total, err := s.repo.ListTasksWithCount(r.Context(), scope, workflowdb.ListWorkflowTasksParams{
		Limit:       limit,
		Offset:      offset,
		InstanceID:  instPtr,
		AssigneeID:  assigneePtr,
		PendingOnly: pendingOnly,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: formatTasks(rows),
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) approveTask(w http.ResponseWriter, r *http.Request) {
	s.decideTask(w, r, "Approve")
}

func (s *Server) rejectTask(w http.ResponseWriter, r *http.Request) {
	s.decideTask(w, r, "Reject")
}

func (s *Server) decideTask(w http.ResponseWriter, r *http.Request, decision string) {
	scope, actor, ok := httpx.RequireWrite(w, r, "workflow:approve")
	if !ok {
		return
	}
	taskID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	v, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	expectedVer := &v
	var body struct {
		Comment string `json:"comment"`
		Notes   string `json:"notes"`
	}
	if err := httpx.DecodeOptionalJSON(w, r, &body); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	comment := strings.TrimSpace(body.Comment)
	if comment == "" {
		comment = strings.TrimSpace(body.Notes)
	}
	res, err := s.repo.DecideTaskAndEmit(r.Context(), scope, taskID, actor, httpx.CorrelationUUID(r), expectedVer, decision, comment)
	if err != nil {
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			httpx.WriteError(w, r, httpx.NotFound("workflow task tidak ditemukan"))
		case errors.Is(err, repository.ErrSoDViolation):
			httpx.WriteError(w, r, &httpx.APIError{Status: http.StatusForbidden, Code: "SOD_VIOLATION", Message: err.Error()})
		case errors.Is(err, repository.ErrNotAssignee):
			httpx.WriteError(w, r, &httpx.APIError{Status: http.StatusForbidden, Code: "NOT_ASSIGNEE", Message: err.Error()})
		case errors.Is(err, repository.ErrAlreadyDecided):
			httpx.WriteError(w, r, httpx.Conflict("ALREADY_DECIDED", err.Error()))
		case errors.Is(err, repository.ErrVersionConflict):
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", err.Error()))
		default:
			httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		}
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, res.TaskRowVersion, res)
}

func formatTasks(rows []workflowdb.ListWorkflowTasksRow) []map[string]any {
	out := make([]map[string]any, 0, len(rows))
	for _, t := range rows {
		out = append(out, map[string]any{
			"id":             t.ID,
			"organizationId": t.OrganizationID,
			"instanceId":     t.InstanceID,
			"assigneeId":     t.AssigneeID,
			"decision":       t.Decision,
			"documentRef":    t.DocumentRef,
			"instanceStatus": t.InstanceStatus,
			"createdBy":      t.CreatedBy,
			"rowVersion":     t.RowVersion,
		})
	}
	return out
}
