package httpapi

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/sales-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (h *Handler) handleCreateDelivery(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "sales:write")
	if !ok {
		return
	}
	soID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		DeliveryNo   string `json:"deliveryNo"`
		WarehouseID  string `json:"warehouseId"`
		DeliveryDate string `json:"deliveryDate"`
	}
	if err := httpx.DecodeOptionalJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var whID uuid.UUID
	if strings.TrimSpace(req.WarehouseID) != "" {
		whID, err = httpx.ParseUUIDParam("warehouseId", req.WarehouseID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
	}
	var delDate pgtype.Date
	if strings.TrimSpace(req.DeliveryDate) != "" {
		delDate, err = platform.ParseDate(req.DeliveryDate)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("deliveryDate harus YYYY-MM-DD", httpx.Detail{Field: "deliveryDate", Issue: err.Error()}))
			return
		}
	}
	detail, err := h.store.CreateDelivery(r.Context(), scope, repository.CreateDeliveryInput{
		SalesOrderID:  soID,
		RowVersion:    ver,
		DeliveryNo:    strings.TrimSpace(req.DeliveryNo),
		WarehouseID:   whID,
		DeliveryDate:  delDate,
		CorrelationID: httpx.CorrelationUUID(r),
		UpdatedBy:     user,
	})
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusCreated, detail.Header.RowVersion, toDeliveryResp(detail))
}

func (h *Handler) handleGetDelivery(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	detail, err := h.store.GetDelivery(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, detail.Header.RowVersion, toDeliveryResp(detail))
}

func (h *Handler) handleListDeliveries(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "sales:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := h.store.ListDeliveriesWithCount(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out := make([]map[string]any, 0, len(rows))
	for _, row := range rows {
		out = append(out, map[string]any{
			"id":             row.ID.String(),
			"organizationId": row.OrganizationID.String(),
			"deliveryNo":     row.DeliveryNo,
			"salesOrderId":   row.SalesOrderID.String(),
			"warehouseId":    row.WarehouseID.String(),
			"deliveryDate":   platform.FormatDate(row.DeliveryDate),
			"status":         row.Status,
			"rowVersion":     row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}
