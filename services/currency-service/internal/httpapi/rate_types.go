package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/currency-service/internal/currencydb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type rateTypeReq struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

type rateTypeResp struct {
	ID         uuid.UUID `json:"id"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	RowVersion int32     `json:"rowVersion"`
}

func (s *Server) listRateTypes(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "currency:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)

	rows, total, err := s.repo.ListExchangeRateTypes(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	data := make([]rateTypeResp, 0, len(rows))
	for _, row := range rows {
		data = append(data, rateTypeResp{
			ID:         row.ID,
			Code:       row.Code,
			Name:       row.Name,
			RowVersion: row.RowVersion,
		})
	}

	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: data,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createRateType(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "currency:write")
	if !ok {
		return
	}
	var req rateTypeReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	req.Code = strings.ToUpper(strings.TrimSpace(req.Code))
	if req.Code == "" {
		httpx.WriteError(w, r, httpx.BadRequest("exchange rate type code is required"))
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("exchange rate type name is required"))
		return
	}

	created, err := s.repo.CreateExchangeRateType(r.Context(), scope, currencydb.CreateExchangeRateTypeParams{
		OrganizationID: scope[0],
		Code:           req.Code,
		Name:           strings.TrimSpace(req.Name),
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	dto := rateTypeResp{
		ID:         created.ID,
		Code:       req.Code,
		Name:       strings.TrimSpace(req.Name),
		RowVersion: created.RowVersion,
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, dto)
}

func (s *Server) getRateType(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "currency:read")
	if !ok {
		return
	}
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("invalid exchange rate type id"))
		return
	}

	row, err := s.repo.GetExchangeRateType(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}

	httpx.WriteIDResponse(w, http.StatusOK, row.RowVersion, rateTypeResp{
		ID:         row.ID,
		Code:       row.Code,
		Name:       row.Name,
		RowVersion: row.RowVersion,
	})
}
