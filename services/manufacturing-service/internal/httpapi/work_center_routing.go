package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/manufacturing-service/internal/manufacturingdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type workCenterCreateReq struct {
	Code                string `json:"code"`
	Name                string `json:"name"`
	CapacityHoursPerDay string `json:"capacityHoursPerDay"`
	HourlyRate          string `json:"hourlyRate"`
	IsActive            *bool  `json:"isActive,omitempty"`
}

type workCenterDTO struct {
	ID                  string `json:"id"`
	Code                string `json:"code"`
	Name                string `json:"name"`
	CapacityHoursPerDay string `json:"capacityHoursPerDay"`
	HourlyRate          string `json:"hourlyRate"`
	IsActive            bool   `json:"isActive"`
	RowVersion          int32  `json:"rowVersion"`
}

type routingStepCreateReq struct {
	BomID             string `json:"bomId"`
	StepNo            int32  `json:"stepNo"`
	WorkCenterID      string `json:"workCenterId"`
	OperationName     string `json:"operationName"`
	SetupMinutes      string `json:"setupMinutes"`
	RunMinutesPerUnit string `json:"runMinutesPerUnit"`
}

type routingStepDTO struct {
	ID                string `json:"id"`
	BomID             string `json:"bomId"`
	StepNo            int32  `json:"stepNo"`
	WorkCenterID      string `json:"workCenterId"`
	OperationName     string `json:"operationName"`
	SetupMinutes      string `json:"setupMinutes"`
	RunMinutesPerUnit string `json:"runMinutesPerUnit"`
	RowVersion        int32  `json:"rowVersion"`
}

func (s *Server) listWorkCenters(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "manufacturing:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListWorkCentersWithCount(r.Context(), scope, manufacturingdb.ListWorkCentersParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]workCenterDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, workCenterDTO{
			ID:                  row.ID.String(),
			Code:                row.Code,
			Name:                row.Name,
			CapacityHoursPerDay: platform.FormatNumeric(row.CapacityHoursPerDay, 2),
			HourlyRate:          platform.FormatNumeric(row.HourlyRate, 4),
			IsActive:            row.IsActive,
			RowVersion:          row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createWorkCenter(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "manufacturing:write")
	if !ok {
		return
	}
	var req workCenterCreateReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.Name) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code dan name work center wajib diisi"))
		return
	}
	capRaw := strings.TrimSpace(req.CapacityHoursPerDay)
	if capRaw == "" {
		capRaw = "8"
	}
	capNum, err := platform.ParseNumeric(capRaw)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("capacityHoursPerDay tidak valid"))
		return
	}
	if capRat := platform.NumericToRat(capNum); capRat == nil || capRat.Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("capacityHoursPerDay harus > 0"))
		return
	}
	rateRaw := strings.TrimSpace(req.HourlyRate)
	if rateRaw == "" {
		rateRaw = "0"
	}
	rateNum, err := platform.ParseNumeric(rateRaw)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("hourlyRate tidak valid"))
		return
	}
	if rRat := platform.NumericToRat(rateNum); rRat == nil || rRat.Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("hourlyRate tidak boleh negatif"))
		return
	}
	active := true
	if req.IsActive != nil {
		active = *req.IsActive
	}
	created, err := s.repo.CreateWorkCenter(r.Context(), scope, manufacturingdb.CreateWorkCenterParams{
		OrganizationID:      scope[0],
		Code:                strings.TrimSpace(req.Code),
		Name:                strings.TrimSpace(req.Name),
		CapacityHoursPerDay: capNum,
		HourlyRate:          rateNum,
		IsActive:            active,
		CreatedBy:           user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, workCenterDTO{
		ID:                  created.ID.String(),
		Code:                created.Code,
		Name:                created.Name,
		CapacityHoursPerDay: platform.FormatNumeric(created.CapacityHoursPerDay, 2),
		HourlyRate:          platform.FormatNumeric(created.HourlyRate, 4),
		IsActive:            created.IsActive,
		RowVersion:          created.RowVersion,
	})
}

func (s *Server) deleteWorkCenter(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "manufacturing:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	n, err := s.repo.DeleteWorkCenter(r.Context(), scope, id, user)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.NotFound("work center tidak ditemukan"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) listRoutings(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "manufacturing:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var bomPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("bomId")); raw != "" {
		parsed, err := httpx.ParseUUIDParam("bomId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		bomPtr = &parsed
	}
	rows, total, err := s.repo.ListRoutingStepsWithCount(r.Context(), scope, manufacturingdb.ListRoutingStepsParams{
		Limit:  limit,
		Offset: offset,
		BomID:  bomPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]routingStepDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, routingStepDTO{
			ID:                row.ID.String(),
			BomID:             row.BomID.String(),
			StepNo:            row.StepNo,
			WorkCenterID:      row.WorkCenterID.String(),
			OperationName:     row.OperationName,
			SetupMinutes:      platform.FormatNumeric(row.SetupMinutes, 2),
			RunMinutesPerUnit: platform.FormatNumeric(row.RunMinutesPerUnit, 2),
			RowVersion:        row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createRoutingStep(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "manufacturing:write")
	if !ok {
		return
	}
	var req routingStepCreateReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	bomID, err := httpx.ParseUUIDParam("bomId", req.BomID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	wcID, err := httpx.ParseUUIDParam("workCenterId", req.WorkCenterID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if req.StepNo <= 0 || strings.TrimSpace(req.OperationName) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("stepNo (>0) dan operationName wajib diisi"))
		return
	}
	setupRaw := strings.TrimSpace(req.SetupMinutes)
	if setupRaw == "" {
		setupRaw = "0"
	}
	setupNum, err := platform.ParseNumeric(setupRaw)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("setupMinutes tidak valid"))
		return
	}
	runRaw := strings.TrimSpace(req.RunMinutesPerUnit)
	if runRaw == "" {
		runRaw = "0"
	}
	runNum, err := platform.ParseNumeric(runRaw)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("runMinutesPerUnit tidak valid"))
		return
	}
	created, err := s.repo.CreateRoutingStep(r.Context(), scope, manufacturingdb.CreateRoutingStepParams{
		OrganizationID:    scope[0],
		BomID:             bomID,
		StepNo:            req.StepNo,
		WorkCenterID:      wcID,
		OperationName:     strings.TrimSpace(req.OperationName),
		SetupMinutes:      setupNum,
		RunMinutesPerUnit: runNum,
		CreatedBy:         user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, routingStepDTO{
		ID:                created.ID.String(),
		BomID:             created.BomID.String(),
		StepNo:            created.StepNo,
		WorkCenterID:      created.WorkCenterID.String(),
		OperationName:     created.OperationName,
		SetupMinutes:      platform.FormatNumeric(created.SetupMinutes, 2),
		RunMinutesPerUnit: platform.FormatNumeric(created.RunMinutesPerUnit, 2),
		RowVersion:        created.RowVersion,
	})
}

func (s *Server) deleteRoutingStep(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "manufacturing:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	n, err := s.repo.DeleteRoutingStep(r.Context(), scope, id, user)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.NotFound("routing step tidak ditemukan"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
