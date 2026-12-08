package httpapi

import (
	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type employeeMutationReq struct {
	EmployeeNo  string `json:"employeeNo"`
	FullName    string `json:"fullName"`
	NationalID  string `json:"nationalId"`
	DateOfBirth string `json:"dateOfBirth"`
	Email       string `json:"email"`
	HireDate    string `json:"hireDate"`
	UserRefID   string `json:"userRefId"`
}

func hrOrgInScope(scope []uuid.UUID, target uuid.UUID) bool {
	if target == platform.SystemOrgID {
		return false
	}
	for _, id := range scope {
		if id == target {
			return true
		}
	}
	return false
}
