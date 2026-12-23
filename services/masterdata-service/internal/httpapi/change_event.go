package httpapi

import "encoding/json"

// marshalChangeEvent keeps existing top-level payload fields and adds the
// before/after snapshots consumed by audit-service change documents.
func marshalChangeEvent(base map[string]any, changeType string, before, after map[string]any) []byte {
	if before != nil {
		base["before"] = before
	}
	if after != nil {
		base["after"] = after
	}
	base["changeType"] = changeType
	payload, _ := json.Marshal(base)
	return payload
}
