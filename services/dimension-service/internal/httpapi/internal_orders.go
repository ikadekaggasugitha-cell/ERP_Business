package httpapi

import (
	"math/big"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/dimension-service/internal/dimensiondb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type internalOrderDTO struct {
	ID                      string `json:"id"`
	OrganizationID          string `json:"organizationId"`
	OrderNo                 string `json:"orderNo"`
	Name                    string `json:"name"`
	OrderType               string `json:"orderType"`
	ResponsibleCostCenterID string `json:"responsibleCostCenterId,omitempty"`
	BudgetAmount            string `json:"budgetAmount"`
	ActualAmount            string `json:"actualAmount"`
	UtilizationPct          string `json:"utilizationPct"`
	Status                  string `json:"status"`
	RowVersion              int32  `json:"rowVersion"`
}

func validInternalOrderType(t string) bool {
	switch t {
	case "Event", "R&D", "CapEx", "Maintenance", "Campaign":
		return true
	}
	return false
}

func toInternalOrderDTO(r dimensiondb.CreateInternalOrderRow) internalOrderDTO {
	utilPct := "0.00"
	bRat := platform.NumericToRat(r.BudgetAmount)
	aRat := platform.NumericToRat(r.ActualAmount)
	if bRat != nil && bRat.Sign() > 0 && aRat != nil {
		pct := new(big.Rat).Mul(new(big.Rat).Quo(aRat, bRat), big.NewRat(100, 1))
		utilPct = pct.FloatString(2)
	}
	dto := internalOrderDTO{
		ID:             r.ID.String(),
		OrganizationID: r.OrganizationID.String(),
		OrderNo:        r.OrderNo,
		Name:           r.Name,
		OrderType:      r.OrderType,
		BudgetAmount:   platform.FormatNumeric(r.BudgetAmount, 4),
		ActualAmount:   platform.FormatNumeric(r.ActualAmount, 4),
		UtilizationPct: utilPct,
		Status:         r.Status,
		RowVersion:     r.RowVersion,
	}
	if r.ResponsibleCostCenterID != nil {
		dto.ResponsibleCostCenterID = r.ResponsibleCostCenterID.String()
	}
	return dto
}

func (s *Server) listInternalOrders(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "dimension:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var st *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		st = &v
	}
	rows, total, err := s.repo.ListInternalOrders(r.Context(), scope, st, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]internalOrderDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toInternalOrderDTO(dimensiondb.CreateInternalOrderRow(row)))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createInternalOrder(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "dimension:write")
	if !ok {
		return
	}
	var req struct {
		OrderNo                 string  `json:"orderNo"`
		Name                    string  `json:"name"`
		OrderType               string  `json:"orderType"`
		ResponsibleCostCenterID *string `json:"responsibleCostCenterId"`
		BudgetAmount            string  `json:"budgetAmount"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.OrderNo) == "" || strings.TrimSpace(req.Name) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("orderNo dan name wajib diisi"))
		return
	}
	ot := strings.TrimSpace(req.OrderType)
	if ot == "" {
		ot = "Event"
	}
	if !validInternalOrderType(ot) {
		httpx.WriteError(w, r, httpx.BadRequest("orderType harus Event, R&D, CapEx, Maintenance, atau Campaign"))
		return
	}
	bRaw := strings.TrimSpace(req.BudgetAmount)
	if bRaw == "" {
		bRaw = "0"
	}
	bNum, err := platform.ParseNumeric(bRaw)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("budgetAmount tidak valid"))
		return
	}
	var ccID *uuid.UUID
	if req.ResponsibleCostCenterID != nil && strings.TrimSpace(*req.ResponsibleCostCenterID) != "" {
		parsed, err := httpx.ParseUUIDParam("responsibleCostCenterId", *req.ResponsibleCostCenterID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		ccID = &parsed
	}
	out, err := s.repo.CreateInternalOrder(r.Context(), scope, dimensiondb.CreateInternalOrderParams{
		OrganizationID:          scope[0],
		OrderNo:                 strings.TrimSpace(req.OrderNo),
		Name:                    strings.TrimSpace(req.Name),
		OrderType:               ot,
		ResponsibleCostCenterID: ccID,
		BudgetAmount:            bNum,
		CreatedBy:               user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, out.RowVersion, toInternalOrderDTO(out))
}

func (s *Server) postInternalOrderCost(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "dimension:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		Amount string `json:"amount"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	amtNum, err := platform.ParseNumeric(req.Amount)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("amount tidak valid"))
		return
	}
	if aRat := platform.NumericToRat(amtNum); aRat == nil || aRat.Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("amount harus > 0"))
		return
	}
	out, err := s.repo.PostInternalOrderCost(r.Context(), scope, id, amtNum, user)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, out.RowVersion, toInternalOrderDTO(dimensiondb.CreateInternalOrderRow(out)))
}

func (s *Server) settleInternalOrder(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "dimension:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := s.repo.SettleInternalOrder(r.Context(), scope, id, user, uuid.New())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, out.RowVersion, toInternalOrderDTO(dimensiondb.CreateInternalOrderRow(out)))
}
