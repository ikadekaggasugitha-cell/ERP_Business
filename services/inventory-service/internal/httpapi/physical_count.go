package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/inventorydb"
	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type physicalCountCreateReq struct {
	CountNo     string   `json:"countNo"`
	WarehouseID string   `json:"warehouseId"`
	CountDate   string   `json:"countDate"`
	Notes       string   `json:"notes,omitempty"`
	ItemIDs     []string `json:"itemIds,omitempty"`
}

type physicalCountLineReq struct {
	ItemID     string `json:"itemId"`
	CountedQty string `json:"countedQty"`
}

type physicalCountLinesUpdateReq struct {
	Lines []physicalCountLineReq `json:"lines"`
}

type physicalCountLineDTO struct {
	ID          string `json:"id"`
	ItemID      string `json:"itemId"`
	SystemQty   string `json:"systemQty"`
	CountedQty  string `json:"countedQty"`
	VarianceQty string `json:"varianceQty"`
	RowVersion  int32  `json:"rowVersion"`
}

type physicalCountDTO struct {
	ID          string                 `json:"id"`
	CountNo     string                 `json:"countNo"`
	WarehouseID string                 `json:"warehouseId"`
	CountDate   string                 `json:"countDate"`
	Status      string                 `json:"status"`
	Notes       string                 `json:"notes,omitempty"`
	RowVersion  int32                  `json:"rowVersion"`
	Lines       []physicalCountLineDTO `json:"lines,omitempty"`
}

func toPhysicalCountDTO(detail repository.PhysicalCountDetail) physicalCountDTO {
	dto := physicalCountDTO{
		ID:          detail.Header.ID.String(),
		CountNo:     detail.Header.CountNo,
		WarehouseID: detail.Header.WarehouseID.String(),
		CountDate:   platform.FormatDate(detail.Header.CountDate),
		Status:      detail.Header.Status,
		RowVersion:  detail.Header.RowVersion,
		Lines:       make([]physicalCountLineDTO, 0, len(detail.Lines)),
	}
	if detail.Header.Notes != nil {
		dto.Notes = *detail.Header.Notes
	}
	for _, l := range detail.Lines {
		dto.Lines = append(dto.Lines, physicalCountLineDTO{
			ID:          l.ID.String(),
			ItemID:      l.ItemID.String(),
			SystemQty:   platform.FormatNumeric(l.SystemQty, 4),
			CountedQty:  platform.FormatNumeric(l.CountedQty, 4),
			VarianceQty: platform.FormatNumeric(l.VarianceQty, 4),
			RowVersion:  l.RowVersion,
		})
	}
	return dto
}

func (s *Server) createPhysicalCount(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	var req physicalCountCreateReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.CountNo) == "" || strings.TrimSpace(req.WarehouseID) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("countNo dan warehouseId wajib diisi"))
		return
	}
	whID, err := httpx.ParseUUIDParam("warehouseId", req.WarehouseID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	countDate := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if strings.TrimSpace(req.CountDate) != "" {
		parsed, err := platform.ParseDate(req.CountDate)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("countDate harus YYYY-MM-DD"))
			return
		}
		countDate = parsed
	}
	itemIDs := make([]uuid.UUID, 0, len(req.ItemIDs))
	for _, raw := range req.ItemIDs {
		id, err := httpx.ParseUUIDParam("itemIds[]", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		itemIDs = append(itemIDs, id)
	}
	var notes *string
	if t := strings.TrimSpace(req.Notes); t != "" {
		notes = &t
	}
	detail, err := s.repo.CreatePhysicalCountSnapshot(r.Context(), scope, inventorydb.CreatePhysicalCountParams{
		OrganizationID: scope[0],
		CountNo:        strings.TrimSpace(req.CountNo),
		WarehouseID:    whID,
		CountDate:      countDate,
		Notes:          notes,
		CreatedBy:      user,
	}, itemIDs)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, detail.Header.RowVersion, toPhysicalCountDTO(detail))
}

func (s *Server) listPhysicalCounts(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var st *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		st = &v
	}
	rows, total, err := s.repo.ListPhysicalCountsWithCount(r.Context(), scope, inventorydb.ListPhysicalCountsParams{
		Limit:  limit,
		Offset: offset,
		Status: st,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]physicalCountDTO, 0, len(rows))
	for _, row := range rows {
		dto := physicalCountDTO{
			ID:          row.ID.String(),
			CountNo:     row.CountNo,
			WarehouseID: row.WarehouseID.String(),
			CountDate:   platform.FormatDate(row.CountDate),
			Status:      row.Status,
			RowVersion:  row.RowVersion,
		}
		if row.Notes != nil {
			dto.Notes = *row.Notes
		}
		out = append(out, dto)
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getPhysicalCount(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "inventory:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	detail, err := s.repo.GetPhysicalCountDetail(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("stock opname tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, detail.Header.RowVersion, toPhysicalCountDTO(detail))
}

func (s *Server) updatePhysicalCountLines(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req physicalCountLinesUpdateReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	if len(req.Lines) == 0 {
		httpx.WriteError(w, r, httpx.BadRequest("minimal satu baris hasil hitung wajib diisi"))
		return
	}
	updates := make([]repository.PhysicalCountLineUpdate, 0, len(req.Lines))
	for _, l := range req.Lines {
		itemID, err := httpx.ParseUUIDParam("lines[].itemId", l.ItemID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		cntNum, err := platform.ParseNumeric(l.CountedQty)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("countedQty tidak valid"))
			return
		}
		if rCnt := platform.NumericToRat(cntNum); rCnt == nil || rCnt.Sign() < 0 {
			httpx.WriteError(w, r, httpx.BadRequest("countedQty tidak boleh negatif"))
			return
		}
		updates = append(updates, repository.PhysicalCountLineUpdate{
			ItemID:     itemID,
			CountedQty: cntNum,
		})
	}
	detail, err := s.repo.UpdatePhysicalCountLines(r.Context(), scope, id, user, updates)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("stock opname tidak ditemukan"))
			return
		}
		if errors.Is(err, repository.ErrPhysicalCountAlreadyPosted) {
			httpx.WriteError(w, r, httpx.Conflict("ALREADY_POSTED", "stock opname sudah di-post"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, detail.Header.RowVersion, toPhysicalCountDTO(detail))
}

func (s *Server) postPhysicalCount(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "inventory:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	corrID := uuid.New()
	detail, err := s.repo.PostPhysicalCount(r.Context(), scope, id, user, corrID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("stock opname tidak ditemukan"))
			return
		}
		if errors.Is(err, repository.ErrPhysicalCountAlreadyPosted) {
			httpx.WriteError(w, r, httpx.Conflict("ALREADY_POSTED", "stock opname sudah di-post"))
			return
		}
		if errors.Is(err, repository.ErrInsufficientStock) {
			httpx.WriteError(w, r, &httpx.APIError{Status: http.StatusUnprocessableEntity, Code: "INSUFFICIENT_STOCK", Message: "penyesuaian negatif melebihi stok tersedia"})
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, detail.Header.RowVersion, toPhysicalCountDTO(detail))
}
