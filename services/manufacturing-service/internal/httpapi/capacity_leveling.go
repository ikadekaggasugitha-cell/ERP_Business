package httpapi

import (
	"math/big"
	"net/http"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/manufacturing-service/internal/manufacturingdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) workCenterCapacityLoad(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "manufacturing:read")
	if !ok {
		return
	}
	horizonDays := int64(5)
	if raw := strings.TrimSpace(r.URL.Query().Get("horizonDays")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > 90 {
			httpx.WriteError(w, r, httpx.BadRequest("horizonDays harus antara 1 dan 90"))
			return
		}
		horizonDays = int64(v)
	}

	wcs, _, err := s.repo.ListWorkCentersWithCount(r.Context(), scope, manufacturingdb.ListWorkCentersParams{Limit: 200, Offset: 0})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	steps, _, err := s.repo.ListRoutingStepsWithCount(r.Context(), scope, manufacturingdb.ListRoutingStepsParams{Limit: 500, Offset: 0})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	wos, _, err := s.repo.ListWithCount(r.Context(), scope, manufacturingdb.ListWorkOrdersParams{Limit: 500, Offset: 0})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}

	stepsByBom := make(map[uuid.UUID][]manufacturingdb.ListRoutingStepsRow)
	for _, st := range steps {
		stepsByBom[st.BomID] = append(stepsByBom[st.BomID], st)
	}

	loadHoursByWC := make(map[uuid.UUID]*big.Rat, len(wcs))
	activeWoCountByWC := make(map[uuid.UUID]int, len(wcs))
	sixty := big.NewRat(60, 1)

	for _, wo := range wos {
		if wo.Status != "Planned" && wo.Status != "Released" {
			continue
		}
		qty := platform.NumericToRat(wo.PlannedQty)
		if qty == nil || qty.Sign() <= 0 {
			continue
		}
		seenWC := make(map[uuid.UUID]bool)
		for _, st := range stepsByBom[wo.BomID] {
			setup := platform.NumericToRat(st.SetupMinutes)
			if setup == nil {
				setup = new(big.Rat)
			}
			run := platform.NumericToRat(st.RunMinutesPerUnit)
			if run == nil {
				run = new(big.Rat)
			}
			mins := new(big.Rat).Add(setup, new(big.Rat).Mul(run, qty))
			hrs := new(big.Rat).Quo(mins, sixty)
			cur, ok := loadHoursByWC[st.WorkCenterID]
			if !ok {
				cur = new(big.Rat)
				loadHoursByWC[st.WorkCenterID] = cur
			}
			cur.Add(cur, hrs)
			if !seenWC[st.WorkCenterID] {
				activeWoCountByWC[st.WorkCenterID]++
				seenWC[st.WorkCenterID] = true
			}
		}
	}

	horizonRat := big.NewRat(horizonDays, 1)
	hundred := big.NewRat(100, 1)
	items := make([]map[string]any, 0, len(wcs))
	overloadedCount := 0

	for _, wc := range wcs {
		capPerDay := platform.NumericToRat(wc.CapacityHoursPerDay)
		if capPerDay == nil {
			capPerDay = new(big.Rat)
		}
		totalCap := new(big.Rat).Mul(capPerDay, horizonRat)
		loadHrs := loadHoursByWC[wc.ID]
		if loadHrs == nil {
			loadHrs = new(big.Rat)
		}
		utilPct := new(big.Rat)
		if totalCap.Sign() > 0 {
			utilPct.Mul(new(big.Rat).Quo(loadHrs, totalCap), hundred)
		}
		overloaded := loadHrs.Cmp(totalCap) > 0
		if overloaded {
			overloadedCount++
		}
		rec := "Balanced"
		if overloaded {
			rec = "Shift excess load to next window"
		}
		items = append(items, map[string]any{
			"workCenterId":        wc.ID.String(),
			"code":                wc.Code,
			"name":                wc.Name,
			"horizonDays":         horizonDays,
			"capacityHoursPerDay": capPerDay.FloatString(2),
			"availableHours":      totalCap.FloatString(2),
			"requiredHours":       loadHrs.FloatString(2),
			"utilizationPct":      utilPct.FloatString(2),
			"activeWorkOrders":    activeWoCountByWC[wc.ID],
			"overloaded":          overloaded,
			"recommendation":      rec,
		})
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"horizonDays":     horizonDays,
		"overloadedCount": overloadedCount,
		"data":            items,
	})
}
