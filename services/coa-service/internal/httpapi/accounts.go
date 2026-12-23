package httpapi

import (
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/coa-service/internal/coadb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
)

func (s *Server) createAccount(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "coa:write")
	if !ok {
		return
	}
	var req accountReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	coaID, err := httpx.ParseUUIDParam("chartOfAccountsId", req.ChartOfAccountsID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if strings.TrimSpace(req.Code) == "" || strings.TrimSpace(req.Name) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("code dan name wajib diisi"))
		return
	}
	if !isValidAccountType(req.AccountType) {
		httpx.WriteError(w, r, httpx.BadRequest("accountType harus Asset, Liability, Equity, Revenue, atau Expense"))
		return
	}
	var accClass *string
	if s := strings.TrimSpace(req.AccountClass); s != "" {
		accClass = &s
	}
	var parentID *uuid.UUID
	if strings.TrimSpace(req.ParentID) != "" {
		p, err := httpx.ParseUUIDParam("parentId", req.ParentID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		parentID = &p
	}
	allowPosting := true
	if req.AllowPosting != nil {
		allowPosting = *req.AllowPosting
	}

	acct := coadb.CreateAccountParams{
		OrganizationID:    scope[0],
		ChartOfAccountsID: coaID,
		Code:              strings.TrimSpace(req.Code),
		Name:              strings.TrimSpace(req.Name),
		AccountType:       req.AccountType,
		AccountClass:      accClass,
		IsControl:         req.IsControl,
		IsMonetary:        req.IsMonetary,
		AllowPosting:      allowPosting,
		ParentID:          parentID,
		CreatedBy:         user,
	}
	after := accountChangeSnapshot(acct.Code, acct.Name, acct.AccountType, acct.AccountClass, acct.IsControl, acct.IsMonetary, acct.AllowPosting, acct.ParentID)
	payload := marshalChangeEvent(map[string]any{
		"code": acct.Code, "name": acct.Name, "accountType": acct.AccountType,
		"isMonetary": acct.IsMonetary, "allowPosting": acct.AllowPosting,
	}, "I", nil, after)
	ev := coadb.InsertOutboxParams{
		AggregateType:  "Account",
		EventType:      "coa.account.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	}
	created, err := s.repo.CreateAndEmit(r.Context(), scope, acct, ev)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "kode akun sudah dipakai"))
		return
	}
	dto := accountDTO{
		ID:                created.ID.String(),
		ChartOfAccountsID: coaID.String(),
		Code:              acct.Code,
		Name:              acct.Name,
		AccountType:       acct.AccountType,
		AccountClass:      accClass,
		IsControl:         acct.IsControl,
		IsMonetary:        acct.IsMonetary,
		AllowPosting:      acct.AllowPosting,
		RowVersion:        created.RowVersion,
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, dto)
}

func (s *Server) getAccount(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "coa:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	a, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, a.RowVersion, accountDTO{
		ID:                a.ID.String(),
		ChartOfAccountsID: a.ChartOfAccountsID.String(),
		Code:              a.Code,
		Name:              a.Name,
		AccountType:       a.AccountType,
		AccountClass:      a.AccountClass,
		IsControl:         a.IsControl,
		IsMonetary:        a.IsMonetary,
		AllowPosting:      a.AllowPosting,
		RowVersion:        a.RowVersion,
	})
}

func (s *Server) listAccounts(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "coa:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	acctType := strings.TrimSpace(r.URL.Query().Get("accountType"))
	rows, total, err := s.repo.ListWithCount(r.Context(), scope, acctType, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]accountDTO, 0, len(rows))
	for _, a := range rows {
		out = append(out, accountDTO{
			ID:                a.ID.String(),
			ChartOfAccountsID: a.ChartOfAccountsID.String(),
			Code:              a.Code,
			Name:              a.Name,
			AccountType:       a.AccountType,
			AccountClass:      a.AccountClass,
			IsControl:         a.IsControl,
			IsMonetary:        a.IsMonetary,
			AllowPosting:      a.AllowPosting,
			RowVersion:        a.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) updateAccount(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "coa:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req accountReq
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if strings.TrimSpace(req.Name) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("name wajib diisi"))
		return
	}
	if !isValidAccountType(req.AccountType) {
		httpx.WriteError(w, r, httpx.BadRequest("accountType tidak valid"))
		return
	}
	var accClass *string
	if s := strings.TrimSpace(req.AccountClass); s != "" {
		accClass = &s
	}
	var parentID *uuid.UUID
	if strings.TrimSpace(req.ParentID) != "" {
		p, err := httpx.ParseUUIDParam("parentId", req.ParentID)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		if p == id {
			httpx.WriteError(w, r, httpx.BadRequest("parentId tidak boleh mereferensikan diri sendiri"))
			return
		}
		parentID = &p
	}
	existing, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	allowPosting := true
	if req.AllowPosting != nil {
		allowPosting = *req.AllowPosting
	}
	before := accountChangeSnapshot(existing.Code, existing.Name, existing.AccountType, existing.AccountClass, existing.IsControl, existing.IsMonetary, existing.AllowPosting, existing.ParentID)
	after := accountChangeSnapshot(existing.Code, strings.TrimSpace(req.Name), req.AccountType, accClass, req.IsControl, req.IsMonetary, allowPosting, parentID)
	payload := marshalChangeEvent(map[string]any{
		"code": existing.Code, "name": strings.TrimSpace(req.Name), "accountType": req.AccountType,
		"isMonetary": req.IsMonetary, "allowPosting": allowPosting,
	}, "U", before, after)
	newVer, err := s.repo.UpdateAccountAndEmit(r.Context(), scope, coadb.UpdateAccountParams{
		ID:           id,
		RowVersion:   rowVer,
		Name:         strings.TrimSpace(req.Name),
		AccountType:  req.AccountType,
		AccountClass: accClass,
		IsControl:    req.IsControl,
		IsMonetary:   req.IsMonetary,
		AllowPosting: allowPosting,
		ParentID:     parentID,
		UpdatedBy:    &user,
	}, coadb.InsertOutboxParams{
		AggregateType:  "Account",
		AggregateID:    id,
		EventType:      "coa.account.upserted",
		Payload:        payload,
		OrganizationID: scope[0],
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, accountDTO{
		ID:                id.String(),
		ChartOfAccountsID: existing.ChartOfAccountsID.String(),
		Code:              existing.Code,
		Name:              strings.TrimSpace(req.Name),
		AccountType:       req.AccountType,
		AccountClass:      accClass,
		IsControl:         req.IsControl,
		IsMonetary:        req.IsMonetary,
		AllowPosting:      allowPosting,
		RowVersion:        newVer,
	})
}

func (s *Server) deleteAccount(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "coa:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rowVer, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	existing, err := s.repo.GetByID(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau account tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	before := accountChangeSnapshot(existing.Code, existing.Name, existing.AccountType, existing.AccountClass, existing.IsControl, existing.IsMonetary, existing.AllowPosting, existing.ParentID)
	payload := marshalChangeEvent(map[string]any{
		"code": existing.Code, "name": existing.Name, "accountType": existing.AccountType,
		"isMonetary": existing.IsMonetary, "allowPosting": existing.AllowPosting,
	}, "D", before, nil)
	n, err := s.repo.DeleteAccountAndEmit(r.Context(), scope, coadb.DeleteAccountParams{ID: id, RowVersion: rowVer, UpdatedBy: &user}, coadb.InsertOutboxParams{
		AggregateType:  "Account",
		AggregateID:    id,
		EventType:      "coa.account.upserted",
		Payload:        payload,
		OrganizationID: existing.OrganizationID,
		CorrelationID:  httpx.CorrelationUUID(r),
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if n == 0 {
		httpx.WriteError(w, r, httpx.Conflict("STALE_ROW_VERSION", "rowVersion basi atau account tidak ditemukan"))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Server) accountHierarchy(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "coa:read")
	if !ok {
		return
	}
	acctType := strings.TrimSpace(r.URL.Query().Get("accountType"))
	rows, _, err := s.repo.ListWithCount(r.Context(), scope, acctType, 10000, 0)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}

	nodes := make(map[uuid.UUID]*accountTreeNode, len(rows))
	order := make([]uuid.UUID, 0, len(rows))
	for _, row := range rows {
		parentStr := ""
		if row.ParentID != nil {
			parentStr = row.ParentID.String()
		}
		nodes[row.ID] = &accountTreeNode{
			ID:              row.ID.String(),
			Code:            row.Code,
			Name:            row.Name,
			AccountType:     row.AccountType,
			ParentAccountID: parentStr,
			AllowPosting:    row.AllowPosting,
			RowVersion:      row.RowVersion,
			Children:        make([]*accountTreeNode, 0),
		}
		order = append(order, row.ID)
	}

	roots := make([]*accountTreeNode, 0)
	for _, id := range order {
		n := nodes[id]
		if n.ParentAccountID != "" {
			if pid, perr := uuid.Parse(n.ParentAccountID); perr == nil {
				if parent, ok := nodes[pid]; ok && pid != id {
					parent.Children = append(parent.Children, n)
					continue
				}
			}
		}
		roots = append(roots, n)
	}

	httpx.WriteJSON(w, http.StatusOK, map[string]any{
		"data":       roots,
		"totalNodes": len(rows),
	})
}
