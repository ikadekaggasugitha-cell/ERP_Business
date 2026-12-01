package httpapi

import (
	"encoding/json"
	"errors"
	"math/big"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/manufacturing-service/internal/manufacturingdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) releaseWO(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "manufacturing:write"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	user, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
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
	wo, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("work order tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	payload, _ := json.Marshal(map[string]any{
		"woNo":          wo.WoNo,
		"productItemId": wo.ProductItemID.String(),
		"bomId":         wo.BomID.String(),
		"plannedQty":    platform.FormatNumeric(wo.PlannedQty, 4),
		"status":        "Released",
	})
	ev := manufacturingdb.InsertOutboxParams{
		AggregateType:  "WorkOrder",
		AggregateID:    wo.ID,
		EventType:      "manufacturing.workorder.released",
		Payload:        payload,
		OrganizationID: wo.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	}
	newVer, n, err := s.repo.ReleaseAndEmit(r.Context(), scope, manufacturingdb.ReleaseWorkOrderParams{
		ID:         id,
		RowVersion: rowVer,
		UpdatedBy:  &user,
	}, ev)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau status bukan Planned"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, woDTO{
		ID:         id.String(),
		WoNo:       wo.WoNo,
		Status:     "Released",
		RowVersion: newVer,
	})
}

func (s *Server) completeWO(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "manufacturing:write"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	user, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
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
	var req completeReq
	if err := httpx.DecodeOptionalJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	wo, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("work order tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	produced := wo.PlannedQty
	if strings.TrimSpace(req.ProducedQty) != "" {
		produced, err = platform.ParseNumeric(req.ProducedQty)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("producedQty tidak valid"))
			return
		}
		if pr := platform.NumericToRat(produced); pr == nil || pr.Sign() <= 0 {
			httpx.WriteError(w, r, httpx.BadRequest("producedQty harus > 0"))
			return
		}
	}
	prodRat := platform.NumericToRat(produced)
	if prodRat == nil {
		prodRat = big.NewRat(1, 1)
	}
	unitCostRat := new(big.Rat)
	if strings.TrimSpace(req.UnitCost) != "" {
		ucNum, err := platform.ParseNumeric(req.UnitCost)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("unitCost tidak valid"))
			return
		}
		ucRat := platform.NumericToRat(ucNum)
		if ucRat == nil || ucRat.Sign() < 0 {
			httpx.WriteError(w, r, httpx.BadRequest("unitCost tidak boleh negatif"))
			return
		}
		unitCostRat = ucRat
	}
	var bomLinesPayload []map[string]any
	bomQtySum := new(big.Rat)
	if bomDetail, err := s.repo.GetBOM(r.Context(), scope, wo.BomID); err == nil {
		bomLinesPayload = make([]map[string]any, 0, len(bomDetail.Lines))
		for _, bl := range bomDetail.Lines {
			lr := platform.NumericToRat(bl.Quantity)
			if lr == nil || lr.Sign() <= 0 {
				continue
			}
			bomQtySum.Add(bomQtySum, lr)
			scaled := new(big.Rat).Mul(lr, prodRat)
			scaledNum, _ := platform.RatToNumeric(scaled, 4)
			bomLinesPayload = append(bomLinesPayload, map[string]any{
				"componentItemId": bl.ComponentItemID.String(),
				"quantity":        platform.FormatNumeric(scaledNum, 4),
				"uom":             bl.Uom,
			})
		}
	}
	if unitCostRat.Sign() == 0 {
		if bomQtySum.Sign() > 0 {
			unitCostRat = bomQtySum
		} else {
			unitCostRat = big.NewRat(1, 1)
		}
	}
	totalCostRat := new(big.Rat).Mul(unitCostRat, prodRat)
	unitCostNum, _ := platform.RatToNumeric(unitCostRat, 4)
	totalCostNum, _ := platform.RatToNumeric(totalCostRat, 4)
	evMap := map[string]any{
		"woNo":          wo.WoNo,
		"productItemId": wo.ProductItemID.String(),
		"bomId":         wo.BomID.String(),
		"plannedQty":    platform.FormatNumeric(wo.PlannedQty, 4),
		"producedQty":   platform.FormatNumeric(produced, 4),
		"unitCost":      platform.FormatNumeric(unitCostNum, 4),
		"totalCost":     platform.FormatNumeric(totalCostNum, 4),
		"bomLines":      bomLinesPayload,
		"status":        "Completed",
	}
	if wh := strings.TrimSpace(req.WarehouseID); wh != "" {
		if _, err := httpx.ParseUUIDParam("warehouseId", wh); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		evMap["warehouseId"] = wh
	}
	payload, _ := json.Marshal(evMap)
	ev := manufacturingdb.InsertOutboxParams{
		AggregateType:  "WorkOrder",
		AggregateID:    wo.ID,
		EventType:      "manufacturing.workorder.completed",
		Payload:        payload,
		OrganizationID: wo.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	}
	newVer, n, err := s.repo.CompleteAndEmit(r.Context(), scope, manufacturingdb.CompleteWorkOrderParams{
		ID:          id,
		RowVersion:  rowVer,
		ProducedQty: produced,
		UpdatedBy:   &user,
	}, ev)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau status belum Released"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, woDTO{
		ID:          id.String(),
		WoNo:        wo.WoNo,
		ProducedQty: platform.FormatNumeric(produced, 4),
		Status:      "Completed",
		RowVersion:  newVer,
	})
}
