package repository

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/maintenance-service/internal/mntdb"
)

// ErrNotificationAlreadyConverted indicates the notification was already converted or closed.
var ErrNotificationAlreadyConverted = errors.New("notification is not in Reported status")

// ConvertNotificationResult holds the updated notification and created corrective WO metadata.
type ConvertNotificationResult struct {
	NotificationID uuid.UUID
	Status         string
	WorkOrderID    uuid.UUID
	WoNo           string
	RowVersion     int32
}

func (r *MaintenanceRepository) CreateNotification(ctx context.Context, scope []uuid.UUID, arg mntdb.CreateNotificationParams) (mntdb.CreateNotificationRow, error) {
	var out mntdb.CreateNotificationRow
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateNotification(ctx, arg)
		return e
	})
	return out, err
}

func (r *MaintenanceRepository) ListNotifications(ctx context.Context, scope []uuid.UUID, status *string, limit, offset int32) ([]mntdb.ListNotificationsRow, int64, error) {
	var rows []mntdb.ListNotificationsRow
	var total int64
	err := r.withOrgTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		rows, e = q.ListNotifications(ctx, mntdb.ListNotificationsParams{Status: status, Limit: limit, Offset: offset})
		if e != nil {
			return e
		}
		total, e = q.CountNotifications(ctx, status)
		return e
	})
	return rows, total, err
}

func (r *MaintenanceRepository) ConvertNotificationToWO(
	ctx context.Context,
	scope []uuid.UUID,
	notifID, actor, corr uuid.UUID,
	woNo string,
	scheduledDate pgtype.Date,
) (ConvertNotificationResult, error) {
	var res ConvertNotificationResult
	err := r.withTenantWriteTx(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.GetNotification(ctx, notifID)
		if e != nil {
			return e
		}
		if n.Status != "Reported" {
			return ErrNotificationAlreadyConverted
		}
		finalWoNo := strings.TrimSpace(woNo)
		if finalWoNo == "" {
			finalWoNo = "MWO-" + n.NotifNo
		}
		woRow, e := q.CreateWorkOrder(ctx, mntdb.CreateWorkOrderParams{
			OrganizationID:  n.OrganizationID,
			WoNo:            finalWoNo,
			AssetRef:        n.AssetRef,
			MaintenanceType: "Corrective",
			ScheduledDate:   scheduledDate,
			CreatedBy:       actor,
		})
		if e != nil {
			return e
		}
		conv, e := q.MarkNotificationConverted(ctx, mntdb.MarkNotificationConvertedParams{
			ID:          n.ID,
			RowVersion:  n.RowVersion,
			WorkOrderID: &woRow.ID,
			UpdatedBy:   &actor,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrNotificationAlreadyConverted
		}
		if e != nil {
			return e
		}
		_ = emit(ctx, q, "WorkOrder", "maintenance.work_order.created", woRow.ID, n.OrganizationID, corr, map[string]any{
			"woNo": finalWoNo, "assetRef": n.AssetRef.String(), "notificationId": n.ID.String(),
		})
		res = ConvertNotificationResult{
			NotificationID: n.ID,
			Status:         conv.Status,
			WorkOrderID:    woRow.ID,
			WoNo:           finalWoNo,
			RowVersion:     conv.RowVersion,
		}
		return nil
	})
	return res, err
}
