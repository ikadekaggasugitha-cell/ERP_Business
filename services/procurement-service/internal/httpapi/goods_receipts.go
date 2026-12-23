package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/procurementdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) receivePO(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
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
	var req receiveReq
	if err := httpx.DecodeOptionalJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	detail, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("purchase order tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}

	var whID uuid.UUID
	explicitWH := false
	if strings.TrimSpace(req.WarehouseID) != "" {
		if whID, err = httpx.ParseUUIDParam("warehouseId", req.WarehouseID); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		if whID == detail.Header.OrganizationID || whID == platform.SystemOrgID {
			httpx.WriteError(w, r, httpx.BadRequest("warehouseId tidak valid"))
			return
		}
		explicitWH = true
	} else {
		// Deterministic non-org fallback for NOT NULL gr.warehouse_id; omitted from outbox so inventory-service resolves default warehouse.
		whID = uuid.NewSHA1(uuid.NameSpaceOID, []byte("default-warehouse:"+detail.Header.OrganizationID.String()))
	}
	recDate := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if strings.TrimSpace(req.ReceiptDate) != "" {
		if recDate, err = platform.ParseDate(req.ReceiptDate); err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("receiptDate harus YYYY-MM-DD"))
			return
		}
	}
	grNo := httpx.DefaultString(req.GrNo, "GR-"+detail.Header.PoNo)
	corrID := httpx.CorrelationUUID(r)
	grArg := procurementdb.CreateGoodsReceiptParams{
		OrganizationID:  detail.Header.OrganizationID,
		GrNo:            grNo,
		PurchaseOrderID: detail.Header.ID,
		WarehouseID:     whID,
		ReceiptDate:     recDate,
		Status:          "Received",
		CorrelationID:   corrID,
		CreatedBy:       user,
	}
	buildOutbox := func(lines []procurementdb.ListPurchaseOrderLinesRow, gr procurementdb.CreateGoodsReceiptRow) (procurementdb.InsertOutboxParams, error) {
		evLines := make([]map[string]any, 0, len(lines))
		for _, l := range lines {
			evLines = append(evLines, map[string]any{
				"lineNo":    l.LineNo,
				"itemId":    l.ItemID.String(),
				"qty":       platform.FormatNumeric(l.OrderQty, 4),
				"unitPrice": platform.FormatNumeric(l.UnitPrice, 4),
			})
		}
		evMap := map[string]any{
			"poNo":         detail.Header.PoNo,
			"vendorId":     detail.Header.VendorID.String(),
			"currencyCode": detail.Header.CurrencyCode,
			"exchangeRate": platform.FormatNumeric(detail.Header.ExchangeRate, 8),
			"grId":         gr.ID.String(),
			"grNo":         gr.GrNo,
			"amount":       platform.FormatNumeric(detail.Header.TotalAmount, 4),
			"status":       "Received",
			"lines":        evLines,
		}
		if explicitWH {
			evMap["warehouseId"] = whID.String()
		}
		payload, _ := json.Marshal(evMap)
		return procurementdb.InsertOutboxParams{
			AggregateType:  "PurchaseOrder",
			AggregateID:    detail.Header.ID,
			EventType:      "procurement.goods.received",
			Payload:        payload,
			OrganizationID: detail.Header.OrganizationID,
			CorrelationID:  corrID,
		}, nil
	}

	newVer, grRow, n, err := s.repo.ReceiveAndEmit(r.Context(), scope, procurementdb.ReceivePurchaseOrderParams{
		ID:         id,
		RowVersion: rowVer,
		UpdatedBy:  &user,
	}, grArg, buildOutbox)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "nomor goods receipt sudah dipakai"))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau status bukan Approved"))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, poDTO{
		ID:         id.String(),
		PoNo:       detail.Header.PoNo,
		Status:     "Received",
		RowVersion: newVer,
		GrID:       grRow.ID.String(),
		GrNo:       grRow.GrNo,
	})
}

func (s *Server) listGRs(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "procurement:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListGoodsReceiptsWithCount(r.Context(), scope, procurementdb.ListGoodsReceiptsParams{
		Limit:  limit,
		Offset: offset,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]grDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, grDTO{
			ID:              row.ID.String(),
			GrNo:            row.GrNo,
			PurchaseOrderID: row.PurchaseOrderID.String(),
			WarehouseID:     row.WarehouseID.String(),
			ReceiptDate:     platform.FormatDate(row.ReceiptDate),
			Status:          row.Status,
			RowVersion:      row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getGR(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "procurement:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	detail, err := s.repo.GetGoodsReceipt(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("goods receipt tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	lines := make([]grLineDTO, 0, len(detail.Lines))
	for _, l := range detail.Lines {
		lines = append(lines, grLineDTO{
			ID:          l.ID.String(),
			PoLineID:    l.PoLineID.String(),
			LineNo:      l.LineNo,
			ReceivedQty: platform.FormatNumeric(l.ReceivedQty, 4),
		})
	}
	httpx.WriteIDResponse(w, http.StatusOK, detail.Header.RowVersion, grDTO{
		ID:              detail.Header.ID.String(),
		GrNo:            detail.Header.GrNo,
		PurchaseOrderID: detail.Header.PurchaseOrderID.String(),
		WarehouseID:     detail.Header.WarehouseID.String(),
		ReceiptDate:     platform.FormatDate(detail.Header.ReceiptDate),
		Status:          detail.Header.Status,
		RowVersion:      detail.Header.RowVersion,
		Lines:           lines,
	})
}
