package repository

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/migration-cockpit-service/internal/migdb"
)

func TestParseMappingConfig(t *testing.T) {
	cfg, err := ParseMappingConfig([]byte(`{"requiredFields":[" code ","name","code",""],"uniqueFields":["code"],"extra":true}`))
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(cfg.RequiredFields) != 2 || cfg.RequiredFields[0] != "code" || cfg.RequiredFields[1] != "name" {
		t.Fatalf("required fields not cleaned: %+v", cfg.RequiredFields)
	}
	if len(cfg.UniqueFields) != 1 || cfg.UniqueFields[0] != "code" {
		t.Fatalf("unique fields not cleaned: %+v", cfg.UniqueFields)
	}
	if _, err := ParseMappingConfig([]byte(`[]`)); err == nil {
		t.Fatal("array mappingConfig should fail")
	}
	if _, err := ParseMappingConfig([]byte(`{"requiredFields":"code"}`)); err == nil {
		t.Fatal("non-array requiredFields should fail")
	}
	empty, err := ParseMappingConfig(nil)
	if err != nil || len(empty.RequiredFields) != 0 {
		t.Fatalf("nil config should be empty: %+v %v", empty, err)
	}
}

func TestValidateRows(t *testing.T) {
	cfg := MappingConfig{RequiredFields: []string{"code", "name"}, UniqueFields: []string{"code"}}
	rows := []migdb.MigStagingRow{
		{ID: uuid.New(), RowNo: 1, RawData: []byte(`{"code":" A01 ","name":" Item A "}`)},
		{ID: uuid.New(), RowNo: 2, RawData: []byte(`{"code":"A01","name":""}`)},
		{ID: uuid.New(), RowNo: 3, RawData: []byte(`{"code":"B02","name":"Item B"}`)},
		{ID: uuid.New(), RowNo: 4, RawData: []byte(`[]`)},
		{ID: uuid.New(), RowNo: 5, RawData: []byte(`{}`)},
	}
	out := ValidateRows(cfg, rows)
	if len(out) != 5 {
		t.Fatalf("expected 5 results, got %d", len(out))
	}
	if out[0].Status != "Valid" || out[0].ErrorCount != 0 {
		t.Fatalf("row 1 should be valid: %+v", out[0])
	}
	if !strings.Contains(string(out[0].NormalizedData), `"code":"A01"`) || !strings.Contains(string(out[0].NormalizedData), `"name":"Item A"`) {
		t.Fatalf("row 1 not trimmed: %s", out[0].NormalizedData)
	}
	if out[1].Status != "Invalid" || out[1].ErrorCount != 2 {
		t.Fatalf("row 2 should have 2 errors: %+v", out[1])
	}
	codes := []string{out[1].Issues[0].Code, out[1].Issues[1].Code}
	joined := strings.Join(codes, ",")
	if !strings.Contains(joined, "REQUIRED_FIELD") || !strings.Contains(joined, "DUPLICATE_VALUE") {
		t.Fatalf("row 2 issues mismatch: %+v", out[1].Issues)
	}
	if out[2].Status != "Valid" {
		t.Fatalf("row 3 should be valid: %+v", out[2])
	}
	if out[3].Status != "Invalid" || out[3].Issues[0].Code != "INVALID_ROW" {
		t.Fatalf("row 4 should be INVALID_ROW: %+v", out[3])
	}
	if out[4].Status != "Invalid" || out[4].Issues[0].Code != "EMPTY_ROW" {
		t.Fatalf("row 5 should flag emptiness: %+v", out[4])
	}
}

func TestParseCSVRows(t *testing.T) {
	raw := []byte("\xEF\xBB\xBFcode,name\nA01,Item A\nB02,\"Item, B\"\n")
	rows, err := ParseCSVRows(raw)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if len(rows) != 2 || rows[0].RowNo != 1 || rows[1].RowNo != 2 {
		t.Fatalf("unexpected rows: %+v", rows)
	}
	if string(rows[1].Data) != `{"code":"B02","name":"Item, B"}` {
		t.Fatalf("row 2 data = %s", rows[1].Data)
	}
	if _, err := ParseCSVRows([]byte("code,code\nA,B\n")); err == nil {
		t.Fatal("duplicate header should fail")
	}
	if _, err := ParseCSVRows([]byte("code,name\n")); err == nil {
		t.Fatal("header-only CSV should fail")
	}
	if _, err := ParseCSVRows([]byte("")); err == nil {
		t.Fatal("empty CSV should fail")
	}
}

func TestBatchEventPayload(t *testing.T) {
	batch := migdb.MigStagingBatch{
		ID: uuid.New(), ProjectID: uuid.New(), MappingID: uuid.New(),
		BatchNo: "MB-1", Status: "Validated", RowCount: 5, ValidCount: 4, ErrorCount: 2, WarningCount: 0,
	}
	mapping := migdb.MigMigrationObjectMapping{ObjectType: "Material", SourceObject: "items.csv", TargetObject: "md.item"}
	raw := batchEventPayload(batch, "CUTOVER-2026", mapping, map[string]any{"validatedBy": "u1", "skip": ""})
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatalf("payload invalid: %v", err)
	}
	if payload["projectCode"] != "CUTOVER-2026" || payload["objectType"] != "Material" || payload["sourceObject"] != "items.csv" {
		t.Fatalf("payload mismatch: %s", raw)
	}
	if payload["invalidCount"].(float64) != 1 || payload["validatedBy"] != "u1" {
		t.Fatalf("payload counts mismatch: %s", raw)
	}
	if _, ok := payload["skip"]; ok {
		t.Fatalf("empty extra should be skipped: %s", raw)
	}
}
