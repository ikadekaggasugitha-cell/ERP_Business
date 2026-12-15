package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/user-service/internal/userdb"
)

type fakeUserStore struct{}

func (f *fakeUserStore) CreateAndEmit(_ context.Context, _ []uuid.UUID, _ userdb.CreateAppUserParams, _ userdb.InsertOutboxParams) (userdb.CreateAppUserRow, error) {
	return userdb.CreateAppUserRow{ID: uuid.MustParse("10000000-0000-0000-0000-000000000011"), Status: "Active", RowVersion: 1}, nil
}

func (f *fakeUserStore) ProvisionAndEmit(_ context.Context, _ []uuid.UUID, _ userdb.CreateAppUserParams, assigns []userdb.CreateUserOrgAssignmentParams, _ userdb.InsertOutboxParams) (userdb.CreateAppUserRow, []userdb.CreateUserOrgAssignmentRow, error) {
	rows := make([]userdb.CreateUserOrgAssignmentRow, len(assigns))
	for i := range assigns {
		rows[i] = userdb.CreateUserOrgAssignmentRow{ID: uuid.New(), RowVersion: 1}
	}
	return userdb.CreateAppUserRow{ID: uuid.MustParse("10000000-0000-0000-0000-000000000011"), Status: "Active", RowVersion: 1}, rows, nil
}

func (f *fakeUserStore) GetByUsernameWithRoles(_ context.Context, scope []uuid.UUID, username string) (userdb.UsrAppUser, []userdb.ListUserOrgAssignmentsRow, error) {
	uid := uuid.MustParse("10000000-0000-0000-0000-000000000011")
	return userdb.UsrAppUser{
		ID:             uid,
		OrganizationID: scope[0],
		Username:       username,
		Email:          username + "@ex.co",
		FullName:       "Dynamic User",
		Status:         "Active",
		RowVersion:     1,
	}, []userdb.ListUserOrgAssignmentsRow{{ID: uuid.New(), UserID: uid, OrganizationRefID: scope[0], RoleID: uuid.New(), RowVersion: 1}}, nil
}

func (f *fakeUserStore) GetWithRoles(_ context.Context, scope []uuid.UUID, id uuid.UUID) (userdb.UsrAppUser, []userdb.ListUserOrgAssignmentsRow, error) {
	return userdb.UsrAppUser{
		ID:             id,
		OrganizationID: scope[0],
		Username:       "alice",
		Email:          "alice@ex.co",
		FullName:       "Alice",
		Status:         "Active",
		RowVersion:     1,
	}, []userdb.ListUserOrgAssignmentsRow{{ID: uuid.New(), UserID: id, OrganizationRefID: scope[0], RoleID: uuid.New(), RowVersion: 1}}, nil
}

func (f *fakeUserStore) ListWithCount(_ context.Context, scope []uuid.UUID, _ userdb.ListAppUsersParams) ([]userdb.ListAppUsersRow, int64, error) {
	return []userdb.ListAppUsersRow{{
		ID:             uuid.MustParse("10000000-0000-0000-0000-000000000011"),
		OrganizationID: scope[0],
		Username:       "alice",
		Email:          "alice@ex.co",
		FullName:       "Alice",
		Status:         "Active",
		RowVersion:     1,
	}}, 1, nil
}

func (f *fakeUserStore) UpdateAndEmit(_ context.Context, _ []uuid.UUID, _ userdb.UpdateAppUserParams, _ userdb.InsertOutboxParams) (userdb.UpdateAppUserRow, error) {
	return userdb.UpdateAppUserRow{Status: "Active", RowVersion: 2}, nil
}

func (f *fakeUserStore) ChangeStatusAndEmit(_ context.Context, _ []uuid.UUID, arg userdb.ChangeUserStatusParams, _ userdb.InsertOutboxParams) (userdb.ChangeUserStatusRow, error) {
	status := arg.Status
	if status == "" {
		status = "Inactive"
	}
	return userdb.ChangeUserStatusRow{Status: status, RowVersion: arg.RowVersion + 1}, nil
}

func (f *fakeUserStore) DeleteUser(_ context.Context, _ []uuid.UUID, _ userdb.DeleteAppUserParams) (int64, error) {
	return 1, nil
}

func (f *fakeUserStore) AssignRoleAndEmit(_ context.Context, _ []uuid.UUID, _ userdb.CreateUserOrgAssignmentParams, _ userdb.InsertOutboxParams) (userdb.CreateUserOrgAssignmentRow, error) {
	return userdb.CreateUserOrgAssignmentRow{ID: uuid.New(), RowVersion: 1}, nil
}

func (f *fakeUserStore) RemoveRoleAndEmit(_ context.Context, _ []uuid.UUID, _ userdb.RemoveUserOrgAssignmentParams, _ userdb.InsertOutboxParams) (int64, error) {
	return 1, nil
}

func (f *fakeUserStore) LinkIdentityAndEmit(_ context.Context, _ []uuid.UUID, _ userdb.CreateUserIdentityParams, _ userdb.InsertOutboxParams) (userdb.CreateUserIdentityRow, error) {
	return userdb.CreateUserIdentityRow{ID: uuid.MustParse("30000000-0000-0000-0000-000000000001"), RowVersion: 1}, nil
}

func (f *fakeUserStore) ListIdentities(_ context.Context, scope []uuid.UUID, userID uuid.UUID) ([]userdb.ListUserIdentitiesRow, error) {
	return []userdb.ListUserIdentitiesRow{{
		ID:             uuid.MustParse("30000000-0000-0000-0000-000000000001"),
		OrganizationID: scope[0],
		UserID:         userID,
		Provider:       "oidc",
		Subject:        "sub-123",
		RowVersion:     1,
	}}, nil
}

func (f *fakeUserStore) GetByIdentityWithRoles(_ context.Context, scope []uuid.UUID, provider, subject string) (userdb.UsrAppUser, []userdb.ListUserOrgAssignmentsRow, error) {
	uid := uuid.MustParse("10000000-0000-0000-0000-000000000011")
	return userdb.UsrAppUser{
		ID:             uid,
		OrganizationID: scope[0],
		Username:       "federated." + provider,
		Email:          subject + "@ex.co",
		FullName:       "Federated User",
		Status:         "Active",
		RowVersion:     1,
	}, []userdb.ListUserOrgAssignmentsRow{{ID: uuid.New(), UserID: uid, OrganizationRefID: scope[0], RoleID: uuid.New(), RowVersion: 1}}, nil
}

func (f *fakeUserStore) UnlinkIdentity(_ context.Context, _ []uuid.UUID, _ userdb.DeleteUserIdentityParams) (int64, error) {
	return 1, nil
}

func userHeaders(perms string) map[string]string {
	return map[string]string{
		"X-Org-Scope":   "00000000-0000-0000-0000-000000000001",
		"X-User-ID":     "00000000-0000-0000-0000-000000000010",
		"X-Permissions": perms,
	}
}

func callHTTP(t *testing.T, h http.Handler, method, path string, body any, hdrs map[string]string) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	for k, v := range hdrs {
		req.Header.Set(k, v)
	}
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	return rr
}

func TestUserEndpointsRBACCRUDDisableAndRoles(t *testing.T) {
	mux := http.NewServeMux()
	NewServer(&fakeUserStore{}).Register(mux)
	h := httpx.Middleware(mux)

	if rr := callHTTP(t, h, http.MethodGet, "/users", nil, userHeaders("ap:read")); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 without user:read, got %d", rr.Code)
	}

	if rr := callHTTP(t, h, http.MethodPost, "/users", map[string]any{
		"username": "bad",
		"email":    "not-an-email",
		"fullName": "Bad",
	}, userHeaders("user:write")); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for bad email, got %d", rr.Code)
	}

	hdrs := userHeaders("user:read,user:write")
	rr := callHTTP(t, h, http.MethodPost, "/users", map[string]any{
		"username": "alice",
		"email":    "alice@ex.co",
		"fullName": "Alice",
	}, hdrs)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create user, got %d (%s)", rr.Code, rr.Body.String())
	}

	rr = callHTTP(t, h, http.MethodGet, "/users", nil, hdrs)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 on list users, got %d", rr.Code)
	}
	var env httpx.ListEnvelope
	_ = json.Unmarshal(rr.Body.Bytes(), &env)
	if env.Page.TotalElements != 1 {
		t.Fatalf("expected totalElements=1, got %+v", env.Page)
	}

	hdrs["If-Match"] = `"1"`
	rr = callHTTP(t, h, http.MethodPost, "/users/10000000-0000-0000-0000-000000000011/disable", nil, hdrs)
	if rr.Code != http.StatusOK {
		t.Fatalf("expected 200 on disable, got %d (%s)", rr.Code, rr.Body.String())
	}

	rr = callHTTP(t, h, http.MethodPost, "/users/10000000-0000-0000-0000-000000000011/roles", map[string]any{
		"roleId": "20000000-0000-0000-0000-000000000001",
	}, hdrs)
	if rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 on assign role, got %d (%s)", rr.Code, rr.Body.String())
	}

	rr = callHTTP(t, h, http.MethodPost, "/users/10000000-0000-0000-0000-000000000011/roles", map[string]any{
		"roleId":            "20000000-0000-0000-0000-000000000001",
		"organizationRefId": "99999999-9999-9999-9999-999999999999",
	}, hdrs)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 assigning role to out-of-scope org, got %d (%s)", rr.Code, rr.Body.String())
	}

	rr = callHTTP(t, h, http.MethodPost, "/users/10000000-0000-0000-0000-000000000011/roles", map[string]any{
		"roleId":            "20000000-0000-0000-0000-000000000001",
		"organizationRefId": "00000000-0000-0000-0000-000000000000",
	}, hdrs)
	if rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 assigning role to system org uuid.Nil, got %d (%s)", rr.Code, rr.Body.String())
	}

	rr = callHTTP(t, h, http.MethodDelete, "/users/10000000-0000-0000-0000-000000000011/roles/20000000-0000-0000-0000-000000000001", nil, hdrs)
	if rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on remove role, got %d", rr.Code)
	}
}

func TestUserSelfGetAllowedAndDeleteRequiresAdminNonSelf(t *testing.T) {
	mux := http.NewServeMux()
	NewServer(&fakeUserStore{}).Register(mux)
	h := httpx.Middleware(mux)

	selfID := "00000000-0000-0000-0000-000000000010"
	otherID := "00000000-0000-0000-0000-000000000099"

	// Non-admin user can GET their own profile without user:read.
	if rr := callHTTP(t, h, http.MethodGet, "/users/"+selfID, nil, userHeaders("gl:read")); rr.Code != http.StatusOK {
		t.Fatalf("expected 200 for self GET without user:read, got %d: %s", rr.Code, rr.Body.String())
	}

	// Non-admin user cannot DELETE their own account or another user's account.
	nonAdminHdrs := userHeaders("gl:read")
	nonAdminHdrs["If-Match"] = `"1"`
	if rr := callHTTP(t, h, http.MethodDelete, "/users/"+selfID, nil, nonAdminHdrs); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for self DELETE without user:write, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := callHTTP(t, h, http.MethodDelete, "/users/"+otherID, nil, nonAdminHdrs); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for deleting another user without user:write, got %d", rr.Code)
	}

	// Admin with user:write cannot delete their own account, but can delete another user.
	adminHdrs := userHeaders("user:read,user:write")
	adminHdrs["If-Match"] = `"1"`
	if rr := callHTTP(t, h, http.MethodDelete, "/users/"+selfID, nil, adminHdrs); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when admin attempts self DELETE, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := callHTTP(t, h, http.MethodDelete, "/users/"+otherID, nil, adminHdrs); rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204 when admin deletes another user, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestTieredAdminAntiEscalationRequiresRoleCode(t *testing.T) {
	mux := http.NewServeMux()
	NewServer(&fakeUserStore{}).Register(mux)
	h := httpx.Middleware(mux)

	hdrs := map[string]string{
		"X-Org-Scope":   "00000000-0000-0000-0000-000000000001",
		"X-User-ID":     "00000000-0000-0000-0000-000000000010",
		"X-Roles":       "BRANCH_ADMIN",
		"X-Permissions": "user:read,user:write",
	}
	if rr := callHTTP(t, h, http.MethodPost, "/users/10000000-0000-0000-0000-000000000011/roles", map[string]any{
		"roleId": "20000000-0000-0000-0000-000000000001",
	}, hdrs); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when BRANCH_ADMIN omits roleCode, got %d (%s)", rr.Code, rr.Body.String())
	}
	if rr := callHTTP(t, h, http.MethodPost, "/users/10000000-0000-0000-0000-000000000011/roles", map[string]any{
		"roleId":   "20000000-0000-0000-0000-000000000001",
		"roleCode": "SYSTEM_ADMIN",
	}, hdrs); rr.Code != http.StatusForbidden {
		t.Fatalf("expected 403 when BRANCH_ADMIN assigns SYSTEM_ADMIN, got %d (%s)", rr.Code, rr.Body.String())
	}
}

func TestUserIdentityFederationEndpoints(t *testing.T) {
	mux := http.NewServeMux()
	NewServer(&fakeUserStore{}).Register(mux)
	h := httpx.Middleware(mux)

	hdrs := userHeaders("user:read,user:write")
	hdrs["Idempotency-Key"] = "id-link-1"
	hdrs["If-Match"] = `"1"`
	idPath := "/users/10000000-0000-0000-0000-000000000011/identities"

	if rr := callHTTP(t, h, http.MethodPost, idPath, map[string]any{"provider": "oidc"}, hdrs); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when subject missing, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := callHTTP(t, h, http.MethodPost, idPath, map[string]any{"provider": "OIDC", "subject": "sub-123"}, hdrs); rr.Code != http.StatusCreated {
		t.Fatalf("expected 201 linking identity, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := callHTTP(t, h, http.MethodGet, idPath, nil, hdrs); rr.Code != http.StatusOK || !bytes.Contains(rr.Body.Bytes(), []byte(`"subject":"sub-123"`)) {
		t.Fatalf("expected 200 listing identities, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := callHTTP(t, h, http.MethodGet, "/users/by-identity?provider=oidc&subject=sub-123", nil, hdrs); rr.Code != http.StatusOK || !bytes.Contains(rr.Body.Bytes(), []byte(`"username":"federated.oidc"`)) {
		t.Fatalf("expected 200 lookup by identity, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := callHTTP(t, h, http.MethodDelete, idPath+"/30000000-0000-0000-0000-000000000001", nil, hdrs); rr.Code != http.StatusNoContent {
		t.Fatalf("expected 204 unlinking identity, got %d: %s", rr.Code, rr.Body.String())
	}
}

func TestSelfServicePrivacyDeletionRequest(t *testing.T) {
	mux := http.NewServeMux()
	NewServer(&fakeUserStore{}).Register(mux)
	h := httpx.Middleware(mux)

	hdrs := userHeaders("gl:read")
	hdrs["Idempotency-Key"] = "del-self-1"
	if rr := callHTTP(t, h, http.MethodPost, "/users/me/deletion-request", map[string]any{"confirmUsername": "alice"}, hdrs); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when reason missing, got %d: %s", rr.Code, rr.Body.String())
	}
	if rr := callHTTP(t, h, http.MethodPost, "/users/me/deletion-request", map[string]any{"confirmUsername": "wrong", "reason": "UU PDP"}, hdrs); rr.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when confirmUsername mismatch, got %d: %s", rr.Code, rr.Body.String())
	}
	rr := callHTTP(t, h, http.MethodPost, "/users/me/deletion-request", map[string]any{"confirmUsername": "Alice", "reason": "Hapus data sesuai UU PDP Pasal 17"}, hdrs)
	if rr.Code != http.StatusAccepted || !bytes.Contains(rr.Body.Bytes(), []byte(`"status":"Suspended"`)) || !bytes.Contains(rr.Body.Bytes(), []byte(`"eventType":"user.privacy.deletion_requested"`)) {
		t.Fatalf("expected 202 Suspended deletion request, got %d: %s", rr.Code, rr.Body.String())
	}
	// Idempotent replay should return identical 202 response without hitting backend validation conflict.
	replay := callHTTP(t, h, http.MethodPost, "/users/me/deletion-request", map[string]any{"confirmUsername": "Alice", "reason": "Hapus data sesuai UU PDP Pasal 17"}, hdrs)
	if replay.Code != http.StatusAccepted || !bytes.Equal(rr.Body.Bytes(), replay.Body.Bytes()) {
		t.Fatalf("expected idempotent 202 replay, got %d: %s", replay.Code, replay.Body.String())
	}
}
