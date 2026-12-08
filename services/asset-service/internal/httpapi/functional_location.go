package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/asset-service/internal/astdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type functionalLocationDTO struct {
	ID               uuid.UUID  `json:"id"`
	OrganizationID   uuid.UUID  `json:"organizationId"`
	Code             string     `json:"code"`
	Name             string     `json:"name"`
	ParentLocationID *uuid.UUID `json:"parentLocationId,omitempty"`
	PlantOrgID       *uuid.UUID `json:"plantOrgId,omitempty"`
	Status           string     `json:"status"`
	RowVersion       int32      `json:"rowVersion"`
}

func (s *Server) listFunctionalLocations(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "asset:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.store.ListFunctionalLocations(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]functionalLocationDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, functionalLocationDTO{
			ID:               row.ID,
			OrganizationID:   row.OrganizationID,
			Code:             row.Code,
			Name:             row.Name,
			ParentLocationID: row.ParentLocationID,
			PlantOrgID:       row.PlantOrgID,
			Status:           row.Status,
			RowVersion:       row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createFunctionalLocation(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "asset:write")
	if !ok {
		return
	}
	var req struct {
		Code             string  `json:"code"`
		Name             string  `json:"name"`
		ParentLocationID *string `json:"parentLocationId"`
		PlantOrgID       *string `json:"plantOrgId"`
		Status           string  `json:"status"`
	}
	idemKey, idemHash, release, handled := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()

	if strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.Name) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code and name are required"))
		return
	}
	st := strings.TrimSpace(req.Status)
	if st == "" {
		st = "Active"
	}
	if st != "Active" && st != "Inactive" {
		httpx.WriteError(w, r, httpx.BadRequest("status must be Active or Inactive"))
		return
	}
	var parentID *uuid.UUID
	if req.ParentLocationID != nil && strings.TrimSpace(*req.ParentLocationID) != "" {
		p, err := httpx.ParseUUIDParam("parentLocationId", *req.ParentLocationID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		parentID = &p
	}
	var plantID *uuid.UUID
	if req.PlantOrgID != nil && strings.TrimSpace(*req.PlantOrgID) != "" {
		p, err := httpx.ParseUUIDParam("plantOrgId", *req.PlantOrgID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		plantID = &p
	}
	out, err := s.store.CreateFunctionalLocation(r.Context(), scope, astdb.CreateFunctionalLocationParams{
		OrganizationID:   scope[0],
		Code:             strings.TrimSpace(req.Code),
		Name:             strings.TrimSpace(req.Name),
		ParentLocationID: parentID,
		PlantOrgID:       plantID,
		Status:           st,
		CreatedBy:        user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusCreated, out.RowVersion, functionalLocationDTO{
		ID:               out.ID,
		OrganizationID:   scope[0],
		Code:             out.Code,
		Name:             out.Name,
		ParentLocationID: out.ParentLocationID,
		PlantOrgID:       out.PlantOrgID,
		Status:           out.Status,
		RowVersion:       out.RowVersion,
	})
}
