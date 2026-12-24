package repository

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/migration-cockpit-service/internal/migdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

var (
	ErrVersionConflict        = errors.New("staging batch version conflict")
	ErrProjectNotFound        = errors.New("migration project not found")
	ErrMappingNotFound        = errors.New("migration object mapping not found")
	ErrMappingProjectMismatch = errors.New("mapping does not belong to project")
	ErrMappingInactive        = errors.New("migration object mapping is inactive")
	ErrBatchLocked            = errors.New("staging batch already executed")
	ErrBatchNotValidated      = errors.New("staging batch must be validated first")
	ErrBatchHasErrors         = errors.New("staging batch has validation errors")
	ErrNoStagingRows          = errors.New("staging batch has no rows")
	ErrDuplicateRowNo         = errors.New("duplicate rowNo")
)

const (
	EventBatchValidated = "migration.batch.validated"
	EventBatchExecuted  = "migration.batch.executed"
)

// MappingConfig controls the row checks run by /validate.
type MappingConfig struct {
	RequiredFields []string `json:"requiredFields"`
	UniqueFields   []string `json:"uniqueFields"`
}

// RowUpload is one normalized staging row ready to persist.
type RowUpload struct {
	RowNo int32
	Data  []byte
}

// ValidationIssue is a single per-field problem recorded in staging_error.
type ValidationIssue struct {
	Field    string
	Code     string
	Message  string
	Severity string
}

// RowValidation is the validation outcome for one staging row.
type RowValidation struct {
	RowID          uuid.UUID
	RowNo          int32
	Status         string
	ErrorCount     int32
	NormalizedData []byte
	Issues         []ValidationIssue
}

type MigrationRepository struct {
	db *platform.DB
	q  *migdb.Queries
}

func NewMigrationRepository(db *platform.DB) *MigrationRepository {
	var q *migdb.Queries
	if db != nil && db.Pool != nil {
		q = migdb.New(db.Pool)
	}
	return &MigrationRepository{db: db, q: q}
}

// ParseMappingConfig validates mapping_config JSON and returns the trimmed,
// de-duplicated required/unique field lists.
func ParseMappingConfig(raw []byte) (MappingConfig, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return MappingConfig{}, nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(trimmed, &obj); err != nil || obj == nil {
		return MappingConfig{}, errors.New("mappingConfig harus berupa objek JSON")
	}
	var cfg MappingConfig
	if err := json.Unmarshal(trimmed, &cfg); err != nil {
		return MappingConfig{}, errors.New("requiredFields dan uniqueFields harus berupa array string")
	}
	cfg.RequiredFields = cleanFields(cfg.RequiredFields)
	cfg.UniqueFields = cleanFields(cfg.UniqueFields)
	return cfg, nil
}

func cleanFields(in []string) []string {
	out := make([]string, 0, len(in))
	seen := map[string]bool{}
	for _, f := range in {
		f = strings.TrimSpace(f)
		if f == "" || seen[f] {
			continue
		}
		seen[f] = true
		out = append(out, f)
	}
	return out
}

// ValidateRows applies required/unique field checks to each staging row.
func ValidateRows(cfg MappingConfig, rows []migdb.MigStagingRow) []RowValidation {
	out := make([]RowValidation, 0, len(rows))
	seen := map[string]map[string]int32{}
	for _, row := range rows {
		rv := RowValidation{RowID: row.ID, RowNo: row.RowNo, Status: "Valid"}
		var obj map[string]any
		invalidJSON := json.Unmarshal(row.RawData, &obj) != nil || obj == nil
		if invalidJSON {
			rv.addIssue("", "INVALID_ROW", "rawData harus berupa objek JSON")
			rv.NormalizedData = []byte(`{}`)
		} else {
			normalized := make(map[string]any, len(obj))
			for k, v := range obj {
				if s, ok := v.(string); ok {
					v = strings.TrimSpace(s)
				}
				normalized[k] = v
			}
			if len(normalized) == 0 {
				rv.addIssue("", "EMPTY_ROW", "data baris tidak boleh kosong")
			}
			for _, f := range cfg.RequiredFields {
				val, ok := normalized[f]
				if !ok || isEmptyValue(val) {
					rv.addIssue(f, "REQUIRED_FIELD", "field "+f+" wajib diisi")
				}
			}
			for _, f := range cfg.UniqueFields {
				val, ok := normalized[f]
				if !ok || isEmptyValue(val) {
					continue
				}
				key := canonicalValue(val)
				if first, exists := seen[f][key]; exists {
					rv.addIssue(f, "DUPLICATE_VALUE", fmt.Sprintf("nilai field %s duplikat dengan baris %d", f, first))
					continue
				}
				if seen[f] == nil {
					seen[f] = map[string]int32{}
				}
				seen[f][key] = row.RowNo
			}
			b, err := json.Marshal(normalized)
			if err != nil {
				b = []byte(`{}`)
			}
			rv.NormalizedData = b
		}
		if len(rv.Issues) > 0 {
			rv.Status = "Invalid"
			rv.ErrorCount = int32(len(rv.Issues))
		}
		out = append(out, rv)
	}
	return out
}

func (r *RowValidation) addIssue(field, code, msg string) {
	r.Issues = append(r.Issues, ValidationIssue{Field: field, Code: code, Message: msg, Severity: "Error"})
}

func isEmptyValue(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case string:
		return strings.TrimSpace(t) == ""
	case []any:
		return len(t) == 0
	case map[string]any:
		return len(t) == 0
	}
	return false
}

func canonicalValue(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprint(v)
	}
	return string(b)
}

// ParseCSVRows converts a UTF-8 CSV payload (header row + data rows) into
// staging row uploads. Row numbers start at 1 for the first data row.
func ParseCSVRows(raw []byte) ([]RowUpload, error) {
	raw = bytes.TrimPrefix(raw, []byte{0xEF, 0xBB, 0xBF})
	reader := csv.NewReader(bytes.NewReader(raw))
	reader.TrimLeadingSpace = true
	header, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return nil, errors.New("CSV tidak memiliki header")
	}
	if err != nil {
		return nil, errors.New("CSV tidak valid: " + err.Error())
	}
	seenHeader := map[string]bool{}
	for i, h := range header {
		h = strings.TrimSpace(h)
		if h == "" {
			return nil, fmt.Errorf("nama kolom header ke-%d kosong", i+1)
		}
		if seenHeader[h] {
			return nil, fmt.Errorf("nama kolom header duplikat: %s", h)
		}
		seenHeader[h] = true
		header[i] = h
	}
	var out []RowUpload
	for {
		rec, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, errors.New("CSV tidak valid: " + err.Error())
		}
		obj := make(map[string]any, len(header))
		for i, h := range header {
			if i < len(rec) {
				obj[h] = rec[i]
			} else {
				obj[h] = ""
			}
		}
		b, err := json.Marshal(obj)
		if err != nil {
			return nil, err
		}
		out = append(out, RowUpload{RowNo: int32(len(out) + 1), Data: b})
	}
	if len(out) == 0 {
		return nil, errors.New("CSV tidak memiliki baris data")
	}
	return out, nil
}

// ---- projects ---------------------------------------------------------------

func (r *MigrationRepository) CreateProject(ctx context.Context, scope []uuid.UUID, arg migdb.CreateProjectParams) (migdb.MigMigrationProject, error) {
	var out migdb.MigMigrationProject
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).CreateProject(ctx, arg)
		return e
	})
	return out, err
}

func (r *MigrationRepository) GetProject(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (migdb.MigMigrationProject, error) {
	var out migdb.MigMigrationProject
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetProject(ctx, id)
		return e
	})
	return out, err
}

func (r *MigrationRepository) ListProjects(ctx context.Context, scope []uuid.UUID, arg migdb.ListProjectsParams) ([]migdb.MigMigrationProject, int64, error) {
	var rows []migdb.MigMigrationProject
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListProjects(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountProjects(ctx, arg.Status)
		return e
	})
	return rows, total, err
}

func (r *MigrationRepository) UpdateProject(ctx context.Context, scope []uuid.UUID, arg migdb.UpdateProjectParams) (migdb.MigMigrationProject, error) {
	var out migdb.MigMigrationProject
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).UpdateProject(ctx, arg)
		return e
	})
	return out, err
}

func (r *MigrationRepository) DeleteProject(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		n, e = r.q.WithTx(tx).DeleteProject(ctx, migdb.DeleteProjectParams{
			ID: id, RowVersion: rowVersion, UpdatedBy: &actor,
		})
		return e
	})
	return n, err
}

// ---- object mappings ---------------------------------------------------------

func (r *MigrationRepository) CreateMapping(ctx context.Context, scope []uuid.UUID, arg migdb.CreateMappingParams) (migdb.MigMigrationObjectMapping, error) {
	var out migdb.MigMigrationObjectMapping
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetProject(ctx, arg.ProjectID); e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return ErrProjectNotFound
			}
			return e
		}
		var e error
		out, e = q.CreateMapping(ctx, arg)
		return e
	})
	return out, err
}

func (r *MigrationRepository) GetMapping(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (migdb.MigMigrationObjectMapping, error) {
	var out migdb.MigMigrationObjectMapping
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetMapping(ctx, id)
		return e
	})
	return out, err
}

func (r *MigrationRepository) ListMappings(ctx context.Context, scope []uuid.UUID, arg migdb.ListMappingsParams) ([]migdb.MigMigrationObjectMapping, int64, error) {
	var rows []migdb.MigMigrationObjectMapping
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListMappings(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountMappings(ctx, migdb.CountMappingsParams{ProjectID: arg.ProjectID, ObjectType: arg.ObjectType})
		return e
	})
	return rows, total, err
}

func (r *MigrationRepository) UpdateMapping(ctx context.Context, scope []uuid.UUID, arg migdb.UpdateMappingParams) (migdb.MigMigrationObjectMapping, error) {
	var out migdb.MigMigrationObjectMapping
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).UpdateMapping(ctx, arg)
		return e
	})
	return out, err
}

func (r *MigrationRepository) DeleteMapping(ctx context.Context, scope []uuid.UUID, id uuid.UUID, rowVersion int32, actor uuid.UUID) (int64, error) {
	var n int64
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		n, e = r.q.WithTx(tx).DeleteMapping(ctx, migdb.DeleteMappingParams{
			ID: id, RowVersion: rowVersion, UpdatedBy: &actor,
		})
		return e
	})
	return n, err
}

// ---- staging batches ---------------------------------------------------------

func (r *MigrationRepository) CreateBatch(ctx context.Context, scope []uuid.UUID, arg migdb.CreateBatchParams) (migdb.MigStagingBatch, error) {
	var out migdb.MigStagingBatch
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetProject(ctx, arg.ProjectID); e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return ErrProjectNotFound
			}
			return e
		}
		mapping, e := q.GetMapping(ctx, arg.MappingID)
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return ErrMappingNotFound
			}
			return e
		}
		if mapping.ProjectID != arg.ProjectID {
			return ErrMappingProjectMismatch
		}
		if !mapping.IsActive {
			return ErrMappingInactive
		}
		out, e = q.CreateBatch(ctx, arg)
		return e
	})
	return out, err
}

func (r *MigrationRepository) GetBatch(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (migdb.MigStagingBatch, error) {
	var out migdb.MigStagingBatch
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		var e error
		out, e = r.q.WithTx(tx).GetBatch(ctx, id)
		return e
	})
	return out, err
}

func (r *MigrationRepository) ListBatches(ctx context.Context, scope []uuid.UUID, arg migdb.ListBatchesParams) ([]migdb.MigStagingBatch, int64, error) {
	var rows []migdb.MigStagingBatch
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		var e error
		if rows, e = q.ListBatches(ctx, arg); e != nil {
			return e
		}
		total, e = q.CountBatches(ctx, migdb.CountBatchesParams{ProjectID: arg.ProjectID, Status: arg.Status})
		return e
	})
	return rows, total, err
}

func (r *MigrationRepository) UploadRows(
	ctx context.Context,
	scope []uuid.UUID,
	batchID uuid.UUID,
	rowVersion int32,
	sourceFormat string,
	actor uuid.UUID,
	rows []RowUpload,
) (migdb.MigStagingBatch, error) {
	var out migdb.MigStagingBatch
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		batch, e := q.GetBatchForUpdate(ctx, batchID)
		if e != nil {
			return e
		}
		if batch.RowVersion != rowVersion {
			return ErrVersionConflict
		}
		if batch.Status == "Executed" {
			return ErrBatchLocked
		}
		seen := map[int32]bool{}
		for _, row := range rows {
			if row.RowNo <= 0 {
				return fmt.Errorf("rowNo harus > 0")
			}
			if seen[row.RowNo] {
				return ErrDuplicateRowNo
			}
			seen[row.RowNo] = true
		}
		if e = q.DeleteErrorsByBatch(ctx, batchID); e != nil {
			return e
		}
		if e = q.DeleteRowsByBatch(ctx, batchID); e != nil {
			return e
		}
		for _, row := range rows {
			if _, e = q.InsertStagingRow(ctx, migdb.InsertStagingRowParams{
				OrganizationID: batch.OrganizationID,
				BatchID:        batch.ID,
				RowNo:          row.RowNo,
				RawData:        row.Data,
				CreatedBy:      actor,
			}); e != nil {
				return e
			}
		}
		out, e = q.MarkBatchUploaded(ctx, migdb.MarkBatchUploadedParams{
			ID:           batch.ID,
			RowVersion:   batch.RowVersion,
			SourceFormat: sourceFormat,
			RowCount:     int32(len(rows)),
			UpdatedBy:    &actor,
		})
		return e
	})
	return out, err
}

func (r *MigrationRepository) ValidateBatch(
	ctx context.Context,
	scope []uuid.UUID,
	batchID uuid.UUID,
	rowVersion int32,
	actor, corr uuid.UUID,
) (migdb.MigStagingBatch, error) {
	var out migdb.MigStagingBatch
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		batch, e := q.GetBatchForUpdate(ctx, batchID)
		if e != nil {
			return e
		}
		if batch.RowVersion != rowVersion {
			return ErrVersionConflict
		}
		if batch.Status == "Executed" {
			return ErrBatchLocked
		}
		mapping, e := q.GetMapping(ctx, batch.MappingID)
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return ErrMappingNotFound
			}
			return e
		}
		if !mapping.IsActive {
			return ErrMappingInactive
		}
		rows, e := q.ListAllRowsByBatch(ctx, batch.ID)
		if e != nil {
			return e
		}
		if len(rows) == 0 {
			return ErrNoStagingRows
		}
		cfg, e := ParseMappingConfig(mapping.MappingConfig)
		if e != nil {
			return e
		}
		results := ValidateRows(cfg, rows)
		if e = q.DeleteErrorsByBatch(ctx, batch.ID); e != nil {
			return e
		}
		var validRows, errorCount, warningCount int32
		for _, rv := range results {
			if rv.Status == "Valid" {
				validRows++
			}
			errorCount += rv.ErrorCount
			for _, issue := range rv.Issues {
				if issue.Severity == "Warning" {
					warningCount++
				}
				if _, ie := q.InsertStagingError(ctx, migdb.InsertStagingErrorParams{
					OrganizationID: batch.OrganizationID,
					BatchID:        batch.ID,
					RowID:          rv.RowID,
					RowNo:          rv.RowNo,
					Field:          issue.Field,
					Code:           issue.Code,
					Message:        issue.Message,
					Severity:       issue.Severity,
					CreatedBy:      actor,
				}); ie != nil {
					return ie
				}
			}
			if e = q.UpdateRowValidation(ctx, migdb.UpdateRowValidationParams{
				ID:             rv.RowID,
				Status:         rv.Status,
				NormalizedData: rv.NormalizedData,
				ErrorCount:     rv.ErrorCount,
			}); e != nil {
				return e
			}
		}
		rowCount := int32(len(results))
		summary, _ := json.Marshal(map[string]any{
			"totalRows":    rowCount,
			"validRows":    validRows,
			"invalidRows":  rowCount - validRows,
			"errorCount":   errorCount,
			"warningCount": warningCount,
			"objectType":   mapping.ObjectType,
			"targetObject": mapping.TargetObject,
		})
		out, e = q.MarkBatchValidated(ctx, migdb.MarkBatchValidatedParams{
			ID:           batch.ID,
			RowVersion:   batch.RowVersion,
			RowCount:     rowCount,
			ValidCount:   validRows,
			ErrorCount:   errorCount,
			WarningCount: warningCount,
			Summary:      summary,
			UpdatedBy:    &actor,
		})
		if e != nil {
			return e
		}
		return q.InsertOutbox(ctx, migdb.InsertOutboxParams{
			AggregateType:  "StagingBatch",
			AggregateID:    out.ID,
			EventType:      EventBatchValidated,
			Payload:        batchEventPayload(out, projectCode(ctx, q, out.ProjectID), mapping, map[string]any{"validatedBy": actor.String()}),
			OrganizationID: out.OrganizationID,
			CorrelationID:  corr,
		})
	})
	return out, err
}

func (r *MigrationRepository) SimulateBatch(
	ctx context.Context,
	scope []uuid.UUID,
	batchID uuid.UUID,
	rowVersion int32,
	actor uuid.UUID,
) (migdb.MigStagingBatch, error) {
	var out migdb.MigStagingBatch
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		batch, e := q.GetBatchForUpdate(ctx, batchID)
		if e != nil {
			return e
		}
		if batch.RowVersion != rowVersion {
			return ErrVersionConflict
		}
		if batch.Status == "Executed" {
			return ErrBatchLocked
		}
		if batch.Status != "Validated" && batch.Status != "Simulated" {
			return ErrBatchNotValidated
		}
		mapping, e := q.GetMapping(ctx, batch.MappingID)
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return ErrMappingNotFound
			}
			return e
		}
		if e = q.MarkRowsStatus(ctx, migdb.MarkRowsStatusParams{
			BatchID: batch.ID, Status: "Valid", Status_2: "Simulated",
		}); e != nil {
			return e
		}
		summary, _ := json.Marshal(map[string]any{
			"simulation":   true,
			"wouldImport":  batch.ValidCount,
			"wouldFail":    batch.RowCount - batch.ValidCount,
			"errorCount":   batch.ErrorCount,
			"objectType":   mapping.ObjectType,
			"targetObject": mapping.TargetObject,
		})
		out, e = q.MarkBatchSimulated(ctx, migdb.MarkBatchSimulatedParams{
			ID: batch.ID, RowVersion: batch.RowVersion, Summary: summary, UpdatedBy: &actor,
		})
		return e
	})
	return out, err
}

func (r *MigrationRepository) ExecuteBatch(
	ctx context.Context,
	scope []uuid.UUID,
	batchID uuid.UUID,
	rowVersion int32,
	actor, corr uuid.UUID,
) (migdb.MigStagingBatch, error) {
	var out migdb.MigStagingBatch
	err := r.db.WithTenantWriteScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		batch, e := q.GetBatchForUpdate(ctx, batchID)
		if e != nil {
			return e
		}
		if batch.RowVersion != rowVersion {
			return ErrVersionConflict
		}
		if batch.Status == "Executed" {
			return ErrBatchLocked
		}
		if batch.Status != "Validated" && batch.Status != "Simulated" {
			return ErrBatchNotValidated
		}
		if batch.ErrorCount > 0 || batch.ValidCount == 0 || batch.ValidCount != batch.RowCount {
			return ErrBatchHasErrors
		}
		mapping, e := q.GetMapping(ctx, batch.MappingID)
		if e != nil {
			if errors.Is(e, pgx.ErrNoRows) {
				return ErrMappingNotFound
			}
			return e
		}
		if !mapping.IsActive {
			return ErrMappingInactive
		}
		if e = q.MarkRowsStatus(ctx, migdb.MarkRowsStatusParams{
			BatchID: batch.ID, Status: "Valid", Status_2: "Imported",
		}); e != nil {
			return e
		}
		if e = q.MarkRowsStatus(ctx, migdb.MarkRowsStatusParams{
			BatchID: batch.ID, Status: "Simulated", Status_2: "Imported",
		}); e != nil {
			return e
		}
		summary, _ := json.Marshal(map[string]any{
			"executed":     true,
			"importedRows": batch.ValidCount,
			"objectType":   mapping.ObjectType,
			"targetObject": mapping.TargetObject,
			"executedBy":   actor.String(),
		})
		out, e = q.MarkBatchExecuted(ctx, migdb.MarkBatchExecutedParams{
			ID: batch.ID, RowVersion: batch.RowVersion, Summary: summary, UpdatedBy: &actor,
		})
		if e != nil {
			return e
		}
		return q.InsertOutbox(ctx, migdb.InsertOutboxParams{
			AggregateType:  "StagingBatch",
			AggregateID:    out.ID,
			EventType:      EventBatchExecuted,
			Payload:        batchEventPayload(out, projectCode(ctx, q, out.ProjectID), mapping, map[string]any{"executedBy": actor.String()}),
			OrganizationID: out.OrganizationID,
			CorrelationID:  corr,
		})
	})
	return out, err
}

func (r *MigrationRepository) ListErrors(
	ctx context.Context,
	scope []uuid.UUID,
	batchID uuid.UUID,
	severity *string,
	limit, offset int32,
) ([]migdb.MigStagingError, int64, error) {
	var rows []migdb.MigStagingError
	var total int64
	err := r.db.WithOrgReadScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		if _, e := q.GetBatch(ctx, batchID); e != nil {
			return e
		}
		var e error
		if rows, e = q.ListErrorsByBatch(ctx, migdb.ListErrorsByBatchParams{
			BatchID: batchID, Limit: limit, Offset: offset, Severity: severity,
		}); e != nil {
			return e
		}
		total, e = q.CountErrorsByBatch(ctx, migdb.CountErrorsByBatchParams{
			BatchID: batchID, Severity: severity,
		})
		return e
	})
	return rows, total, err
}

// ---- outbox & payloads -------------------------------------------------------

func (r *MigrationRepository) DrainAndPublish(ctx context.Context, batch int32, pub *eventbus.Publisher) (int, error) {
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
					return q.MarkOutboxPublished(ctx, migdb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}

func projectCode(ctx context.Context, q *migdb.Queries, id uuid.UUID) string {
	p, err := q.GetProject(ctx, id)
	if err != nil {
		return ""
	}
	return p.Code
}

func batchEventPayload(batch migdb.MigStagingBatch, projCode string, mapping migdb.MigMigrationObjectMapping, extra map[string]any) []byte {
	payload := map[string]any{
		"batchId":      batch.ID.String(),
		"batchNo":      batch.BatchNo,
		"projectId":    batch.ProjectID.String(),
		"projectCode":  projCode,
		"mappingId":    batch.MappingID.String(),
		"objectType":   mapping.ObjectType,
		"targetObject": mapping.TargetObject,
		"status":       batch.Status,
		"rowCount":     batch.RowCount,
		"validCount":   batch.ValidCount,
		"invalidCount": batch.RowCount - batch.ValidCount,
		"errorCount":   batch.ErrorCount,
		"warningCount": batch.WarningCount,
	}
	if len(mapping.SourceObject) > 0 {
		payload["sourceObject"] = mapping.SourceObject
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
