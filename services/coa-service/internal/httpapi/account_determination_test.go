package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/coa-service/internal/coadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

type detMemStore struct {
	stubStore
	rows            map[uuid.UUID]coadb.GetAccountDeterminationRow
	accounts        map[uuid.UUID]coadb.CoaAccount
	lastResolveArgs coadb.ResolveAccountDeterminationParams
}

func newDetMemStore() *detMemStore {
	return &detMemStore{
		rows:     make(map[uuid.UUID]coadb.GetAccountDeterminationRow),
		accounts: make(map[uuid.UUID]coadb.CoaAccount),
	}
}

func (s *detMemStore) addAccount(coaID uuid.UUID, id uuid.UUID) {
	s.accounts[id] = coadb.CoaAccount{ID: id, ChartOfAccountsID: coaID, Code: "1100", Name: "Cash", AccountType: "Asset", AllowPosting: true, RowVersion: 1}
}

func (s *detMemStore) GetByID(_ context.Context, _ []uuid.UUID, id uuid.UUID) (coadb.CoaAccount, error) {
	a, ok := s.accounts[id]
	if !ok {
		return coadb.CoaAccount{}, pgx.ErrNoRows
	}
	return a, nil
}

func (s *detMemStore) ListAccountDeterminations(_ context.Context, _ []uuid.UUID, coaID *uuid.UUID, key *string, _, _ int32) ([]coadb.ListAccountDeterminationsRow, int64, error) {
	out := make([]coadb.ListAccountDeterminationsRow, 0, len(s.rows))
	for _, r := range s.rows {
		if coaID != nil && r.ChartOfAccountsID != *coaID {
			continue
		}
		if key != nil && r.TransactionKey != *key {
			continue
		}
		out = append(out, coadb.ListAccountDeterminationsRow{
			ID: r.ID, OrganizationID: r.OrganizationID, ChartOfAccountsID: r.ChartOfAccountsID,
			TransactionKey: r.TransactionKey, ValuationClass: r.ValuationClass, MovementType: r.MovementType,
			PlantID: r.PlantID, AccountAssignmentGroup: r.AccountAssignmentGroup, AccountID: r.AccountID,
			IsActive: r.IsActive, RowVersion: r.RowVersion,
		})
	}
	return out, int64(len(out)), nil
}

func (s *detMemStore) GetAccountDetermination(_ context.Context, _ []uuid.UUID, id uuid.UUID) (coadb.GetAccountDeterminationRow, error) {
	r, ok := s.rows[id]
	if !ok {
		return coadb.GetAccountDeterminationRow{}, pgx.ErrNoRows
	}
	return r, nil
}

func (s *detMemStore) CreateAccountDetermination(_ context.Context, _ []uuid.UUID, in coadb.CreateAccountDeterminationParams) (coadb.CreateAccountDeterminationRow, error) {
	r := coadb.GetAccountDeterminationRow{
		ID: uuid.New(), OrganizationID: in.OrganizationID, ChartOfAccountsID: in.ChartOfAccountsID,
		TransactionKey: in.TransactionKey, ValuationClass: in.ValuationClass, MovementType: in.MovementType,
		PlantID: in.PlantID, AccountAssignmentGroup: in.AccountAssignmentGroup, AccountID: in.AccountID,
		IsActive: in.IsActive, RowVersion: 1,
	}
	s.rows[r.ID] = r
	return coadb.CreateAccountDeterminationRow{
		ID: r.ID, OrganizationID: r.OrganizationID, ChartOfAccountsID: r.ChartOfAccountsID,
		TransactionKey: r.TransactionKey, ValuationClass: r.ValuationClass, MovementType: r.MovementType,
		PlantID: r.PlantID, AccountAssignmentGroup: r.AccountAssignmentGroup, AccountID: r.AccountID,
		IsActive: r.IsActive, RowVersion: r.RowVersion,
	}, nil
}

func (s *detMemStore) UpdateAccountDetermination(_ context.Context, _ []uuid.UUID, in coadb.UpdateAccountDeterminationParams) (int64, error) {
	r, ok := s.rows[in.ID]
	if !ok || r.RowVersion != in.RowVersion {
		return 0, nil
	}
	r.TransactionKey = in.TransactionKey
	r.ValuationClass = in.ValuationClass
	r.MovementType = in.MovementType
	r.PlantID = in.PlantID
	r.AccountAssignmentGroup = in.AccountAssignmentGroup
	r.AccountID = in.AccountID
	r.IsActive = in.IsActive
	r.RowVersion++
	s.rows[in.ID] = r
	return 1, nil
}

func (s *detMemStore) SoftDeleteAccountDetermination(_ context.Context, _ []uuid.UUID, in coadb.SoftDeleteAccountDeterminationParams) (int64, error) {
	r, ok := s.rows[in.ID]
	if !ok || r.RowVersion != in.RowVersion {
		return 0, nil
	}
	delete(s.rows, in.ID)
	return 1, nil
}

func (s *detMemStore) ResolveAccountDetermination(_ context.Context, _ []uuid.UUID, in coadb.ResolveAccountDeterminationParams) (coadb.ResolveAccountDeterminationRow, error) {
	s.lastResolveArgs = in
	for _, r := range s.rows {
		if r.ChartOfAccountsID != in.ChartOfAccountsID || r.TransactionKey != in.TransactionKey || !r.IsActive {
			continue
		}
		if textMatch(r.ValuationClass, in.ValuationClass) && textMatch(r.MovementType, in.MovementType) &&
			uuidMatch(r.PlantID, in.PlantID) && textMatch(r.AccountAssignmentGroup, in.AccountAssignmentGroup) {
			return coadb.ResolveAccountDeterminationRow{
				ID: r.ID, OrganizationID: r.OrganizationID, ChartOfAccountsID: r.ChartOfAccountsID,
				TransactionKey: r.TransactionKey, ValuationClass: r.ValuationClass, MovementType: r.MovementType,
				PlantID: r.PlantID, AccountAssignmentGroup: r.AccountAssignmentGroup, AccountID: r.AccountID,
				IsActive: r.IsActive, RowVersion: r.RowVersion,
			}, nil
		}
	}
	return coadb.ResolveAccountDeterminationRow{}, pgx.ErrNoRows
}

func textMatch(rule, in *string) bool {
	if rule == nil {
		return true
	}
	return in != nil && *rule == *in
}

func uuidMatch(rule, in *uuid.UUID) bool {
	if rule == nil {
		return true
	}
	return in != nil && *rule == *in
}

func detReq(method, path, body, perms, ifMatch string) *http.Request {
	var req *http.Request
	if body == "" {
		req = httptest.NewRequest(method, path, nil)
	} else {
		req = httptest.NewRequest(method, path, bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("X-Organization-Id", uuid.NewString())
	req.Header.Set("X-User-Id", uuid.NewString())
	if perms != "" {
		req.Header.Set("X-Permissions", perms)
	}
	if ifMatch != "" {
		req.Header.Set("If-Match", ifMatch)
	}
	return req
}

func newDetServer() (uuid.UUID, *detMemStore, http.Handler) {
	coaID := uuid.New()
	st := newDetMemStore()
	mux := http.NewServeMux()
	NewServer(st).Register(mux)
	return coaID, st, httpx.Middleware(mux)
}

func TestAccountDeterminationCRUDAndResolve(t *testing.T) {
	coaID, st, h := newDetServer()
	acctID := uuid.New()
	st.addAccount(coaID, acctID)
	plantID := uuid.NewString()

	createBody := `{"chartOfAccountsId":"` + coaID.String() + `","transactionKey":"bsx","valuationClass":"3000","movementType":"101","plantId":"` + plantID + `","accountAssignmentGroup":"01","accountId":"` + acctID.String() + `"}`
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, detReq(http.MethodPost, "/account-determinations", createBody, "coa:write", ""))
	if rec.Code != http.StatusCreated {
		t.Fatalf("create status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	var created accountDeterminationDTO
	if err := json.Unmarshal(rec.Body.Bytes(), &created); err != nil {
		t.Fatalf("decode create: %v", err)
	}
	if created.TransactionKey != "BSX" || created.AccountID != acctID.String() || !created.IsActive || created.RowVersion != 1 {
		t.Fatalf("unexpected created rule: %+v", created)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, detReq(http.MethodGet, "/account-determinations?chartOfAccountsId="+coaID.String()+"&transactionKey=BSX", "", "coa:read", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("list status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var listResp struct {
		Data []accountDeterminationDTO `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil || len(listResp.Data) != 1 {
		t.Fatalf("unexpected list: %s (err=%v)", rec.Body.String(), err)
	}

	resolveURL := "/account-determinations/resolve?chartOfAccountsId=" + coaID.String() +
		"&transactionKey=BSX&valuationClass=3000&movementType=101&plantId=" + plantID + "&accountAssignmentGroup=01"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, detReq(http.MethodGet, resolveURL, "", "coa:read", ""))
	if rec.Code != http.StatusOK {
		t.Fatalf("resolve status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	if st.lastResolveArgs.TransactionKey != "BSX" || st.lastResolveArgs.PlantID == nil || st.lastResolveArgs.PlantID.String() != plantID {
		t.Fatalf("unexpected resolve args: %+v", st.lastResolveArgs)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, detReq(http.MethodGet, "/account-determinations/resolve?chartOfAccountsId="+coaID.String()+"&transactionKey=WRX", "", "coa:read", ""))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("resolve missing status = %d, want 404: %s", rec.Code, rec.Body.String())
	}

	newAcct := uuid.New()
	st.addAccount(coaID, newAcct)
	updateBody := `{"transactionKey":"bsx","valuationClass":"3000","accountId":"` + newAcct.String() + `","isActive":false}`
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, detReq(http.MethodPut, "/account-determinations/"+created.ID, updateBody, "coa:write", "1"))
	if rec.Code != http.StatusOK {
		t.Fatalf("update status = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	var updated accountDeterminationDTO
	_ = json.Unmarshal(rec.Body.Bytes(), &updated)
	if updated.AccountID != newAcct.String() || updated.IsActive || updated.PlantID != nil || updated.RowVersion != 2 {
		t.Fatalf("unexpected updated rule: %+v", updated)
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, detReq(http.MethodPut, "/account-determinations/"+created.ID, updateBody, "coa:write", "1"))
	if rec.Code != http.StatusConflict {
		t.Fatalf("stale update status = %d, want 409: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, detReq(http.MethodDelete, "/account-determinations/"+created.ID, "", "coa:write", "2"))
	if rec.Code != http.StatusNoContent {
		t.Fatalf("delete status = %d, want 204: %s", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, detReq(http.MethodGet, "/account-determinations/"+created.ID, "", "coa:read", ""))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("get deleted status = %d, want 404: %s", rec.Code, rec.Body.String())
	}
}

func TestAccountDeterminationValidation(t *testing.T) {
	coaID, st, h := newDetServer()
	acctID := uuid.New()
	st.addAccount(coaID, acctID)
	otherCoa := uuid.New()

	cases := []struct {
		name string
		body string
		perm string
		want int
	}{
		{
			name: "missing permission",
			body: `{"chartOfAccountsId":"` + coaID.String() + `","transactionKey":"BSX","accountId":"` + acctID.String() + `"}`,
			perm: "coa:read",
			want: http.StatusForbidden,
		},
		{
			name: "empty transaction key",
			body: `{"chartOfAccountsId":"` + coaID.String() + `","transactionKey":" ","accountId":"` + acctID.String() + `"}`,
			perm: "coa:write",
			want: http.StatusBadRequest,
		},
		{
			name: "invalid plant uuid",
			body: `{"chartOfAccountsId":"` + coaID.String() + `","transactionKey":"BSX","plantId":"nope","accountId":"` + acctID.String() + `"}`,
			perm: "coa:write",
			want: http.StatusBadRequest,
		},
		{
			name: "account not found",
			body: `{"chartOfAccountsId":"` + coaID.String() + `","transactionKey":"BSX","accountId":"` + uuid.NewString() + `"}`,
			perm: "coa:write",
			want: http.StatusBadRequest,
		},
		{
			name: "account in other chart",
			body: `{"chartOfAccountsId":"` + otherCoa.String() + `","transactionKey":"BSX","accountId":"` + acctID.String() + `"}`,
			perm: "coa:write",
			want: http.StatusBadRequest,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h.ServeHTTP(rec, detReq(http.MethodPost, "/account-determinations", tc.body, tc.perm, ""))
			if rec.Code != tc.want {
				t.Fatalf("status = %d, want %d: %s", rec.Code, tc.want, rec.Body.String())
			}
		})
	}
}
