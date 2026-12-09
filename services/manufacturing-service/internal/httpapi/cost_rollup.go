package httpapi

import (
	"errors"
	"math/big"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/manufacturing-service/internal/manufacturingdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) bomCostRollup(w http.ResponseWriter, r *http.Request) {
	if err := httpx.RequirePermission(r, "manufacturing:read"); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	bomID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		LotSize        string            `json:"lotSize"`
		ComponentCosts map[string]string `json:"componentCosts,omitempty"`
	}
	if r.ContentLength > 0 {
		if err := httpx.DecodeJSON(w, r, &req); err != nil {
			httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
			return
		}
	}
	lotRaw := strings.TrimSpace(req.LotSize)
	if lotRaw == "" {
		lotRaw = "1"
	}
	lotNum, err := platform.ParseNumeric(lotRaw)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("lotSize tidak valid"))
		return
	}
	lotRat := platform.NumericToRat(lotNum)
	if lotRat == nil || lotRat.Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("lotSize harus > 0"))
		return
	}

	bom, err := s.repo.GetBOM(r.Context(), scope, bomID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("BOM tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	steps, _, err := s.repo.ListRoutingStepsWithCount(r.Context(), scope, manufacturingdb.ListRoutingStepsParams{
		Limit:  200,
		Offset: 0,
		BomID:  &bomID,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	wcs, _, err := s.repo.ListWorkCentersWithCount(r.Context(), scope, manufacturingdb.ListWorkCentersParams{
		Limit:  200,
		Offset: 0,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	wcMap := make(map[uuid.UUID]manufacturingdb.ListWorkCentersRow, len(wcs))
	for _, wc := range wcs {
		wcMap[wc.ID] = wc
	}

	matCost := new(big.Rat)
	matLines := make([]map[string]any, 0, len(bom.Lines))
	for _, bl := range bom.Lines {
		qtyRat := platform.NumericToRat(bl.Quantity)
		if qtyRat == nil {
			qtyRat = new(big.Rat)
		}
		unitCostRat := big.NewRat(1, 1)
		if rawUC, ok := req.ComponentCosts[bl.ComponentItemID.String()]; ok && strings.TrimSpace(rawUC) != "" {
			ucNum, err := platform.ParseNumeric(strings.TrimSpace(rawUC))
			if err != nil {
				httpx.WriteError(w, r, httpx.BadRequest("componentCosts tidak valid"))
				return
			}
			if uc := platform.NumericToRat(ucNum); uc != nil && uc.Sign() >= 0 {
				unitCostRat = uc
			}
		}
		lineCost := new(big.Rat).Mul(qtyRat, unitCostRat)
		matCost.Add(matCost, lineCost)
		matLines = append(matLines, map[string]any{
			"componentItemId": bl.ComponentItemID.String(),
			"qtyPerUnit":      qtyRat.FloatString(4),
			"unitCost":        unitCostRat.FloatString(4),
			"extendedCost":    lineCost.FloatString(4),
		})
	}

	convCost := new(big.Rat)
	sixty := big.NewRat(60, 1)
	rtLines := make([]map[string]any, 0, len(steps))
	for _, st := range steps {
		wc := wcMap[st.WorkCenterID]
		rate := platform.NumericToRat(wc.HourlyRate)
		if rate == nil {
			rate = new(big.Rat)
		}
		setup := platform.NumericToRat(st.SetupMinutes)
		if setup == nil {
			setup = new(big.Rat)
		}
		run := platform.NumericToRat(st.RunMinutesPerUnit)
		if run == nil {
			run = new(big.Rat)
		}
		setupPerUnit := new(big.Rat).Quo(setup, lotRat)
		totalMinsPerUnit := new(big.Rat).Add(setupPerUnit, run)
		hoursPerUnit := new(big.Rat).Quo(totalMinsPerUnit, sixty)
		stepCost := new(big.Rat).Mul(hoursPerUnit, rate)
		convCost.Add(convCost, stepCost)
		rtLines = append(rtLines, map[string]any{
			"stepNo":            st.StepNo,
			"operationName":     st.OperationName,
			"workCenterCode":    wc.Code,
			"hourlyRate":        rate.FloatString(4),
			"setupMinutes":      setup.FloatString(2),
			"runMinutesPerUnit": run.FloatString(2),
			"costPerUnit":       stepCost.FloatString(4),
		})
	}

	totalStdUnit := new(big.Rat).Add(matCost, convCost)
	lotTotal := new(big.Rat).Mul(totalStdUnit, lotRat)

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"bomId":                    bom.Header.ID.String(),
		"bomCode":                  bom.Header.Code,
		"lotSize":                  lotRat.FloatString(4),
		"materialCostPerUnit":      matCost.FloatString(4),
		"conversionCostPerUnit":    convCost.FloatString(4),
		"totalStandardCostPerUnit": totalStdUnit.FloatString(4),
		"lotTotalCost":             lotTotal.FloatString(4),
		"materialLines":            matLines,
		"routingLines":             rtLines,
	})
}
