package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (h *Handler) handleListFreightOrders(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var st *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		st = &v
	}
	items, total, err := h.store.ListFreightOrders(r.Context(), scope, st, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: items,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (h *Handler) handleGetFreightOrder(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	dto, err := h.store.GetFreightOrder(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func (h *Handler) handleCreateFreightOrder(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	var req struct {
		FreightNo           string `json:"freightNo"`
		CarrierName         string `json:"carrierName"`
		VehicleNo           string `json:"vehicleNo"`
		DriverName          string `json:"driverName"`
		OriginWarehouseID   string `json:"originWarehouseId"`
		DestinationAddress  string `json:"destinationAddress"`
		DispatchDate        string `json:"dispatchDate"`
		ExpectedArrivalDate string `json:"expectedArrivalDate"`
		FreightCost         string `json:"freightCost"`
		CurrencyCode        string `json:"currencyCode"`
		Deliveries          []struct {
			DeliveryID   string `json:"deliveryId"`
			WeightKg     string `json:"weightKg"`
			PackageCount int32  `json:"packageCount"`
		} `json:"deliveries"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, h.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.FreightNo) == "" || strings.TrimSpace(req.CarrierName) == "" || strings.TrimSpace(req.DestinationAddress) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("freightNo, carrierName, dan destinationAddress wajib diisi"))
		return
	}
	dispatchDate := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if strings.TrimSpace(req.DispatchDate) != "" {
		parsed, err := platform.ParseDate(req.DispatchDate)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("dispatchDate harus YYYY-MM-DD"))
			return
		}
		dispatchDate = parsed
	}
	var expectedDate pgtype.Date
	if strings.TrimSpace(req.ExpectedArrivalDate) != "" {
		parsed, err := platform.ParseDate(req.ExpectedArrivalDate)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("expectedArrivalDate harus YYYY-MM-DD"))
			return
		}
		expectedDate = parsed
	}
	costRaw := strings.TrimSpace(req.FreightCost)
	if costRaw == "" {
		costRaw = "0"
	}
	costNum, err := platform.ParseNumeric(costRaw)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("freightCost tidak valid"))
		return
	}
	if rCost := platform.NumericToRat(costNum); rCost == nil || rCost.Sign() < 0 {
		httpx.WriteError(w, r, httpx.BadRequest("freightCost tidak boleh negatif"))
		return
	}
	curr := strings.ToUpper(strings.TrimSpace(req.CurrencyCode))
	if curr == "" {
		curr = "IDR"
	}
	var originWH *uuid.UUID
	if strings.TrimSpace(req.OriginWarehouseID) != "" {
		id, err := httpx.ParseUUIDParam("originWarehouseId", req.OriginWarehouseID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		originWH = &id
	}
	deliveries := make([]repository.FreightOrderDeliveryInput, 0, len(req.Deliveries))
	for _, dl := range req.Deliveries {
		did, err := httpx.ParseUUIDParam("deliveries[].deliveryId", dl.DeliveryID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		wRaw := strings.TrimSpace(dl.WeightKg)
		if wRaw == "" {
			wRaw = "0"
		}
		wNum, err := platform.ParseNumeric(wRaw)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("weightKg tidak valid"))
			return
		}
		pkg := dl.PackageCount
		if pkg <= 0 {
			pkg = 1
		}
		deliveries = append(deliveries, repository.FreightOrderDeliveryInput{
			DeliveryID:   did,
			WeightKg:     wNum,
			PackageCount: pkg,
		})
	}
	dto, err := h.store.CreateFreightOrder(r.Context(), scope, repository.CreateFreightOrderInput{
		OrganizationID:      scope[0],
		FreightNo:           strings.TrimSpace(req.FreightNo),
		CarrierName:         strings.TrimSpace(req.CarrierName),
		VehicleNo:           trimOptStr(req.VehicleNo),
		DriverName:          trimOptStr(req.DriverName),
		OriginWarehouseID:   originWH,
		DestinationAddress:  strings.TrimSpace(req.DestinationAddress),
		DispatchDate:        dispatchDate,
		ExpectedArrivalDate: expectedDate,
		FreightCost:         costNum,
		CurrencyCode:        curr,
		Deliveries:          deliveries,
		CreatedBy:           actor,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, h.idem, scope, idemKey, reqHash, http.StatusCreated, dto.RowVersion, dto)
}

func (h *Handler) handleDispatchFreightOrder(w http.ResponseWriter, r *http.Request) {
	h.transitionFreight(w, r, "Planned", "Dispatched")
}

func (h *Handler) handleInTransitFreightOrder(w http.ResponseWriter, r *http.Request) {
	h.transitionFreight(w, r, "Dispatched", "InTransit")
}

func (h *Handler) handleDeliverFreightOrder(w http.ResponseWriter, r *http.Request) {
	h.transitionFreight(w, r, "InTransit", "Delivered")
}

func (h *Handler) transitionFreight(w http.ResponseWriter, r *http.Request, fromStatus, toStatus string) {
	scope, actor, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	dto, err := h.store.TransitionFreightOrder(r.Context(), scope, id, fromStatus, toStatus, actor, uuid.New())
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, dto.RowVersion, dto)
}

func trimOptStr(s string) *string {
	t := strings.TrimSpace(s)
	if t == "" {
		return nil
	}
	return &t
}
