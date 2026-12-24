package repository

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/output-service/internal/outdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type OutputRepository struct {
	db *platform.DB
	q  *outdb.Queries
}

func NewOutputRepository(db *platform.DB) *OutputRepository {
	var q *outdb.Queries
	if db != nil && db.Pool != nil {
		q = outdb.New(db.Pool)
	}
	return &OutputRepository{db: db, q: q}
}

// CanonicalDocumentType maps loose document-type spellings onto the catalog
// values (PO, Delivery, Invoice, Payslip, CoA).
func CanonicalDocumentType(raw string) string {
	t := strings.TrimSpace(raw)
	switch strings.ToLower(t) {
	case "po", "purchaseorder", "purchase_order", "purchase order":
		return "PO"
	case "delivery", "surat_jalan", "surat jalan":
		return "Delivery"
	case "invoice", "ar_invoice", "arinvoice", "faktur":
		return "Invoice"
	case "payslip", "slip_gaji", "slip gaji":
		return "Payslip"
	case "coa", "chart_of_accounts":
		return "CoA"
	}
	return t
}

func (r *OutputRepository) CreateTemplate(ctx context.Context, scope []uuid.UUID, arg outdb.CreateTemplateParams) (outdb.OutOutputTemplate, error) {
	var out outdb.OutOutputTemplate
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateTemplate(ctx, arg)
		return e
	})
	return out, err
}

func (r *OutputRepository) GetTemplate(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (outdb.OutOutputTemplate, error) {
	var out outdb.OutOutputTemplate
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetTemplate(ctx, id)
		return e
	})
	return out, err
}

func (r *OutputRepository) ListTemplates(ctx context.Context, scope []uuid.UUID, arg outdb.ListTemplatesParams) ([]outdb.OutOutputTemplate, int64, error) {
	var rows []outdb.OutOutputTemplate
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListTemplates(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountTemplates(ctx, arg.DocumentType)
		return e
	})
	return rows, total, err
}

func (r *OutputRepository) UpdateTemplate(ctx context.Context, scope []uuid.UUID, arg outdb.UpdateTemplateParams) (outdb.OutOutputTemplate, error) {
	var out outdb.OutOutputTemplate
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).UpdateTemplate(ctx, arg)
		return e
	})
	return out, err
}

func (r *OutputRepository) DeleteTemplate(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		n, e = r.q.WithTx(tx).DeleteTemplate(ctx, outdb.DeleteTemplateParams{
			ID:         id,
			RowVersion: rowVersion,
			UpdatedBy:  &actor,
		})
		return e
	})
	return n, err
}

func (r *OutputRepository) CreateRule(ctx context.Context, scope []uuid.UUID, arg outdb.CreateRuleParams) (outdb.OutDeterminationRule, error) {
	var out outdb.OutDeterminationRule
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateRule(ctx, arg)
		return e
	})
	return out, err
}

func (r *OutputRepository) GetRule(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (outdb.OutDeterminationRule, error) {
	var out outdb.OutDeterminationRule
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetRule(ctx, id)
		return e
	})
	return out, err
}

func (r *OutputRepository) ListRules(ctx context.Context, scope []uuid.UUID, arg outdb.ListRulesParams) ([]outdb.OutDeterminationRule, int64, error) {
	var rows []outdb.OutDeterminationRule
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListRules(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountRules(ctx, arg.DocumentType)
		return e
	})
	return rows, total, err
}

func (r *OutputRepository) UpdateRule(ctx context.Context, scope []uuid.UUID, arg outdb.UpdateRuleParams) (outdb.OutDeterminationRule, error) {
	var out outdb.OutDeterminationRule
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).UpdateRule(ctx, arg)
		return e
	})
	return out, err
}

func (r *OutputRepository) DeleteRule(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		n, e = r.q.WithTx(tx).DeleteRule(ctx, outdb.DeleteRuleParams{
			ID:         id,
			RowVersion: rowVersion,
			UpdatedBy:  &actor,
		})
		return e
	})
	return n, err
}

// FindActiveRule evaluates active BRF+ determination rules ordered by priority
// against a payload.
func (r *OutputRepository) FindActiveRule(ctx context.Context, scope []uuid.UUID, documentType string, payload []byte) (outdb.OutDeterminationRule, bool, error) {
	var match outdb.OutDeterminationRule
	var found bool
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		rules, e := r.q.WithTx(tx).ListActiveRulesForDocType(ctx, documentType)
		if e != nil {
			return e
		}
		match, found = matchRule(rules, payload)
		return nil
	})
	return match, found, err
}

// ConsumeAndCreateJob deduplicates the source event via processed_event, picks
// the highest-priority matching determination rule, and creates a Pending job
// in one transaction. It returns nil when the event was already processed or
// no rule matched.
func (r *OutputRepository) ConsumeAndCreateJob(
	ctx context.Context,
	scope []uuid.UUID,
	mark outdb.MarkEventProcessedParams,
	arg outdb.CreateJobParams,
) (*outdb.OutOutputJob, error) {
	var job *outdb.OutOutputJob
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		n, e := q.MarkEventProcessed(ctx, mark)
		if e != nil {
			return e
		}
		if n == 0 {
			return nil
		}
		rules, e := q.ListActiveRulesForDocType(ctx, arg.DocumentType)
		if e != nil {
			return e
		}
		rule, ok := matchRule(rules, arg.Payload)
		if !ok {
			return nil
		}
		tplID := rule.TemplateID
		src := mark.EventID
		arg.TemplateID = &tplID
		arg.SourceEventID = &src
		if strings.TrimSpace(rule.Channel) != "" {
			arg.Channel = rule.Channel
		}
		created, e := q.CreateJob(ctx, arg)
		if e != nil {
			return e
		}
		job = &created
		return nil
	})
	return job, err
}

func (r *OutputRepository) CreateJob(ctx context.Context, scope []uuid.UUID, arg outdb.CreateJobParams) (outdb.OutOutputJob, error) {
	var out outdb.OutOutputJob
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateJob(ctx, arg)
		return e
	})
	return out, err
}

func (r *OutputRepository) GetJob(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (outdb.OutOutputJob, error) {
	var out outdb.OutOutputJob
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetJob(ctx, id)
		return e
	})
	return out, err
}

func (r *OutputRepository) ListJobs(ctx context.Context, scope []uuid.UUID, arg outdb.ListJobsParams) ([]outdb.OutOutputJob, int64, error) {
	var rows []outdb.OutOutputJob
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListJobs(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountJobs(ctx, outdb.CountJobsParams{
			Status:       arg.Status,
			DocumentType: arg.DocumentType,
		})
		return e
	})
	return rows, total, err
}

func (r *OutputRepository) MarkJobFailed(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, errMsg string, actor uuid.UUID) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		n, e = r.q.WithTx(tx).MarkJobFailed(ctx, outdb.MarkJobFailedParams{
			ID:           id,
			RowVersion:   rowVersion,
			ErrorMessage: &errMsg,
			UpdatedBy:    &actor,
		})
		return e
	})
	return n, err
}

func (r *OutputRepository) MarkJobRenderedAndEmit(
	ctx context.Context,
	scope []uuid.UUID,
	arg outdb.MarkJobRenderedParams,
	ev outdb.InsertOutboxParams,
) (outdb.OutOutputJob, error) {
	var out outdb.OutOutputJob
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.MarkJobRendered(ctx, arg); e != nil {
			return e
		}
		ev.AggregateID = out.ID
		ev.OrganizationID = out.OrganizationID
		return q.InsertOutbox(ctx, ev)
	})
	return out, err
}

func (r *OutputRepository) DispatchJobAndEmit(
	ctx context.Context,
	scope []uuid.UUID,
	dispatched outdb.MarkJobDispatchedParams,
	logArg outdb.CreateDispatchLogParams,
	ev outdb.InsertOutboxParams,
) (outdb.OutOutputJob, outdb.OutOutputDispatchLog, error) {
	var out outdb.OutOutputJob
	var log outdb.OutOutputDispatchLog
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.MarkJobDispatched(ctx, dispatched); e != nil {
			return e
		}
		logArg.OrganizationID = out.OrganizationID
		logArg.JobID = out.ID
		if logArg.Channel == "" {
			logArg.Channel = out.Channel
		}
		if logArg.Recipient == nil {
			logArg.Recipient = out.Recipient
		}
		if log, e = q.CreateDispatchLog(ctx, logArg); e != nil {
			return e
		}
		ev.AggregateID = out.ID
		ev.OrganizationID = out.OrganizationID
		return q.InsertOutbox(ctx, ev)
	})
	return out, log, err
}

func (r *OutputRepository) ReprintJobAndEmit(
	ctx context.Context,
	scope []uuid.UUID,
	reprint outdb.MarkJobReprintedParams,
	logArg outdb.CreateDispatchLogParams,
	ev outdb.InsertOutboxParams,
) (outdb.OutOutputJob, outdb.OutOutputDispatchLog, error) {
	var out outdb.OutOutputJob
	var log outdb.OutOutputDispatchLog
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if out, e = q.MarkJobReprinted(ctx, reprint); e != nil {
			return e
		}
		logArg.OrganizationID = out.OrganizationID
		logArg.JobID = out.ID
		if logArg.Channel == "" {
			logArg.Channel = out.Channel
		}
		if logArg.Recipient == nil {
			logArg.Recipient = out.Recipient
		}
		if log, e = q.CreateDispatchLog(ctx, logArg); e != nil {
			return e
		}
		ev.AggregateID = out.ID
		ev.OrganizationID = out.OrganizationID
		return q.InsertOutbox(ctx, ev)
	})
	return out, log, err
}

func (r *OutputRepository) ListDispatchLogs(ctx context.Context, scope []uuid.UUID, jobID uuid.UUID, limit, offset int32) ([]outdb.OutOutputDispatchLog, error) {
	var rows []outdb.OutOutputDispatchLog
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetJob(ctx, jobID); e != nil {
			return e
		}
		var e error
		rows, e = q.ListDispatchLogs(ctx, outdb.ListDispatchLogsParams{
			JobID:  jobID,
			Limit:  limit,
			Offset: offset,
		})
		return e
	})
	return rows, err
}

func (r *OutputRepository) DrainAndPublish(ctx context.Context, batch int32, pub *eventbus.Publisher) (int, error) {
	return eventbus.DrainOutbox(ctx, r.db.Pool, pub, func(ctx context.Context, tx pgx.Tx) ([]eventbus.OutboxItem, error) {
		q := r.q.WithTx(tx)
		rows, err := q.DrainOutbox(ctx, batch)
		if err != nil {
			return nil, err
		}
		items := make([]eventbus.OutboxItem, len(rows))
		for i, row := range rows {
			items[i] = eventbus.OutboxItem{
				Envelope: eventbus.Envelope{
					EventID:        row.ID.String(),
					EventType:      row.EventType,
					AggregateType:  row.AggregateType,
					AggregateID:    row.AggregateID.String(),
					OccurredAt:     row.CreatedAt.Time,
					CorrelationID:  row.CorrelationID.String(),
					OrganizationID: row.OrganizationID.String(),
					SchemaVersion:  "v1",
					Data:           row.Payload,
				},
				Mark: func(ctx context.Context) error {
					return q.MarkOutboxPublished(ctx, outdb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}

func matchRule(rules []outdb.OutDeterminationRule, payload []byte) (outdb.OutDeterminationRule, bool) {
	var data map[string]any
	_ = json.Unmarshal(payload, &data)
	for _, rule := range rules {
		field := strings.TrimSpace(rule.ConditionField)
		want := strings.TrimSpace(rule.ConditionValue)
		if field == "" || field == "*" || want == "" || want == "*" {
			return rule, true
		}
		got := lookupField(data, field)
		if strings.EqualFold(strings.TrimSpace(got), want) {
			return rule, true
		}
	}
	return outdb.OutDeterminationRule{}, false
}

func lookupField(data map[string]any, path string) string {
	var cur any = data
	for _, seg := range strings.Split(path, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return ""
		}
		cur, ok = m[seg]
		if !ok {
			return ""
		}
	}
	switch v := cur.(type) {
	case nil:
		return ""
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	default:
		b, err := json.Marshal(v)
		if err != nil {
			return ""
		}
		return string(b)
	}
}
