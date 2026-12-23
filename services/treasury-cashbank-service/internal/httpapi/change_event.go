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

func bankAccountChangeSnapshot(code, bankName, accountNo, currencyCode string, glAccountID uuid.UUID) map[string]any {
	return map[string]any{
		"code": code, "bankName": bankName, "accountNo": accountNo,
		"currencyCode": currencyCode, "glAccountId": glAccountID.String(),
	}
}
