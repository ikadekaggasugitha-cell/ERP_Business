package httpapi

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/maintenance-service/internal/mntdb"
	"github.com/sinergiinvestasiproperti/erp/services/maintenance-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type notificationDTO struct {
	ID                    uuid.UUID  `json:"id"`
	OrganizationID        uuid.UUID  `json:"organizationId"`
	NotifNo               string     `json:"notifNo"`
	AssetRef              uuid.UUID  `json:"assetRef"`
	FunctionalLocationRef *uuid.UUID `json:"functionalLocationRef,omitempty"`
	Priority              string     `json:"priority"`
	Symptom               string     `json:"symptom"`
	ReportedBy            uuid.UUID  `json:"reportedBy"`
	Status                string     `json:"status"`
	WorkOrderID           *uuid.UUID `json:"workOrderId,omitempty"`
	WoNo                  string     `json:"woNo,omitempty"`
	CreatedAt             *string    `json:"createdAt,omitempty"`
	RowVersion            int32      `json:"rowVersion"`
}

func validPriority(p string) bool {
	switch p {
	case "Low", "Medium", "High", "Critical":
		return true
	}
	return false
}

func (s *Server) listNotifications(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "maintenance:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var st *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		st = &v
	}
	rows, total, err := s.store.ListNotifications(r.Context(), scope, st, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]notificationDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, notificationDTO{
			ID:                    row.ID,
			OrganizationID:        row.OrganizationID,
			NotifNo:               row.NotifNo,
			AssetRef:              row.AssetRef,
			FunctionalLocationRef: row.FunctionalLocationRef,
			Priority:              row.Priority,
			Symptom:               row.Symptom,
			ReportedBy:            row.ReportedBy,
			Status:                row.Status,
			WorkOrderID:           row.WorkOrderID,
			CreatedAt:             platform.FormatOptionalTimestamp(row.CreatedAt),
			RowVersion:            row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createNotification(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "maintenance:write")
	if !ok {
		return
	}
	var req struct {
		NotifNo               string  `json:"notifNo"`
		AssetRef              string  `json:"assetRef"`
		FunctionalLocationRef *string `json:"functionalLocationRef"`
		Priority              string  `json:"priority"`
		Symptom               string  `json:"symptom"`
	}
	idemKey, idemHash, release, handled := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if handled {
		return
	}
	defer release()

	if strings.TrimSpace(req.NotifNo) == "" || strings.TrimSpace(req.AssetRef) == "" || strings.TrimSpace(req.Symptom) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("notifNo, assetRef, and symptom are required"))
		return
	}
	assetID, err := httpx.ParseUUIDParam("assetRef", req.AssetRef)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var flRef *uuid.UUID
	if req.FunctionalLocationRef != nil && strings.TrimSpace(*req.FunctionalLocationRef) != "" {
		p, err := httpx.ParseUUIDParam("functionalLocationRef", *req.FunctionalLocationRef)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		flRef = &p
	}
	prio := strings.TrimSpace(req.Priority)
	if prio == "" {
		prio = "Medium"
	}
	if !validPriority(prio) {
		httpx.WriteError(w, r, httpx.BadRequest("priority must be Low, Medium, High, or Critical"))
		return
	}
	out, err := s.store.CreateNotification(r.Context(), scope, mntdb.CreateNotificationParams{
		OrganizationID:        scope[0],
		NotifNo:               strings.TrimSpace(req.NotifNo),
		AssetRef:              assetID,
		FunctionalLocationRef: flRef,
		Priority:              prio,
		Symptom:               strings.TrimSpace(req.Symptom),
		ReportedBy:            user,
		CreatedBy:             user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, idemHash, http.StatusCreated, out.RowVersion, notificationDTO{
		ID:                    out.ID,
		OrganizationID:        scope[0],
		NotifNo:               out.NotifNo,
		AssetRef:              assetID,
		FunctionalLocationRef: flRef,
		Priority:              out.Priority,
		Symptom:               strings.TrimSpace(req.Symptom),
		ReportedBy:            user,
		Status:                out.Status,
		RowVersion:            out.RowVersion,
	})
}

func (s *Server) convertNotificationToWO(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "maintenance:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		WoNo          string  `json:"woNo"`
		ScheduledDate *string `json:"scheduledDate"`
	}
	if r.ContentLength > 0 {
		if err := httpx.DecodeJSON(w, r, &req); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
	}
	sched := pgtype.Date{Time: time.Now().UTC(), Valid: true}
	if req.ScheduledDate != nil && strings.TrimSpace(*req.ScheduledDate) != "" {
		parsed, err := parseOptDate(req.ScheduledDate)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		sched = parsed
	}
	res, err := s.store.ConvertNotificationToWO(r.Context(), scope, id, user, uuid.New(), req.WoNo, sched)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("maintenance notification not found"))
			return
		}
		if errors.Is(err, repository.ErrNotificationAlreadyConverted) {
			httpx.WriteError(w, r, httpx.Conflict("ALREADY_CONVERTED", "notification is not in Reported status"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, res.RowVersion, map[string]any{
		"id":          res.NotificationID,
		"status":      res.Status,
		"workOrderId": res.WorkOrderID,
		"woNo":        res.WoNo,
		"rowVersion":  res.RowVersion,
	})
}
