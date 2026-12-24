package repository

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/job-scheduler-service/internal/jobdb"
)

func TestFormatNumber(t *testing.T) {
	obj := jobdb.JobNumberRangeObject{Prefix: "INV-", Suffix: "/FY26", Padding: 5}
	if got := formatNumber(obj, 42); got != "INV-00042/FY26" {
		t.Fatalf("formatNumber padded = %q", got)
	}
	obj.Padding = 0
	if got := formatNumber(obj, 42); got != "INV-42/FY26" {
		t.Fatalf("formatNumber unpadded = %q", got)
	}
	obj.Padding = 2
	if got := formatNumber(obj, 12345); got != "INV-12345/FY26" {
		t.Fatalf("formatNumber wider than padding = %q", got)
	}
}

func TestRunEventPayload(t *testing.T) {
	runID := uuid.New()
	defID := uuid.New()
	triggeredBy := uuid.New()
	msg := "boom"
	run := jobdb.JobJobRun{
		ID:              runID,
		JobDefinitionID: defID,
		RunNo:           "RUN-1",
		Status:          "Failed",
		TriggerMode:     "Manual",
		Parameters:      []byte(`{"fiscalYear":2026}`),
		ResultSummary:   []byte(`{"rows":3}`),
		ErrorMessage:    &msg,
		TriggeredBy:     &triggeredBy,
		StartedAt:       pgtype.Timestamptz{Time: time.Unix(0, 0).UTC(), Valid: true},
	}
	def := jobdb.JobJobDefinition{ID: defID, Code: "CKMLCP", JobType: "MRP"}
	raw := runEventPayload(run, def, map[string]any{"cancelled": true, "empty": ""})
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("payload not valid JSON: %v (%s)", err, raw)
	}
	want := map[string]any{
		"runId":           runID.String(),
		"runNo":           "RUN-1",
		"jobDefinitionId": defID.String(),
		"jobCode":         "CKMLCP",
		"jobType":         "MRP",
		"status":          "Failed",
		"triggerMode":     "Manual",
		"errorMessage":    "boom",
		"triggeredBy":     triggeredBy.String(),
		"cancelled":       true,
	}
	for k, v := range want {
		if payload[k] != v {
			t.Errorf("payload[%q] = %v, want %v", k, payload[k], v)
		}
	}
	if _, ok := payload["empty"]; ok {
		t.Errorf("empty extra key should be omitted: %s", raw)
	}
	if payload["parameters"].(map[string]any)["fiscalYear"].(float64) != 2026 {
		t.Errorf("parameters missing: %s", raw)
	}
	if payload["resultSummary"].(map[string]any)["rows"].(float64) != 3 {
		t.Errorf("resultSummary missing: %s", raw)
	}
	if _, ok := payload["finishedAt"]; ok {
		t.Errorf("finishedAt should be omitted when invalid: %s", raw)
	}
	if !strings.HasPrefix(payload["startedAt"].(string), "1970-01-01") {
		t.Errorf("startedAt = %v", payload["startedAt"])
	}
}
