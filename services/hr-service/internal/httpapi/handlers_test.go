package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/hrdb"
	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type memHRStore struct {
	employees     map[uuid.UUID]repository.EmployeeDTO
	byHash        map[string]uuid.UUID
	leaves        []repository.LeaveRequestDTO
	attendances   []repository.AttendanceLogDTO
	expenseClaims []repository.ExpenseClaimDTO
	reimbursedEvs int
	kr            *platform.PIIKeyring
}

func newMemHRStore() *memHRStore {
	kr, _ := platform.LoadPIIKeyring()
	return &memHRStore{
		employees: make(map[uuid.UUID]repository.EmployeeDTO),
		byHash:    make(map[string]uuid.UUID),
		kr:        kr,
	}
}

func (m *memHRStore) CreateAndEmit(_ context.Context, _ []uuid.UUID, in repository.CreateEmployeeInput) (repository.EmployeeDTO, error) {
	id := uuid.New()
	dto := repository.EmployeeDTO{
		ID:             id,
		OrganizationID: in.OrganizationID,
		EmployeeNo:     in.EmployeeNo,
		FullName:       in.FullName,
		DateOfBirth:    in.DateOfBirth,
		Email:          in.Email,
		HireDate:       platform.FormatDate(in.HireDate),
		Status:         "Active",
		RowVersion:     1,
	}
	if in.NationalID != "" {
		dto.NationalIDMasked = platform.MaskNationalID(in.NationalID)
		m.byHash[m.kr.HashLookup(in.NationalID)] = id
	}
	m.employees[id] = dto
	return dto, nil
}

func (m *memHRStore) GetByID(_ context.Context, _ []uuid.UUID, id uuid.UUID) (repository.EmployeeDTO, error) {
	d, ok := m.employees[id]
	if !ok {
		return repository.EmployeeDTO{}, httpx.NotFound("employee tidak ditemukan")
	}
	return d, nil
}

func (m *memHRStore) FindByNationalID(_ context.Context, _ []uuid.UUID, nik string) (repository.EmployeeDTO, error) {
	for _, h := range m.kr.HashLookupCandidates(nik) {
		if id, ok := m.byHash[h]; ok {
			return m.employees[id], nil
		}
	}
	return repository.EmployeeDTO{}, httpx.NotFound("employee tidak ditemukan")
}

func (m *memHRStore) ListWithCount(_ context.Context, _ []uuid.UUID, status *string, _, _ int32) ([]repository.EmployeeDTO, int64, error) {
	var out []repository.EmployeeDTO
	for _, d := range m.employees {
		if status != nil && d.Status != *status {
			continue
		}
		out = append(out, d)
	}
	return out, int64(len(out)), nil
}

func (m *memHRStore) UpdateAndEmit(_ context.Context, _ []uuid.UUID, in repository.UpdateEmployeeInput) (repository.EmployeeDTO, error) {
	d, ok := m.employees[in.ID]
	if !ok {
		return repository.EmployeeDTO{}, httpx.NotFound("employee tidak ditemukan")
	}
	if d.RowVersion != in.RowVersion {
		return repository.EmployeeDTO{}, httpx.Conflict("VERSION_CONFLICT", "conflict")
	}
	d.FullName = in.FullName
	d.Email = in.Email
	if in.NationalID != "" {
		d.NationalIDMasked = platform.MaskNationalID(in.NationalID)
	}
	d.RowVersion++
	m.employees[in.ID] = d
	return d, nil
}

func (m *memHRStore) TerminateAndEmit(_ context.Context, _ []uuid.UUID, id uuid.UUID, version int32, _, _ uuid.UUID) (repository.EmployeeDTO, error) {
	d, ok := m.employees[id]
	if !ok {
		return repository.EmployeeDTO{}, httpx.NotFound("employee tidak ditemukan")
	}
	if d.Status != "Active" || d.RowVersion != version {
		return repository.EmployeeDTO{}, httpx.Conflict("INVALID_STATE", "conflict")
	}
	d.Status = "Terminated"
	d.RowVersion++
	m.employees[id] = d
	return d, nil
}

func (m *memHRStore) Delete(_ context.Context, _ []uuid.UUID, id uuid.UUID, version int32, _ uuid.UUID) error {
	d, ok := m.employees[id]
	if !ok {
		return httpx.NotFound("employee tidak ditemukan")
	}
	if d.RowVersion != version {
		return httpx.Conflict("VERSION_CONFLICT", "conflict")
	}
	delete(m.employees, id)
	return nil
}

func (m *memHRStore) CreatePosition(_ context.Context, _ []uuid.UUID, in hrdb.CreatePositionParams) (hrdb.CreatePositionRow, error) {
	return hrdb.CreatePositionRow{
		ID: uuid.New(), OrganizationID: in.OrganizationID, Code: in.Code, Title: in.Title, OrganizationRefID: in.OrganizationRefID, RowVersion: 1,
	}, nil
}

func (m *memHRStore) ListPositionsWithCount(_ context.Context, _ []uuid.UUID, _, _ int32) ([]hrdb.ListPositionsRow, int64, error) {
	return nil, 0, nil
}

func (m *memHRStore) CreateEmployment(_ context.Context, _ []uuid.UUID, in hrdb.CreateEmploymentParams) (hrdb.CreateEmploymentRow, error) {
	return hrdb.CreateEmploymentRow{
		ID: uuid.New(), OrganizationID: in.OrganizationID, EmployeeID: in.EmployeeID, PositionID: in.PositionID, EmploymentType: in.EmploymentType, EffectiveFrom: in.EffectiveFrom, RowVersion: 1,
	}, nil
}

func (m *memHRStore) ListEmploymentsByEmployee(_ context.Context, _ []uuid.UUID, _ uuid.UUID) ([]hrdb.ListEmploymentsByEmployeeRow, error) {
	return nil, nil
}

func (m *memHRStore) CreateCompensation(_ context.Context, _ []uuid.UUID, in hrdb.CreateCompensationParams) (hrdb.CreateCompensationRow, error) {
	return hrdb.CreateCompensationRow{
		ID: uuid.New(), OrganizationID: in.OrganizationID, EmployeeID: in.EmployeeID, ComponentCode: in.ComponentCode, Amount: in.Amount, EffectiveFrom: in.EffectiveFrom, RowVersion: 1,
	}, nil
}

func (m *memHRStore) ListCompensationsByEmployee(_ context.Context, _ []uuid.UUID, _ uuid.UUID) ([]hrdb.ListCompensationsByEmployeeRow, error) {
	return nil, nil
}

func (m *memHRStore) CreateLeaveRequest(_ context.Context, _ []uuid.UUID, in hrdb.CreateLeaveRequestParams) (repository.LeaveRequestDTO, error) {
	reason := ""
	if in.Reason != nil {
		reason = *in.Reason
	}
	rec := repository.LeaveRequestDTO{
		ID:             uuid.New(),
		OrganizationID: in.OrganizationID,
		EmployeeID:     in.EmployeeID,
		LeaveType:      in.LeaveType,
		StartDate:      platform.FormatDate(in.StartDate),
		EndDate:        platform.FormatDate(in.EndDate),
		DaysCount:      int(in.DaysCount),
		Reason:         reason,
		Status:         "Pending",
		CreatedBy:      in.CreatedBy,
		CreatedAt:      time.Now().UTC().Format(time.RFC3339),
	}
	m.leaves = append(m.leaves, rec)
	return rec, nil
}

func (m *memHRStore) ListLeaveRequests(_ context.Context, scope []uuid.UUID, empID *uuid.UUID, status *string) ([]repository.LeaveRequestDTO, error) {
	out := make([]repository.LeaveRequestDTO, 0)
	for _, lv := range m.leaves {
		if !slices.Contains(scope, lv.OrganizationID) {
			continue
		}
		if empID != nil && lv.EmployeeID != *empID {
			continue
		}
		if status != nil && !strings.EqualFold(lv.Status, *status) {
			continue
		}
		out = append(out, lv)
	}
	return out, nil
}

func (m *memHRStore) ApproveLeaveRequest(_ context.Context, scope []uuid.UUID, id, approver uuid.UUID, isSystemAdmin bool) (repository.LeaveRequestDTO, error) {
	for i := range m.leaves {
		if m.leaves[i].ID == id && slices.Contains(scope, m.leaves[i].OrganizationID) {
			if m.leaves[i].Status != "Pending" {
				return repository.LeaveRequestDTO{}, httpx.Conflict("INVALID_STATE", "leave request tidak berstatus Pending")
			}
			if m.leaves[i].CreatedBy == approver && !isSystemAdmin {
				return repository.LeaveRequestDTO{}, httpx.Forbidden("pembuat pengajuan cuti tidak dapat menyetujui pengajuannya sendiri (SoD)")
			}
			m.leaves[i].Status = "Approved"
			m.leaves[i].ApprovedBy = &approver
			return m.leaves[i], nil
		}
	}
	return repository.LeaveRequestDTO{}, httpx.NotFound("leave request tidak ditemukan")
}

func (m *memHRStore) CreateAttendanceLog(_ context.Context, _ []uuid.UUID, in hrdb.CreateAttendanceLogParams) (repository.AttendanceLogDTO, error) {
	rec := repository.AttendanceLogDTO{
		ID:             uuid.New(),
		OrganizationID: in.OrganizationID,
		EmployeeID:     in.EmployeeID,
		LogDate:        platform.FormatDate(in.LogDate),
		Status:         in.Status,
		CreatedBy:      in.CreatedBy,
	}
	if in.ClockIn != nil {
		rec.ClockIn = *in.ClockIn
	}
	if in.ClockOut != nil {
		rec.ClockOut = *in.ClockOut
	}
	if in.Notes != nil {
		rec.Notes = *in.Notes
	}
	m.attendances = append(m.attendances, rec)
	return rec, nil
}

func (m *memHRStore) ListAttendanceLogs(_ context.Context, scope []uuid.UUID, empID *uuid.UUID, logDate pgtype.Date) ([]repository.AttendanceLogDTO, error) {
	out := make([]repository.AttendanceLogDTO, 0)
	dateStr := platform.FormatDate(logDate)
	for _, a := range m.attendances {
		if !slices.Contains(scope, a.OrganizationID) {
			continue
		}
		if empID != nil && a.EmployeeID != *empID {
			continue
		}
		if logDate.Valid && a.LogDate != dateStr {
			continue
		}
		out = append(out, a)
	}
	return out, nil
}

func (m *memHRStore) CreateExpenseClaim(_ context.Context, _ []uuid.UUID, in hrdb.CreateExpenseClaimParams) (repository.ExpenseClaimDTO, error) {
	if _, ok := m.employees[in.EmployeeID]; !ok {
		return repository.ExpenseClaimDTO{}, httpx.NotFound("employee tidak ditemukan")
	}
	ref := ""
	if in.ReceiptRef != nil {
		ref = *in.ReceiptRef
	}
	rec := repository.ExpenseClaimDTO{
		ID: uuid.New(), OrganizationID: in.OrganizationID, ClaimNo: in.ClaimNo, EmployeeID: in.EmployeeID,
		ClaimDate: platform.FormatDate(in.ClaimDate), Category: in.Category, Description: in.Description,
		Amount: platform.FormatNumeric(in.Amount, 4), CurrencyCode: in.CurrencyCode, ReceiptRef: ref,
		Status: "Submitted", CreatedBy: in.CreatedBy, CreatedAt: time.Now().UTC().Format(time.RFC3339), RowVersion: 1,
	}
	m.expenseClaims = append(m.expenseClaims, rec)
	return rec, nil
}

func (m *memHRStore) ListExpenseClaims(_ context.Context, scope []uuid.UUID, arg hrdb.ListExpenseClaimsParams) ([]repository.ExpenseClaimDTO, int64, error) {
	out := make([]repository.ExpenseClaimDTO, 0)
	for _, c := range m.expenseClaims {
		if !slices.Contains(scope, c.OrganizationID) {
			continue
		}
		if arg.Status != nil && c.Status != *arg.Status {
			continue
		}
		if arg.EmployeeID != nil && c.EmployeeID != *arg.EmployeeID {
			continue
		}
		out = append(out, c)
	}
	return out, int64(len(out)), nil
}

func (m *memHRStore) ApproveExpenseClaim(_ context.Context, _ []uuid.UUID, id, approver uuid.UUID) (repository.ExpenseClaimDTO, error) {
	for i := range m.expenseClaims {
		if m.expenseClaims[i].ID == id {
			if m.expenseClaims[i].Status != "Submitted" {
				return repository.ExpenseClaimDTO{}, httpx.Conflict("INVALID_STATE", "must be Submitted")
			}
			m.expenseClaims[i].Status = "Approved"
			m.expenseClaims[i].ApprovedBy = &approver
			m.expenseClaims[i].RowVersion++
			return m.expenseClaims[i], nil
		}
	}
	return repository.ExpenseClaimDTO{}, httpx.NotFound("expense claim tidak ditemukan")
}

func (m *memHRStore) RejectExpenseClaim(_ context.Context, _ []uuid.UUID, id, _ uuid.UUID) (repository.ExpenseClaimDTO, error) {
	for i := range m.expenseClaims {
		if m.expenseClaims[i].ID == id {
			if m.expenseClaims[i].Status != "Submitted" {
				return repository.ExpenseClaimDTO{}, httpx.Conflict("INVALID_STATE", "must be Submitted")
			}
			m.expenseClaims[i].Status = "Rejected"
			m.expenseClaims[i].RowVersion++
			return m.expenseClaims[i], nil
		}
	}
	return repository.ExpenseClaimDTO{}, httpx.NotFound("expense claim tidak ditemukan")
}

func (m *memHRStore) ReimburseExpenseClaim(_ context.Context, _ []uuid.UUID, id, _, _ uuid.UUID) (repository.ExpenseClaimDTO, error) {
	for i := range m.expenseClaims {
		if m.expenseClaims[i].ID == id {
			if m.expenseClaims[i].Status != "Approved" {
				return repository.ExpenseClaimDTO{}, httpx.Conflict("INVALID_STATE", "must be Approved")
			}
			m.expenseClaims[i].Status = "Reimbursed"
			m.expenseClaims[i].RowVersion++
			m.reimbursedEvs++
			return m.expenseClaims[i], nil
		}
	}
	return repository.ExpenseClaimDTO{}, httpx.NotFound("expense claim tidak ditemukan")
}

func doHRReq(t *testing.T, h http.Handler, method, path, body, perm, ifMatch string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	req.Header.Set("X-Organization-Id", uuid.NewString())
	req.Header.Set("X-User-Id", uuid.NewString())
	if perm != "" {
		req.Header.Set("X-Permissions", perm)
	}
	if ifMatch != "" {
		req.Header.Set("If-Match", ifMatch)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHRCRUDMaskingBlindLookupAndRBAC(t *testing.T) {
	store := newMemHRStore()
	router := NewRouter(store, nil)

	// 1. RBAC reject write with hr:read
	rec := doHRReq(t, router, http.MethodPost, "/employees", `{"employeeNo":"E-1","fullName":"Budi","hireDate":"2026-01-05"}`, "hr:read", "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec.Code)
	}

	// 2. Create employee with NIK + email + DOB
	rec = doHRReq(t, router, http.MethodPost, "/employees", `{"employeeNo":"EMP-01","fullName":"Budi Santoso","nationalId":"3174011234560009","dateOfBirth":"1992-08-17","email":"budi@sinergi.co.id","hireDate":"2026-01-05"}`, "hr:write", "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d %s", rec.Code, rec.Body.String())
	}
	var created repository.EmployeeDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &created)
	if created.NationalIDMasked != "************0009" {
		t.Fatalf("expected masked NIK, got %+v", created)
	}

	// 3. Blind-index lookup by ?nationalId=...
	rec = doHRReq(t, router, http.MethodGet, "/employees?nationalId=3174011234560009", "", "hr:read", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 blind lookup, got %d %s", rec.Code, rec.Body.String())
	}

	// 4. Update & Terminate employee with If-Match
	rec = doHRReq(t, router, http.MethodPut, "/employees/"+created.ID.String(), `{"fullName":"Budi Santoso SE","email":"budi.se@sinergi.co.id"}`, "hr:write", `"1"`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 update, got %d %s", rec.Code, rec.Body.String())
	}
	rec = doHRReq(t, router, http.MethodPost, "/employees/"+created.ID.String()+"/terminate", "", "hr:write", `"2"`)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 terminate, got %d %s", rec.Code, rec.Body.String())
	}
	var term repository.EmployeeDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &term)
	if term.Status != "Terminated" || term.RowVersion != 3 {
		t.Fatalf("unexpected terminated state: %+v", term)
	}

	// 5. Leave requests (POST -> GET -> approve with SoD) & Attendance logs (POST -> GET)
	orgID := uuid.NewString()
	makerID := uuid.NewString()
	approverID := uuid.NewString()

	lvReq := httptest.NewRequest(http.MethodPost, "/leave-requests", bytes.NewBufferString(`{"employeeId":"`+created.ID.String()+`","leaveType":"Annual","startDate":"2026-12-01","endDate":"2026-12-03","reason":"vacation"}`))
	lvReq.Header.Set("X-Organization-Id", orgID)
	lvReq.Header.Set("X-User-Id", makerID)
	lvReq.Header.Set("X-Permissions", "hr:write")
	lvReq.Header.Set("Idempotency-Key", "lv-1")
	lvRec := httptest.NewRecorder()
	router.ServeHTTP(lvRec, lvReq)
	if lvRec.Code != http.StatusCreated {
		t.Fatalf("create leave got %d: %s", lvRec.Code, lvRec.Body.String())
	}
	var lvCreated struct {
		ID        string `json:"id"`
		DaysCount int    `json:"daysCount"`
	}
	_ = json.Unmarshal(lvRec.Body.Bytes(), &lvCreated)
	if lvCreated.DaysCount != 3 {
		t.Fatalf("expected daysCount=3, got %d", lvCreated.DaysCount)
	}

	// Self-approval blocked by SoD (403)
	selfApp := httptest.NewRequest(http.MethodPost, "/leave-requests/"+lvCreated.ID+"/approve", nil)
	selfApp.Header.Set("X-Organization-Id", orgID)
	selfApp.Header.Set("X-User-Id", makerID)
	selfApp.Header.Set("X-Permissions", "hr:write")
	selfAppRec := httptest.NewRecorder()
	router.ServeHTTP(selfAppRec, selfApp)
	if selfAppRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on leave self-approval, got %d", selfAppRec.Code)
	}

	// Different approver succeeds (200)
	appReq := httptest.NewRequest(http.MethodPost, "/leave-requests/"+lvCreated.ID+"/approve", nil)
	appReq.Header.Set("X-Organization-Id", orgID)
	appReq.Header.Set("X-User-Id", approverID)
	appReq.Header.Set("X-Permissions", "hr:write")
	appRec := httptest.NewRecorder()
	router.ServeHTTP(appRec, appReq)
	if appRec.Code != http.StatusOK || !bytes.Contains(appRec.Body.Bytes(), []byte(`"status":"Approved"`)) {
		t.Fatalf("approve leave got %d: %s", appRec.Code, appRec.Body.String())
	}

	// Attendance log POST + GET
	attReq := httptest.NewRequest(http.MethodPost, "/attendance-logs", bytes.NewBufferString(`{"employeeId":"`+created.ID.String()+`","logDate":"2026-11-27","status":"Present","clockIn":"08:30","clockOut":"17:30"}`))
	attReq.Header.Set("X-Organization-Id", orgID)
	attReq.Header.Set("X-User-Id", makerID)
	attReq.Header.Set("X-Permissions", "hr:write")
	attReq.Header.Set("Idempotency-Key", "att-1")
	attRec := httptest.NewRecorder()
	router.ServeHTTP(attRec, attReq)
	if attRec.Code != http.StatusCreated {
		t.Fatalf("create attendance got %d: %s", attRec.Code, attRec.Body.String())
	}

	listAtt := httptest.NewRequest(http.MethodGet, "/attendance-logs?date=2026-11-27", nil)
	listAtt.Header.Set("X-Organization-Id", orgID)
	listAtt.Header.Set("X-Permissions", "hr:read")
	listAttRec := httptest.NewRecorder()
	router.ServeHTTP(listAttRec, listAtt)
	if listAttRec.Code != http.StatusOK || !bytes.Contains(listAttRec.Body.Bytes(), []byte(`"status":"Present"`)) {
		t.Fatalf("list attendance got %d: %s", listAttRec.Code, listAttRec.Body.String())
	}
}
