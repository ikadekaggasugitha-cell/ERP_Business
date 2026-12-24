package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/job-scheduler-service/internal/jobdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

var (
	ErrDefinitionInactive         = errors.New("job definition is inactive")
	ErrIntervalNotFound           = errors.New("number range interval not found")
	ErrNumberRangeExhausted       = errors.New("number range exhausted")
	ErrNumberRangeInactive        = errors.New("number range object is inactive")
	ErrNumberRangeVersionConflict = errors.New("number range version conflict")
)

const (
	EventRunTriggered = "job.run.triggered"
	EventRunCompleted = "job.run.completed"
	EventRunFailed    = "job.run.failed"
)

type JobRepository struct {
	db *platform.DB
	q  *jobdb.Queries
}

func NewJobRepository(db *platform.DB) *JobRepository {
	var q *jobdb.Queries
	if db != nil && db.Pool != nil {
		q = jobdb.New(db.Pool)
	}
	return &JobRepository{db: db, q: q}
}

type RunMutation struct {
	Run jobdb.JobJobRun
	Log jobdb.JobJobRunLog
}

// ---- job definitions -------------------------------------------------------

func (r *JobRepository) CreateDefinition(
	ctx context.Context,
	scope []uuid.UUID,
	arg jobdb.CreateDefinitionParams,
	sched *jobdb.UpsertScheduleParams,
) (jobdb.JobJobDefinition, *jobdb.JobJobSchedule, error) {
	var def jobdb.JobJobDefinition
	var schedule *jobdb.JobJobSchedule
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		def, e = q.CreateDefinition(ctx, arg)
		if e != nil {
			return e
		}
		if sched != nil {
			s := *sched
			s.OrganizationID = def.OrganizationID
			s.JobDefinitionID = def.ID
			row, se := q.UpsertSchedule(ctx, s)
			if se != nil {
				return se
			}
			schedule = &row
		}
		return nil
	})
	return def, schedule, err
}

func (r *JobRepository) GetDefinition(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (jobdb.JobJobDefinition, *jobdb.JobJobSchedule, error) {
	var def jobdb.JobJobDefinition
	var schedule *jobdb.JobJobSchedule
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		def, e = q.GetDefinition(ctx, id)
		if e != nil {
			return e
		}
		row, se := q.GetScheduleByDefinition(ctx, def.ID)
		if se == nil {
			schedule = &row
		} else if !errors.Is(se, pgx.ErrNoRows) {
			return se
		}
		return nil
	})
	return def, schedule, err
}

func (r *JobRepository) ListDefinitions(
	ctx context.Context,
	scope []uuid.UUID,
	arg jobdb.ListDefinitionsParams,
) ([]jobdb.JobJobDefinition, map[uuid.UUID]jobdb.JobJobSchedule, int64, error) {
	var defs []jobdb.JobJobDefinition
	schedules := map[uuid.UUID]jobdb.JobJobSchedule{}
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if defs, e = q.ListDefinitions(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountDefinitions(ctx, jobdb.CountDefinitionsParams{JobType: arg.JobType, IsActive: arg.IsActive})
		if e != nil {
			return e
		}
		rows, e := q.ListSchedulesByOrganization(ctx)
		if e != nil {
			return e
		}
		for _, row := range rows {
			schedules[row.JobDefinitionID] = row
		}
		return nil
	})
	return defs, schedules, total, err
}

func (r *JobRepository) UpdateDefinition(
	ctx context.Context,
	scope []uuid.UUID,
	arg jobdb.UpdateDefinitionParams,
	sched *jobdb.UpsertScheduleParams,
) (jobdb.JobJobDefinition, *jobdb.JobJobSchedule, error) {
	var def jobdb.JobJobDefinition
	var schedule *jobdb.JobJobSchedule
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		def, e = q.UpdateDefinition(ctx, arg)
		if e != nil {
			return e
		}
		if sched != nil {
			s := *sched
			s.OrganizationID = def.OrganizationID
			s.JobDefinitionID = def.ID
			row, se := q.UpsertSchedule(ctx, s)
			if se != nil {
				return se
			}
			schedule = &row
		} else {
			row, se := q.GetScheduleByDefinition(ctx, def.ID)
			if se == nil {
				schedule = &row
			} else if !errors.Is(se, pgx.ErrNoRows) {
				return se
			}
		}
		return nil
	})
	return def, schedule, err
}

func (r *JobRepository) DeleteDefinition(
	ctx context.Context,
	scope []uuid.UUID,
	id uuid.UUID,
	rowVersion int32,
	actor uuid.UUID,
) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if n, e = q.DeleteDefinition(ctx, jobdb.DeleteDefinitionParams{
			ID: id, RowVersion: rowVersion, UpdatedBy: &actor,
		}); e != nil {
			return e
		}
		if n > 0 {
			return q.DeactivateSchedulesByDefinition(ctx, jobdb.DeactivateSchedulesByDefinitionParams{
				JobDefinitionID: id, UpdatedBy: &actor,
			})
		}
		return nil
	})
	return n, err
}

// ---- job runs ---------------------------------------------------------------

func (r *JobRepository) CreateRun(ctx context.Context, scope []uuid.UUID, arg jobdb.CreateRunParams) (jobdb.JobJobRun, error) {
	var out jobdb.JobJobRun
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		def, e := q.GetDefinition(ctx, arg.JobDefinitionID)
		if e != nil {
			return e
		}
		if !def.IsActive {
			return ErrDefinitionInactive
		}
		arg.OrganizationID = def.OrganizationID
		out, e = q.CreateRun(ctx, arg)
		return e
	})
	return out, err
}

func (r *JobRepository) GetRun(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (jobdb.JobJobRun, error) {
	var out jobdb.JobJobRun
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetRun(ctx, id)
		return e
	})
	return out, err
}

func (r *JobRepository) ListRuns(
	ctx context.Context,
	scope []uuid.UUID,
	arg jobdb.ListRunsParams,
) ([]jobdb.JobJobRun, int64, error) {
	var rows []jobdb.JobJobRun
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListRuns(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountRuns(ctx, jobdb.CountRunsParams{
			Status: arg.Status, JobDefinitionID: arg.JobDefinitionID,
		})
		return e
	})
	return rows, total, err
}

func (r *JobRepository) TriggerRun(
	ctx context.Context,
	scope []uuid.UUID,
	id uuid.UUID,
	rowVersion int32,
	actor, corr uuid.UUID,
) (RunMutation, error) {
	var out RunMutation
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		run, e := q.MarkRunRunning(ctx, jobdb.MarkRunRunningParams{
			ID: id, RowVersion: rowVersion, TriggeredBy: &actor,
		})
		if e != nil {
			return e
		}
		def, e := q.GetDefinition(ctx, run.JobDefinitionID)
		if e != nil {
			return e
		}
		logRow, e := q.CreateRunLog(ctx, jobdb.CreateRunLogParams{
			OrganizationID: run.OrganizationID,
			JobRunID:       run.ID,
			Level:          "INFO",
			Message:        "Job run triggered",
			CreatedBy:      actor,
		})
		if e != nil {
			return e
		}
		out = RunMutation{Run: run, Log: logRow}
		return q.InsertOutbox(ctx, jobdb.InsertOutboxParams{
			AggregateType:  "JobRun",
			AggregateID:    run.ID,
			EventType:      EventRunTriggered,
			Payload:        runEventPayload(run, def, map[string]any{"triggeredBy": actor.String()}),
			OrganizationID: run.OrganizationID,
			CorrelationID:  corr,
		})
	})
	return out, err
}

func (r *JobRepository) CompleteRun(
	ctx context.Context,
	scope []uuid.UUID,
	id uuid.UUID,
	rowVersion int32,
	actor, corr uuid.UUID,
	summary []byte,
) (RunMutation, error) {
	var out RunMutation
	if len(summary) == 0 {
		summary = []byte(`{}`)
	}
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		run, e := q.MarkRunCompleted(ctx, jobdb.MarkRunCompletedParams{
			ID: id, RowVersion: rowVersion, ResultSummary: summary, UpdatedBy: &actor,
		})
		if e != nil {
			return e
		}
		def, e := q.GetDefinition(ctx, run.JobDefinitionID)
		if e != nil {
			return e
		}
		logRow, e := q.CreateRunLog(ctx, jobdb.CreateRunLogParams{
			OrganizationID: run.OrganizationID,
			JobRunID:       run.ID,
			Level:          "INFO",
			Message:        "Job run completed",
			CreatedBy:      actor,
		})
		if e != nil {
			return e
		}
		out = RunMutation{Run: run, Log: logRow}
		return q.InsertOutbox(ctx, jobdb.InsertOutboxParams{
			AggregateType:  "JobRun",
			AggregateID:    run.ID,
			EventType:      EventRunCompleted,
			Payload:        runEventPayload(run, def, nil),
			OrganizationID: run.OrganizationID,
			CorrelationID:  corr,
		})
	})
	return out, err
}

func (r *JobRepository) FailRun(
	ctx context.Context,
	scope []uuid.UUID,
	id uuid.UUID,
	rowVersion int32,
	actor, corr uuid.UUID,
	errMsg string,
) (RunMutation, error) {
	var out RunMutation
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		run, e := q.MarkRunFailed(ctx, jobdb.MarkRunFailedParams{
			ID: id, RowVersion: rowVersion, ErrorMessage: &errMsg, UpdatedBy: &actor,
		})
		if e != nil {
			return e
		}
		def, e := q.GetDefinition(ctx, run.JobDefinitionID)
		if e != nil {
			return e
		}
		logRow, e := q.CreateRunLog(ctx, jobdb.CreateRunLogParams{
			OrganizationID: run.OrganizationID,
			JobRunID:       run.ID,
			Level:          "ERROR",
			Message:        "Job run failed: " + errMsg,
			CreatedBy:      actor,
		})
		if e != nil {
			return e
		}
		out = RunMutation{Run: run, Log: logRow}
		return q.InsertOutbox(ctx, jobdb.InsertOutboxParams{
			AggregateType:  "JobRun",
			AggregateID:    run.ID,
			EventType:      EventRunFailed,
			Payload:        runEventPayload(run, def, nil),
			OrganizationID: run.OrganizationID,
			CorrelationID:  corr,
		})
	})
	return out, err
}

func (r *JobRepository) CancelRun(
	ctx context.Context,
	scope []uuid.UUID,
	id uuid.UUID,
	rowVersion int32,
	actor, corr uuid.UUID,
	reason *string,
) (RunMutation, error) {
	var out RunMutation
	msg := "Job run cancelled"
	var reasonMsg string
	if reason != nil && strings.TrimSpace(*reason) != "" {
		reasonMsg = strings.TrimSpace(*reason)
		msg = "Job run cancelled: " + reasonMsg
	}
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		run, e := q.CancelRun(ctx, jobdb.CancelRunParams{
			ID: id, RowVersion: rowVersion, UpdatedBy: &actor, ErrorMessage: reason,
		})
		if e != nil {
			return e
		}
		def, e := q.GetDefinition(ctx, run.JobDefinitionID)
		if e != nil {
			return e
		}
		logRow, e := q.CreateRunLog(ctx, jobdb.CreateRunLogParams{
			OrganizationID: run.OrganizationID,
			JobRunID:       run.ID,
			Level:          "WARN",
			Message:        msg,
			CreatedBy:      actor,
		})
		if e != nil {
			return e
		}
		out = RunMutation{Run: run, Log: logRow}
		return q.InsertOutbox(ctx, jobdb.InsertOutboxParams{
			AggregateType: "JobRun",
			AggregateID:   run.ID,
			EventType:     EventRunFailed,
			Payload: runEventPayload(run, def, map[string]any{
				"cancelled": true,
				"reason":    reasonMsg,
			}),
			OrganizationID: run.OrganizationID,
			CorrelationID:  corr,
		})
	})
	return out, err
}

func (r *JobRepository) ListRunLogs(
	ctx context.Context,
	scope []uuid.UUID,
	runID uuid.UUID,
	limit, offset int32,
) ([]jobdb.JobJobRunLog, error) {
	var rows []jobdb.JobJobRunLog
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetRun(ctx, runID); e != nil {
			return e
		}
		var e error
		rows, e = q.ListRunLogs(ctx, jobdb.ListRunLogsParams{
			JobRunID: runID, Limit: limit, Offset: offset,
		})
		return e
	})
	return rows, err
}

// ---- number ranges -----------------------------------------------------------

func (r *JobRepository) CreateNumberRange(
	ctx context.Context,
	scope []uuid.UUID,
	objArg jobdb.CreateNumberRangeObjectParams,
	intervals []jobdb.CreateNumberRangeIntervalParams,
) (jobdb.JobNumberRangeObject, []jobdb.JobNumberRangeInterval, error) {
	var obj jobdb.JobNumberRangeObject
	out := make([]jobdb.JobNumberRangeInterval, 0, len(intervals))
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		obj, e = q.CreateNumberRangeObject(ctx, objArg)
		if e != nil {
			return e
		}
		for _, iv := range intervals {
			iv.OrganizationID = obj.OrganizationID
			iv.ObjectID = obj.ID
			iv.CreatedBy = objArg.CreatedBy
			row, ie := q.CreateNumberRangeInterval(ctx, iv)
			if ie != nil {
				return ie
			}
			out = append(out, row)
		}
		return nil
	})
	return obj, out, err
}

func (r *JobRepository) GetNumberRange(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (jobdb.JobNumberRangeObject, []jobdb.JobNumberRangeInterval, error) {
	var obj jobdb.JobNumberRangeObject
	var intervals []jobdb.JobNumberRangeInterval
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		obj, e = q.GetNumberRangeObject(ctx, id)
		if e != nil {
			return e
		}
		intervals, e = q.ListIntervalsByObject(ctx, jobdb.ListIntervalsByObjectParams{
			ObjectID: id, Limit: 100, Offset: 0,
		})
		return e
	})
	return obj, intervals, err
}

func (r *JobRepository) ListNumberRanges(
	ctx context.Context,
	scope []uuid.UUID,
	limit, offset int32,
) ([]jobdb.JobNumberRangeObject, map[uuid.UUID][]jobdb.JobNumberRangeInterval, int64, error) {
	var objs []jobdb.JobNumberRangeObject
	byObject := map[uuid.UUID][]jobdb.JobNumberRangeInterval{}
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		objs, e = q.ListNumberRangeObjects(ctx, jobdb.ListNumberRangeObjectsParams{
			Limit: limit, Offset: offset,
		})
		if e != nil {
			return e
		}
		total, e = q.CountNumberRangeObjects(ctx)
		if e != nil {
			return e
		}
		for _, obj := range objs {
			rows, ie := q.ListIntervalsByObject(ctx, jobdb.ListIntervalsByObjectParams{
				ObjectID: obj.ID, Limit: 100, Offset: 0,
			})
			if ie != nil {
				return ie
			}
			byObject[obj.ID] = rows
		}
		return nil
	})
	return objs, byObject, total, err
}

func (r *JobRepository) UpdateNumberRange(
	ctx context.Context,
	scope []uuid.UUID,
	arg jobdb.UpdateNumberRangeObjectParams,
) (jobdb.JobNumberRangeObject, []jobdb.JobNumberRangeInterval, error) {
	var obj jobdb.JobNumberRangeObject
	var intervals []jobdb.JobNumberRangeInterval
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		obj, e = q.UpdateNumberRangeObject(ctx, arg)
		if e != nil {
			return e
		}
		intervals, e = q.ListIntervalsByObject(ctx, jobdb.ListIntervalsByObjectParams{
			ObjectID: obj.ID, Limit: 100, Offset: 0,
		})
		return e
	})
	return obj, intervals, err
}

func (r *JobRepository) DeleteNumberRange(
	ctx context.Context,
	scope []uuid.UUID,
	id uuid.UUID,
	rowVersion int32,
	actor uuid.UUID,
) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		n, e = r.q.WithTx(tx).DeleteNumberRangeObject(ctx, jobdb.DeleteNumberRangeObjectParams{
			ID: id, RowVersion: rowVersion, UpdatedBy: &actor,
		})
		return e
	})
	return n, err
}

type NextNumberResult struct {
	Object    jobdb.JobNumberRangeObject
	Interval  jobdb.JobNumberRangeInterval
	Formatted string
}

func (r *JobRepository) NextNumber(
	ctx context.Context,
	scope []uuid.UUID,
	objectID uuid.UUID,
	expectedVersion int32,
	companyCode string,
	fiscalYear int32,
	actor uuid.UUID,
) (NextNumberResult, error) {
	var out NextNumberResult
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		obj, e := q.GetNumberRangeObject(ctx, objectID)
		if e != nil {
			return e
		}
		if obj.RowVersion != expectedVersion {
			return ErrNumberRangeVersionConflict
		}
		if !obj.IsActive {
			return ErrNumberRangeInactive
		}
		iv, e := q.GetIntervalByKey(ctx, jobdb.GetIntervalByKeyParams{
			ObjectID: objectID, CompanyCode: companyCode, FiscalYear: fiscalYear,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrIntervalNotFound
		}
		if e != nil {
			return e
		}
		if iv.CurrentNumber >= iv.NumberTo {
			return ErrNumberRangeExhausted
		}
		next, e := q.AllocateNextNumber(ctx, jobdb.AllocateNextNumberParams{
			ObjectID: objectID, CompanyCode: companyCode, FiscalYear: fiscalYear, UpdatedBy: &actor,
		})
		if errors.Is(e, pgx.ErrNoRows) {
			return ErrNumberRangeExhausted
		}
		if e != nil {
			return e
		}
		out = NextNumberResult{
			Object:    obj,
			Interval:  next,
			Formatted: formatNumber(obj, next.CurrentNumber),
		}
		return nil
	})
	return out, err
}

func formatNumber(obj jobdb.JobNumberRangeObject, n int64) string {
	numStr := fmt.Sprintf("%d", n)
	if obj.Padding > 0 {
		numStr = fmt.Sprintf("%0*d", obj.Padding, n)
	}
	return obj.Prefix + numStr + obj.Suffix
}

// ---- outbox -------------------------------------------------------------------

func (r *JobRepository) DrainAndPublish(ctx context.Context, batch int32, pub *eventbus.Publisher) (int, error) {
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
					return q.MarkOutboxPublished(ctx, jobdb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}

func runEventPayload(run jobdb.JobJobRun, def jobdb.JobJobDefinition, extra map[string]any) []byte {
	payload := map[string]any{
		"runId":           run.ID.String(),
		"runNo":           run.RunNo,
		"jobDefinitionId": run.JobDefinitionID.String(),
		"jobCode":         def.Code,
		"jobType":         def.JobType,
		"status":          run.Status,
		"triggerMode":     run.TriggerMode,
	}
	if len(run.Parameters) > 0 && json.Valid(run.Parameters) {
		payload["parameters"] = json.RawMessage(run.Parameters)
	}
	if len(run.ResultSummary) > 0 && json.Valid(run.ResultSummary) {
		payload["resultSummary"] = json.RawMessage(run.ResultSummary)
	}
	if run.ErrorMessage != nil {
		payload["errorMessage"] = *run.ErrorMessage
	}
	if run.TriggeredBy != nil {
		payload["triggeredBy"] = run.TriggeredBy.String()
	}
	if run.StartedAt.Valid {
		payload["startedAt"] = run.StartedAt.Time.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	if run.FinishedAt.Valid {
		payload["finishedAt"] = run.FinishedAt.Time.UTC().Format("2006-01-02T15:04:05Z07:00")
	}
	for k, v := range extra {
		if v == nil || v == "" {
			continue
		}
		payload[k] = v
	}
	b, _ := json.Marshal(payload)
	return b
}
