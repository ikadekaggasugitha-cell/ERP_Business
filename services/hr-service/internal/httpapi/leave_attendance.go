package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/hrdb"
	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (h *Handler) handleListLeaveRequests(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "hr:read")
	if !ok {
		return
	}
	var empPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("employeeId")); raw != "" {
		parsed, err := httpx.ParseUUIDParam("employeeId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		empPtr = &parsed
	}
	var statusPtr *string
	if raw := strings.TrimSpace(r.URL.Query().Get("status")); raw != "" {
		statusPtr = &raw
	}

	out, err := h.store.ListLeaveRequests(r.Context(), scope, empPtr, statusPtr)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(1, max(1, len(out)), len(out)),
	})
}

func (h *Handler) handleCreateLeaveRequest(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "hr:write")
	if !ok {
		return
	}
	var req struct {
		EmployeeID string `json:"employeeId"`
		LeaveType  string `json:"leaveType"`
		StartDate  string `json:"startDate"`
		EndDate    string `json:"endDate"`
		Reason     string `json:"reason"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	empID, err := httpx.ParseUUIDParam("employeeId", req.EmployeeID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	leaveType := strings.TrimSpace(req.LeaveType)
	switch leaveType {
	case "Annual", "Sick", "Maternity", "Unpaid", "Personal":
	default:
		httpx.WriteError(w, r, httpx.BadRequest("leaveType harus Annual, Sick, Maternity, Unpaid, atau Personal"))
		return
	}
	startDate, err := platform.ParseDate(req.StartDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("startDate harus YYYY-MM-DD"))
		return
	}
	endDate, err := platform.ParseDate(req.EndDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("endDate harus YYYY-MM-DD"))
		return
	}
	if endDate.Time.Before(startDate.Time) {
		httpx.WriteError(w, r, httpx.Unprocessable("INVALID_DATE_RANGE", "endDate tidak boleh lebih awal dari startDate"))
		return
	}
	days := int32(endDate.Time.Sub(startDate.Time).Hours()/24) + 1
	reason := strings.TrimSpace(req.Reason)

	rec, err := h.store.CreateLeaveRequest(r.Context(), scope, hrdb.CreateLeaveRequestParams{
		OrganizationID: scope[0],
		EmployeeID:     empID,
		LeaveType:      leaveType,
		StartDate:      startDate,
		EndDate:        endDate,
		DaysCount:      days,
		Reason:         repository.OptStr(reason),
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, 1, rec)
}

func (h *Handler) handleApproveLeaveRequest(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "hr:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	rec, err := h.store.ApproveLeaveRequest(r.Context(), scope, id, user, httpx.HasRole(r.Context(), "SYSTEM_ADMIN"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, rec)
}

func (h *Handler) handleListAttendanceLogs(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "hr:read")
	if !ok {
		return
	}
	var empPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("employeeId")); raw != "" {
		parsed, err := httpx.ParseUUIDParam("employeeId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		empPtr = &parsed
	}
	var logDate pgtype.Date
	if raw := strings.TrimSpace(r.URL.Query().Get("date")); raw != "" {
		parsed, err := platform.ParseDate(raw)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("date harus YYYY-MM-DD"))
			return
		}
		logDate = parsed
	}

	out, err := h.store.ListAttendanceLogs(r.Context(), scope, empPtr, logDate)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(1, max(1, len(out)), len(out)),
	})
}

func (h *Handler) handleCreateAttendanceLog(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "hr:write")
	if !ok {
		return
	}
	var req struct {
		EmployeeID string `json:"employeeId"`
		LogDate    string `json:"logDate"`
		Status     string `json:"status"`
		ClockIn    string `json:"clockIn,omitempty"`
		ClockOut   string `json:"clockOut,omitempty"`
		Notes      string `json:"notes,omitempty"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	empID, err := httpx.ParseUUIDParam("employeeId", req.EmployeeID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	logDate, err := platform.ParseDate(req.LogDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("logDate harus YYYY-MM-DD"))
		return
	}
	status := strings.TrimSpace(req.Status)
	switch status {
	case "Present", "Late", "Absent", "Leave", "Remote":
	default:
		httpx.WriteError(w, r, httpx.BadRequest("status harus Present, Late, Absent, Leave, atau Remote"))
		return
	}

	rec, err := h.store.CreateAttendanceLog(r.Context(), scope, hrdb.CreateAttendanceLogParams{
		OrganizationID: scope[0],
		EmployeeID:     empID,
		LogDate:        logDate,
		Status:         status,
		ClockIn:        repository.OptStr(strings.TrimSpace(req.ClockIn)),
		ClockOut:       repository.OptStr(strings.TrimSpace(req.ClockOut)),
		Notes:          repository.OptStr(strings.TrimSpace(req.Notes)),
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, 1, rec)
}
