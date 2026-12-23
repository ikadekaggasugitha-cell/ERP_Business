package httpapi

import (
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/audit-service/internal/auditdb"
	"github.com/sinergiinvestasiproperti/erp/services/audit-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func pgtypeTimestamp(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func toChangeDocumentDTO(row auditdb.AuditChangeDocumentHeader) changeDocumentDTO {
	return toChangeDocumentDTOFromFields(
		row.ID, row.OrganizationID, row.AuditLogID, row.EntityType, row.EntityID,
		row.ChangeType, row.Action, row.ActorID, row.CorrelationID,
		row.OccurredAt.Time, row.Reason,
	)
}

func toChangeDocumentDTOFromFields(
	id, orgID, auditLogID uuid.UUID, entityType string, entityID *uuid.UUID,
	changeType, action string, actorID *uuid.UUID, correlationID uuid.UUID,
	occurredAt time.Time, reason *string,
) changeDocumentDTO {
	return changeDocumentDTO{
		ID:             id,
		OrganizationID: orgID,
		AuditLogID:     auditLogID,
		EntityType:     entityType,
		EntityID:       entityID,
		ChangeType:     changeType,
		Action:         action,
		ActorID:        actorID,
		CorrelationID:  correlationID,
		OccurredAt:     occurredAt,
		Reason:         reason,
	}
}

type changeDocumentDTO struct {
	ID             uuid.UUID  `json:"id"`
	OrganizationID uuid.UUID  `json:"organizationId"`
	AuditLogID     uuid.UUID  `json:"auditLogId"`
	EntityType     string     `json:"entityType"`
	EntityID       *uuid.UUID `json:"entityId,omitempty"`
	ChangeType     string     `json:"changeType"`
	Action         string     `json:"action"`
	ActorID        *uuid.UUID `json:"actorId,omitempty"`
	CorrelationID  uuid.UUID  `json:"correlationId"`
	OccurredAt     time.Time  `json:"occurredAt"`
	Reason         *string    `json:"reason,omitempty"`
}

type changeDocumentItemDTO struct {
	ID        uuid.UUID `json:"id"`
	FieldName string    `json:"fieldName"`
	OldValue  *string   `json:"oldValue"`
	NewValue  *string   `json:"newValue"`
}

type changeDocumentDetailDTO struct {
	changeDocumentDTO
	Items []changeDocumentItemDTO `json:"items"`
}

func (s *Server) listChangeDocuments(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "audit:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	q := r.URL.Query()
	filter := repository.ChangeDocumentFilter{
		EntityType: strings.TrimSpace(q.Get("entityType")),
		Action:     strings.TrimSpace(q.Get("action")),
		Limit:      limit,
		Offset:     offset,
	}
	if rawFrom := strings.TrimSpace(q.Get("from")); rawFrom != "" {
		ts, err := parseFilterTime(rawFrom, false)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("from must be RFC3339 or YYYY-MM-DD"))
			return
		}
		filter.From = pgtypeTimestamp(ts)
	}
	if rawTo := strings.TrimSpace(q.Get("to")); rawTo != "" {
		ts, err := parseFilterTime(rawTo, true)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("to must be RFC3339 or YYYY-MM-DD"))
			return
		}
		filter.To = pgtypeTimestamp(ts)
	}
	if rawEntityID := strings.TrimSpace(q.Get("entityId")); rawEntityID != "" {
		uid, err := uuid.Parse(rawEntityID)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("entityId must be a valid UUID"))
			return
		}
		filter.EntityID = &uid
	}

	rows, total, err := s.repo.ListChangeDocuments(r.Context(), scope, filter)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]changeDocumentDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, toChangeDocumentDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getChangeDocument(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "audit:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	header, items, err := s.repo.GetChangeDocument(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	outItems := make([]changeDocumentItemDTO, 0, len(items))
	for _, it := range items {
		outItems = append(outItems, changeDocumentItemDTO{
			ID:        it.ID,
			FieldName: it.FieldName,
			OldValue:  it.OldValue,
			NewValue:  it.NewValue,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, changeDocumentDetailDTO{
		changeDocumentDTO: toChangeDocumentDTOFromFields(
			header.ID, header.OrganizationID, header.AuditLogID, header.EntityType, header.EntityID,
			header.ChangeType, header.Action, header.ActorID, header.CorrelationID,
			header.OccurredAt.Time, header.Reason,
		),
		Items: outItems,
	})
}
