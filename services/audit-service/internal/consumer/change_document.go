package consumer

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/audit-service/internal/repository"
)

// buildChangeDocument extracts optional producer-supplied before/after snapshots
// from the event payload and diffs their fields for audit.change_document_*.
// It also returns the raw before snapshot (for audit_log.before_value) and reason.
func buildChangeDocument(eventType, entityType string, entityID, actorID *uuid.UUID, corrID uuid.UUID, data []byte) (*repository.ChangeDocument, []byte, *string) {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, nil, nil
	}

	var beforeRaw []byte
	if v, ok := raw["before"]; ok && !isJSONNull(v) {
		beforeRaw = append([]byte(nil), v...)
	}
	var reason *string
	if v, ok := raw["reason"]; ok {
		var s string
		if json.Unmarshal(v, &s) == nil && strings.TrimSpace(s) != "" {
			trimmed := strings.TrimSpace(s)
			reason = &trimmed
		}
	}

	before, hasBefore := decodeObject(raw["before"])
	after, hasAfter := decodeObject(raw["after"])
	if !hasBefore && !hasAfter {
		return nil, beforeRaw, reason
	}

	changeType := ""
	if v, ok := raw["changeType"]; ok {
		var s string
		if json.Unmarshal(v, &s) == nil {
			switch strings.ToUpper(strings.TrimSpace(s)) {
			case "I", "U", "D":
				changeType = strings.ToUpper(strings.TrimSpace(s))
			}
		}
	}
	if changeType == "" {
		switch {
		case hasBefore && !hasAfter:
			changeType = "D"
		case !hasBefore && hasAfter:
			changeType = "I"
		default:
			changeType = "U"
		}
	}

	items := diffSnapshots(before, hasBefore, after, hasAfter)
	if len(items) == 0 {
		return nil, beforeRaw, reason
	}
	return &repository.ChangeDocument{
		ChangeType:    changeType,
		EntityType:    entityType,
		EntityID:      entityID,
		Action:        eventType,
		ActorID:       actorID,
		CorrelationID: corrID,
		Reason:        reason,
		Items:         items,
	}, beforeRaw, reason
}

func isJSONNull(v json.RawMessage) bool {
	return strings.TrimSpace(string(v)) == "null"
}

func decodeObject(v json.RawMessage) (map[string]any, bool) {
	if len(v) == 0 || isJSONNull(v) {
		return nil, false
	}
	var out map[string]any
	if err := json.Unmarshal(v, &out); err != nil || out == nil {
		return nil, false
	}
	return out, true
}

func diffSnapshots(before map[string]any, hasBefore bool, after map[string]any, hasAfter bool) []repository.ChangeDocumentItem {
	keys := make(map[string]struct{}, len(before)+len(after))
	for k := range before {
		keys[k] = struct{}{}
	}
	for k := range after {
		keys[k] = struct{}{}
	}
	ordered := make([]string, 0, len(keys))
	for k := range keys {
		ordered = append(ordered, k)
	}
	sort.Strings(ordered)

	items := make([]repository.ChangeDocumentItem, 0, len(ordered))
	for _, key := range ordered {
		var oldVal, newVal any
		var hasOld, hasNew bool
		if hasBefore {
			oldVal, hasOld = before[key]
		}
		if hasAfter {
			newVal, hasNew = after[key]
		}
		if hasOld && hasNew && reflect.DeepEqual(oldVal, newVal) {
			continue
		}
		if !hasOld && !hasNew {
			continue
		}
		items = append(items, repository.ChangeDocumentItem{
			FieldName: key,
			OldValue:  formatFieldValue(oldVal, hasOld),
			NewValue:  formatFieldValue(newVal, hasNew),
		})
	}
	return items
}

func formatFieldValue(v any, present bool) *string {
	if !present || v == nil {
		return nil
	}
	switch x := v.(type) {
	case string:
		return &x
	case bool:
		if x {
			s := "true"
			return &s
		}
		s := "false"
		return &s
	default:
		b, err := json.Marshal(x)
		if err != nil {
			return nil
		}
		s := string(b)
		return &s
	}
}
