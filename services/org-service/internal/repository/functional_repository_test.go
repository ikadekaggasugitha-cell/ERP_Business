package repository

import "testing"

func TestFunctionalUnitTypeValidation(t *testing.T) {
	for _, valid := range []string{
		"COMPANY_CODE", "CONTROLLING_AREA", "CREDIT_CONTROL_AREA", "PLANT",
		"STORAGE_LOCATION", "PURCHASING_ORG", "SALES_ORG", "DISTRIBUTION_CHANNEL",
		"SHIPPING_POINT",
	} {
		if !ValidFunctionalUnitType(valid) {
			t.Errorf("expected %q to be a valid functional unit type", valid)
		}
	}
	if ValidFunctionalUnitType("BOGUS") {
		t.Error("expected BOGUS to be rejected")
	}
}

func TestFunctionalAssignmentPairs(t *testing.T) {
	valid := map[string][2]string{
		"COMPANY_CODE_CONTROLLING_AREA":    {"COMPANY_CODE", "CONTROLLING_AREA"},
		"COMPANY_CODE_CREDIT_CONTROL_AREA": {"COMPANY_CODE", "CREDIT_CONTROL_AREA"},
		"COMPANY_CODE_PLANT":               {"COMPANY_CODE", "PLANT"},
		"PLANT_STORAGE_LOCATION":           {"PLANT", "STORAGE_LOCATION"},
		"PLANT_PURCHASING_ORG":             {"PLANT", "PURCHASING_ORG"},
		"PLANT_SALES_ORG":                  {"PLANT", "SALES_ORG"},
		"PLANT_SHIPPING_POINT":             {"PLANT", "SHIPPING_POINT"},
		"SALES_ORG_DISTRIBUTION_CHANNEL":   {"SALES_ORG", "DISTRIBUTION_CHANNEL"},
	}
	for assignmentType, want := range valid {
		src, dst, ok := FunctionalAssignmentPair(assignmentType)
		if !ok || src != want[0] || dst != want[1] {
			t.Errorf("pair(%q) = (%q, %q, %v), want %v", assignmentType, src, dst, ok, want)
		}
		if !ValidFunctionalAssignmentType(assignmentType) {
			t.Errorf("expected %q to be valid", assignmentType)
		}
	}
	if _, _, ok := FunctionalAssignmentPair("BOGUS"); ok {
		t.Error("expected BOGUS pair lookup to fail")
	}
	if ValidFunctionalAssignmentType("BOGUS") {
		t.Error("expected BOGUS assignment type to be rejected")
	}
}
