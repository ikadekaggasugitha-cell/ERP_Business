package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (h *Handler) handleCreateEmployee(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "hr:write")
	if !ok {
		return
	}
	var req employeeMutationReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	empNo := strings.TrimSpace(req.EmployeeNo)
	fullName := strings.TrimSpace(req.FullName)
	if empNo == "" || fullName == "" {
		httpx.WriteError(w, r, httpx.BadRequest("employeeNo dan fullName wajib diisi"))
		return
	}
	hireDate, err := platform.ParseDate(req.HireDate)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("hireDate harus YYYY-MM-DD", httpx.Detail{Field: "hireDate", Issue: err.Error()}))
		return
	}
	dob := strings.TrimSpace(req.DateOfBirth)
	if dob != "" {
		if _, err := platform.ParseDate(dob); err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("dateOfBirth harus YYYY-MM-DD", httpx.Detail{Field: "dateOfBirth", Issue: err.Error()}))
			return
		}
	}
	var userRef *uuid.UUID
	if strings.TrimSpace(req.UserRefID) != "" {
		u, err := httpx.ParseUUIDParam("userRefId", req.UserRefID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		userRef = &u
	}
	dto, err := h.store.CreateAndEmit(r.Context(), scope, repository.CreateEmployeeInput{
		OrganizationID: scope[0],
		EmployeeNo:     empNo,
		FullName:       fullName,
		NationalID:     strings.TrimSpace(req.NationalID),
		DateOfBirth:    dob,
		Email:          strings.TrimSpace(req.Email),
		HireDate:       hireDate,
		UserRefID:      userRef,
		CorrelationID:  httpx.CorrelationUUID(r),
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, dto.RowVersion, dto)
}

func (h *Handler) handleGetEmployee(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "hr:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	dto, err := h.store.GetByID(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func (h *Handler) handleListEmployees(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "hr:read")
	if !ok {
		return
	}
	if nik := strings.TrimSpace(r.URL.Query().Get("nationalId")); nik != "" {
		dto, err := h.store.FindByNationalID(r.Context(), scope, nik)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
			Data: []repository.EmployeeDTO{dto},
			Page: httpx.NewPageMeta(1, 25, 1),
		})
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var status *string
	if s := strings.TrimSpace(r.URL.Query().Get("status")); s != "" {
		status = &s
	}
	rows, total, err := h.store.ListWithCount(r.Context(), scope, status, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: rows,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (h *Handler) handleSearchEmployee(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "hr:read")
	if !ok {
		return
	}
	var req struct {
		NationalID string `json:"nationalId"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if strings.TrimSpace(req.NationalID) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("nationalId wajib diisi"))
		return
	}
	emp, err := h.store.FindByNationalID(r.Context(), scope, strings.TrimSpace(req.NationalID))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, emp.RowVersion, emp)
}

func (h *Handler) handleUpdateEmployee(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "hr:write")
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
	var req employeeMutationReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if strings.TrimSpace(req.FullName) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("fullName wajib diisi"))
		return
	}
	dob := strings.TrimSpace(req.DateOfBirth)
	if dob != "" {
		if _, err := platform.ParseDate(dob); err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("dateOfBirth harus YYYY-MM-DD", httpx.Detail{Field: "dateOfBirth", Issue: err.Error()}))
			return
		}
	}
	var userRef *uuid.UUID
	if strings.TrimSpace(req.UserRefID) != "" {
		u, err := httpx.ParseUUIDParam("userRefId", req.UserRefID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		userRef = &u
	}
	dto, err := h.store.UpdateAndEmit(r.Context(), scope, repository.UpdateEmployeeInput{
		ID:            id,
		RowVersion:    ver,
		FullName:      strings.TrimSpace(req.FullName),
		NationalID:    strings.TrimSpace(req.NationalID),
		DateOfBirth:   dob,
		Email:         strings.TrimSpace(req.Email),
		UserRefID:     userRef,
		CorrelationID: httpx.CorrelationUUID(r),
		UpdatedBy:     user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func (h *Handler) handleTerminateEmployee(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "hr:write")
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
	dto, err := h.store.TerminateAndEmit(r.Context(), scope, id, ver, user, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func (h *Handler) handleDeleteEmployee(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "hr:write")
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
	if err := h.store.Delete(r.Context(), scope, id, ver, user); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
