package repository

import "testing"

func TestPartyRoleAndPartnerFunctionCodeValidation(t *testing.T) {
	for _, valid := range []string{"CUSTOMER", "VENDOR", "EMPLOYEE", "BANK"} {
		if !ValidPartyRoleCode(valid) {
			t.Errorf("expected %q to be a valid party role", valid)
		}
	}
	if ValidPartyRoleCode("ALIEN") {
		t.Error("expected ALIEN party role to be rejected")
	}

	for _, valid := range []string{"SOLD_TO", "SHIP_TO", "BILL_TO", "PAYER"} {
		if !ValidPartnerFunctionCode(valid) {
			t.Errorf("expected %q to be a valid partner function", valid)
		}
	}
	if ValidPartnerFunctionCode("WRONG") {
		t.Error("expected WRONG partner function to be rejected")
	}
}
