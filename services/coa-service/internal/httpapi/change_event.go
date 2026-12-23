package httpapi

import (
	"encoding/json"

	"github.com/google/uuid"
)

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

func accountChangeSnapshot(code, name, accountType string, accountClass *string, isControl, isMonetary, allowPosting bool, parentID *uuid.UUID) map[string]any {
	var parent any
	if parentID != nil {
		parent = parentID.String()
	}
	return map[string]any{
		"code": code, "name": name, "accountType": accountType, "accountClass": accountClass,
		"isControl": isControl, "isMonetary": isMonetary, "allowPosting": allowPosting, "parentId": parent,
	}
}
