package httpapi

import (
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/inventory-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func TestInventoryLogisticsQM(t *testing.T) {
	store := newFakeInvStore()
	mux := http.NewServeMux()
	NewServer(store).Register(mux)
	h := httpx.Middleware(mux)

	orgID := uuid.NewString()
	userID := uuid.NewString()
	itemID := uuid.NewString()
	whID := uuid.NewString()
	rw := "inventory:read,inventory:write"
	ro := "inventory:read"

	// Handling units: parent + child, list, children, cycle rejected
	rrPallet := doInvReq(t, h, http.MethodPost, "/handling-units", orgID, userID, rw, map[string]string{"Idempotency-Key": "hu-1"}, map[string]any{
		"sscc": "001234567890123456", "huType": "Pallet", "warehouseId": whID, "quantity": "0",
	})
	if rrPallet.Code != http.StatusCreated {
		t.Fatalf("create pallet HU expected 201, got %d body=%s", rrPallet.Code, rrPallet.Body.String())
	}
	var pallet handlingUnitDTO
	_ = json.Unmarshal(rrPallet.Body.Bytes(), &pallet)
	rrCarton := doInvReq(t, h, http.MethodPost, "/handling-units", orgID, userID, rw, map[string]string{"Idempotency-Key": "hu-2"}, map[string]any{
		"sscc": "001234567890123457", "huType": "Carton", "warehouseId": whID, "parentHuId": pallet.ID, "quantity": "12.5",
	})
	if rrCarton.Code != http.StatusCreated {
		t.Fatalf("create carton HU expected 201, got %d body=%s", rrCarton.Code, rrCarton.Body.String())
	}
	var carton handlingUnitDTO
	_ = json.Unmarshal(rrCarton.Body.Bytes(), &carton)
	if rr := doInvReq(t, h, http.MethodPost, "/handling-units", orgID, userID, rw, nil, map[string]any{
		"sscc": "123", "warehouseId": whID,
	}); rr.Code != http.StatusBadRequest {
		t.Fatalf("invalid sscc expected 400, got %d", rr.Code)
	}
	if rr := doInvReq(t, h, http.MethodGet, "/handling-units/"+pallet.ID+"/children", orgID, userID, ro, nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("list HU children expected 200, got %d", rr.Code)
	}
	if rr := doInvReq(t, h, http.MethodGet, "/handling-units?warehouseId="+whID, orgID, userID, ro, nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("list HU expected 200, got %d", rr.Code)
	}
	// Cycle: set pallet's parent to its child carton -> 422
	if rr := doInvReq(t, h, http.MethodPut, "/handling-units/"+pallet.ID+"/parent", orgID, userID, rw, map[string]string{"If-Match": "1"}, map[string]any{
		"parentHuId": carton.ID,
	}); rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("HU cycle expected 422, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doInvReq(t, h, http.MethodPut, "/handling-units/"+pallet.ID+"/parent", orgID, userID, rw, nil, map[string]any{}); rr.Code != http.StatusPreconditionRequired {
		t.Fatalf("HU update missing If-Match expected 428, got %d", rr.Code)
	}

	// Serial numbers: create, duplicate, get, transition, invalid status
	rrSN := doInvReq(t, h, http.MethodPost, "/serial-numbers", orgID, userID, rw, map[string]string{"Idempotency-Key": "sn-1"}, map[string]any{
		"itemId": itemID, "serialNo": "SN-0001", "warehouseId": whID,
	})
	if rrSN.Code != http.StatusCreated {
		t.Fatalf("create serial expected 201, got %d body=%s", rrSN.Code, rrSN.Body.String())
	}
	var sn serialNumberDTO
	_ = json.Unmarshal(rrSN.Body.Bytes(), &sn)
	if rr := doInvReq(t, h, http.MethodPost, "/serial-numbers", orgID, userID, rw, nil, map[string]any{
		"itemId": itemID, "serialNo": "SN-0001",
	}); rr.Code != http.StatusConflict {
		t.Fatalf("duplicate serial expected 409, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doInvReq(t, h, http.MethodPost, "/serial-numbers/"+sn.ID+"/transition", orgID, userID, rw, map[string]string{"If-Match": "1"}, map[string]any{
		"status": "Issued",
	}); rr.Code != http.StatusOK {
		t.Fatalf("transition serial expected 200, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doInvReq(t, h, http.MethodPost, "/serial-numbers/"+sn.ID+"/transition", orgID, userID, rw, map[string]string{"If-Match": "2"}, map[string]any{
		"status": "Bogus",
	}); rr.Code != http.StatusBadRequest {
		t.Fatalf("invalid serial status expected 400, got %d", rr.Code)
	}
	if rr := doInvReq(t, h, http.MethodGet, "/serial-numbers?status=Issued", orgID, userID, ro, nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("list serial expected 200, got %d", rr.Code)
	}

	// Pick wave: create, get detail, partial pick, overpick, complete
	rrWave := doInvReq(t, h, http.MethodPost, "/pick-waves", orgID, userID, rw, map[string]string{"Idempotency-Key": "pw-1"}, map[string]any{
		"waveNo": "WAVE-001", "warehouseId": whID,
		"lines": []map[string]any{
			{"lineNo": 1, "itemId": itemID, "requestedQty": "10"},
			{"lineNo": 2, "itemId": itemID, "requestedQty": "5"},
		},
	})
	if rrWave.Code != http.StatusCreated {
		t.Fatalf("create pick wave expected 201, got %d body=%s", rrWave.Code, rrWave.Body.String())
	}
	var wave pickWaveDTO
	_ = json.Unmarshal(rrWave.Body.Bytes(), &wave)
	rrWaveGet := doInvReq(t, h, http.MethodGet, "/pick-waves/"+wave.ID, orgID, userID, ro, nil, nil)
	if rrWaveGet.Code != http.StatusOK {
		t.Fatalf("get pick wave expected 200, got %d", rrWaveGet.Code)
	}
	var detail struct {
		Header pickWaveDTO       `json:"header"`
		Lines  []pickWaveLineDTO `json:"lines"`
	}
	_ = json.Unmarshal(rrWaveGet.Body.Bytes(), &detail)
	if len(detail.Lines) != 2 {
		t.Fatalf("expected 2 wave lines, got %d", len(detail.Lines))
	}
	line1 := detail.Lines[0].ID
	if rr := doInvReq(t, h, http.MethodPost, "/pick-waves/"+wave.ID+"/lines/"+line1+"/pick", orgID, userID, rw, nil, map[string]any{
		"qty": "4",
	}); rr.Code != http.StatusOK {
		t.Fatalf("pick partial expected 200, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doInvReq(t, h, http.MethodPost, "/pick-waves/"+wave.ID+"/lines/"+line1+"/pick", orgID, userID, rw, nil, map[string]any{
		"qty": "7",
	}); rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("overpick expected 422, got %d body=%s", rr.Code, rr.Body.String())
	}
	for i, line := range detail.Lines {
		qty := "10"
		if i == 1 {
			qty = "5"
		}
		if i == 0 {
			qty = "6"
		}
		rr := doInvReq(t, h, http.MethodPost, "/pick-waves/"+wave.ID+"/lines/"+line.ID+"/pick", orgID, userID, rw, nil, map[string]any{
			"qty": qty,
		})
		if rr.Code != http.StatusOK {
			t.Fatalf("pick line %d expected 200, got %d body=%s", i+1, rr.Code, rr.Body.String())
		}
		if i == 1 {
			var res struct {
				WaveStatus string `json:"waveStatus"`
			}
			_ = json.Unmarshal(rr.Body.Bytes(), &res)
			if res.WaveStatus != "Picked" {
				t.Fatalf("wave status expected Picked, got %s", res.WaveStatus)
			}
		}
	}

	// Special stock: create, partial issue, over-issue, full close
	rrSS := doInvReq(t, h, http.MethodPost, "/special-stocks", orgID, userID, rw, map[string]string{"Idempotency-Key": "ss-1"}, map[string]any{
		"specialStockType": "Consignment", "referenceNo": "CONS-001", "warehouseId": whID, "itemId": itemID, "quantity": "10",
	})
	if rrSS.Code != http.StatusCreated {
		t.Fatalf("create special stock expected 201, got %d body=%s", rrSS.Code, rrSS.Body.String())
	}
	var ss specialStockDTO
	_ = json.Unmarshal(rrSS.Body.Bytes(), &ss)
	rrIssue := doInvReq(t, h, http.MethodPost, "/special-stocks/"+ss.ID+"/issue", orgID, userID, rw, map[string]string{"If-Match": "1"}, map[string]any{"qty": "4"})
	if rrIssue.Code != http.StatusOK {
		t.Fatalf("issue special stock expected 200, got %d body=%s", rrIssue.Code, rrIssue.Body.String())
	}
	if rr := doInvReq(t, h, http.MethodPost, "/special-stocks/"+ss.ID+"/issue", orgID, userID, rw, map[string]string{"If-Match": "2"}, map[string]any{"qty": "7"}); rr.Code != http.StatusUnprocessableEntity {
		t.Fatalf("over-issue special stock expected 422, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doInvReq(t, h, http.MethodPost, "/special-stocks/"+ss.ID+"/issue", orgID, userID, rw, map[string]string{"If-Match": "2"}, map[string]any{"qty": "6"}); rr.Code != http.StatusOK {
		t.Fatalf("close special stock expected 200, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doInvReq(t, h, http.MethodGet, "/special-stocks/"+ss.ID, orgID, userID, ro, nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("get special stock expected 200, got %d", rr.Code)
	}

	// QM certificate: date validation, create, issue, re-issue conflict
	if rr := doInvReq(t, h, http.MethodPost, "/qm-certificates", orgID, userID, rw, nil, map[string]any{
		"certificateNo": "COA-1", "itemId": itemID, "issuedDate": "2026-05-01", "validUntil": "2026-04-01",
	}); rr.Code != http.StatusBadRequest {
		t.Fatalf("certificate invalid date range expected 400, got %d", rr.Code)
	}
	rrCert := doInvReq(t, h, http.MethodPost, "/qm-certificates", orgID, userID, rw, map[string]string{"Idempotency-Key": "coa-1"}, map[string]any{
		"certificateNo": "COA-2026-001", "certificateType": "CoA", "itemId": itemID,
		"issuedDate": "2026-05-01", "validUntil": "2027-05-01",
	})
	if rrCert.Code != http.StatusCreated {
		t.Fatalf("create certificate expected 201, got %d body=%s", rrCert.Code, rrCert.Body.String())
	}
	var cert qmCertificateDTO
	_ = json.Unmarshal(rrCert.Body.Bytes(), &cert)
	if rr := doInvReq(t, h, http.MethodPost, "/qm-certificates/"+cert.ID+"/issue", orgID, userID, rw, map[string]string{"If-Match": "1"}, nil); rr.Code != http.StatusOK {
		t.Fatalf("issue certificate expected 200, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doInvReq(t, h, http.MethodPost, "/qm-certificates/"+cert.ID+"/issue", orgID, userID, rw, map[string]string{"If-Match": "2"}, nil); rr.Code != http.StatusConflict {
		t.Fatalf("re-issue certificate expected 409, got %d", rr.Code)
	}
	if rr := doInvReq(t, h, http.MethodGet, "/qm-certificates?status=Issued", orgID, userID, ro, nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("list certificates expected 200, got %d", rr.Code)
	}

	// CAPA 8D: create, invalid step, update with If-Match, close
	rrCapa := doInvReq(t, h, http.MethodPost, "/capa-notifications", orgID, userID, rw, map[string]string{"Idempotency-Key": "capa-1"}, map[string]any{
		"capaNo": "CAPA-2026-001", "source": "InspectionLot", "severity": "High",
		"problemDescription": "Dimensi produk di luar toleransi", "dueDate": "2026-06-30",
	})
	if rrCapa.Code != http.StatusCreated {
		t.Fatalf("create CAPA expected 201, got %d body=%s", rrCapa.Code, rrCapa.Body.String())
	}
	var capa capaDTO
	_ = json.Unmarshal(rrCapa.Body.Bytes(), &capa)
	if rr := doInvReq(t, h, http.MethodPut, "/capa-notifications/"+capa.ID, orgID, userID, rw, map[string]string{"If-Match": "1"}, map[string]any{
		"status": "InProgress", "dStep": 9,
	}); rr.Code != http.StatusBadRequest {
		t.Fatalf("invalid D-step expected 400, got %d", rr.Code)
	}
	if rr := doInvReq(t, h, http.MethodPut, "/capa-notifications/"+capa.ID, orgID, userID, rw, map[string]string{"If-Match": "1"}, map[string]any{
		"status": "InProgress", "dStep": 3, "rootCause": "Kalibrasi mesin",
	}); rr.Code != http.StatusOK {
		t.Fatalf("update CAPA expected 200, got %d body=%s", rr.Code, rr.Body.String())
	}
	if rr := doInvReq(t, h, http.MethodGet, "/capa-notifications/"+capa.ID, orgID, userID, ro, nil, nil); rr.Code != http.StatusOK {
		t.Fatalf("get CAPA expected 200, got %d", rr.Code)
	}

	// Dynamic skip-lot: configure, record passed results, verify shouldSkip flips
	rrPlan := doInvReq(t, h, http.MethodPost, "/inspection-plans", orgID, userID, rw, map[string]string{"Idempotency-Key": "plan-1"}, map[string]any{
		"code": "IP-SKIP", "itemId": itemID, "inspectionStage": "Inbound", "checkCriteria": "Visual", "sampleSizePct": "10",
	})
	if rrPlan.Code != http.StatusCreated {
		t.Fatalf("create inspection plan expected 201, got %d body=%s", rrPlan.Code, rrPlan.Body.String())
	}
	var plan inspectionPlanDTO
	_ = json.Unmarshal(rrPlan.Body.Bytes(), &plan)
	if rr := doInvReq(t, h, http.MethodPut, "/inspection-plans/"+plan.ID+"/skip-lot", orgID, userID, rw, map[string]string{"If-Match": "1"}, map[string]any{
		"skipLotEnabled": true, "skipInterval": 2,
	}); rr.Code != http.StatusOK {
		t.Fatalf("configure skip-lot expected 200, got %d body=%s", rr.Code, rr.Body.String())
	}
	for i := 0; i < 2; i++ {
		if rr := doInvReq(t, h, http.MethodPost, "/inspection-plans/"+plan.ID+"/skip-lot-result", orgID, userID, rw, nil, map[string]any{"passed": true}); rr.Code != http.StatusOK {
			t.Fatalf("skip-lot result expected 200, got %d body=%s", rr.Code, rr.Body.String())
		}
	}
	rrSkip := doInvReq(t, h, http.MethodGet, "/inspection-plans/"+plan.ID+"/skip-lot", orgID, userID, ro, nil, nil)
	var skipBody struct {
		ConsecutivePassed int32 `json:"consecutivePassed"`
		ShouldSkip        bool  `json:"shouldSkip"`
	}
	_ = json.Unmarshal(rrSkip.Body.Bytes(), &skipBody)
	if skipBody.ConsecutivePassed != 2 || !skipBody.ShouldSkip {
		t.Fatalf("expected skip-lot active after 2 passes, got %+v", skipBody)
	}
	if rr := doInvReq(t, h, http.MethodPost, "/inspection-plans/"+plan.ID+"/skip-lot-result", orgID, userID, rw, nil, map[string]any{"passed": false}); rr.Code != http.StatusOK {
		t.Fatalf("failed skip-lot result expected 200, got %d", rr.Code)
	}
	rrSkip = doInvReq(t, h, http.MethodGet, "/inspection-plans/"+plan.ID+"/skip-lot", orgID, userID, ro, nil, nil)
	_ = json.Unmarshal(rrSkip.Body.Bytes(), &skipBody)
	if skipBody.ShouldSkip {
		t.Fatalf("expected skip-lot reset after failure")
	}
}

func TestShouldSkipLot(t *testing.T) {
	if repository.ShouldSkipLot(false, 3, 5) {
		t.Fatal("disabled plan must not skip")
	}
	if repository.ShouldSkipLot(true, 0, 5) {
		t.Fatal("zero interval must not skip")
	}
	if repository.ShouldSkipLot(true, 3, 2) {
		t.Fatal("below interval must not skip")
	}
	if !repository.ShouldSkipLot(true, 3, 3) {
		t.Fatal("at interval must skip")
	}
}
