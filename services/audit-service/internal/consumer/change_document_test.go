package consumer

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"
)

func TestBuildChangeDocumentDiffsSnapshots(t *testing.T) {
	entityID := uuid.New()
	payload := []byte(`{
		"code": "BP-001",
		"changeType": "U",
		"reason": "  credit review  ",
		"before": {"code":"BP-001","name":"Old Name","creditLimit":"1000.0000","isCreditBlocked":false,"removed":"x","empty":"was"},
		"after":  {"code":"BP-001","name":"New Name","creditLimit":"2500.0000","isCreditBlocked":true,"added":"y","empty":null}
	}`)

	doc, beforeRaw, reason := buildChangeDocument("masterdata.party.upserted", "BusinessPartner", &entityID, nil, uuid.Nil, payload)
	if doc == nil {
		t.Fatal("expected change document")
	}
	if doc.ChangeType != "U" || doc.EntityType != "BusinessPartner" || doc.EntityID == nil || *doc.EntityID != entityID {
		t.Fatalf("unexpected header: %+v", doc)
	}
	if reason == nil || *reason != "credit review" || doc.Reason == nil || *doc.Reason != "credit review" {
		t.Fatalf("expected trimmed reason, got %v / %v", reason, doc.Reason)
	}
	var before map[string]any
	if err := json.Unmarshal(beforeRaw, &before); err != nil || before["name"] != "Old Name" {
		t.Fatalf("expected raw before snapshot, got %s err=%v", beforeRaw, err)
	}

	got := make(map[string][2]string, len(doc.Items))
	for _, item := range doc.Items {
		oldV, newV := "", ""
		if item.OldValue != nil {
			oldV = *item.OldValue
		}
		if item.NewValue != nil {
			newV = *item.NewValue
		}
		got[item.FieldName] = [2]string{oldV, newV}
	}
	if len(got) != 6 {
		t.Fatalf("expected 6 changed fields, got %d: %+v", len(got), doc.Items)
	}
	want := map[string][2]string{
		"name":            {"Old Name", "New Name"},
		"creditLimit":     {"1000.0000", "2500.0000"},
		"isCreditBlocked": {"false", "true"},
		"removed":         {"x", ""},
		"added":           {"", "y"},
		"empty":           {"was", ""},
	}
	for field, pair := range want {
		if got[field] != pair {
			t.Errorf("field %s: got %v, want %v", field, got[field], pair)
		}
	}
	if got["code"] != [2]string{"", ""} {
		t.Errorf("unchanged field should be omitted: %v", got["code"])
	}
}

func TestBuildChangeDocumentInfersCreateAndDelete(t *testing.T) {
	created, _, _ := buildChangeDocument("t", "Item", nil, nil, uuid.Nil, []byte(`{"after":{"code":"I-1","active":true}}`))
	if created == nil || created.ChangeType != "I" || len(created.Items) != 2 {
		t.Fatalf("unexpected create doc: %+v", created)
	}
	for _, item := range created.Items {
		if item.OldValue != nil {
			t.Fatalf("create should have nil old value, got %v for %s", *item.OldValue, item.FieldName)
		}
	}

	deleted, _, _ := buildChangeDocument("t", "Item", nil, nil, uuid.Nil, []byte(`{"before":{"code":"I-1"}}`))
	if deleted == nil || deleted.ChangeType != "D" || len(deleted.Items) != 1 || deleted.Items[0].NewValue != nil {
		t.Fatalf("unexpected delete doc: %+v", deleted)
	}

	if doc, before, _ := buildChangeDocument("t", "Item", nil, nil, uuid.Nil, []byte(`{"code":"I-1"}`)); doc != nil || before != nil {
		t.Fatalf("expected nil document without snapshots, got doc=%+v before=%s", doc, before)
	}
}
