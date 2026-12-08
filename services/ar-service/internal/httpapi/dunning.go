package httpapi

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (s *Server) listDunningRuns(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "ar:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	rows, total, err := s.repo.ListDunningRuns(r.Context(), scope, limit, offset)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: rows,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) getDunningRun(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "ar:read")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := s.repo.GetDunningRun(r.Context(), scope, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, res.RowVersion, res)
}

func (s *Server) createDunningRun(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "ar:write")
	if !ok {
		return
	}
	var req struct {
		RunNo   string `json:"runNo"`
		RunDate string `json:"runDate"`
	}
	key, hash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	runNo := strings.TrimSpace(req.RunNo)
	if runNo == "" {
		runNo = fmt.Sprintf("DUN-%s-%04d", time.Now().UTC().Format("20060102"), time.Now().UTC().Unix()%10000)
	}
	runDateStr := strings.TrimSpace(req.RunDate)
	if runDateStr == "" {
		runDateStr = time.Now().UTC().Format("2006-01-02")
	}
	runDate, err := platform.ParseDate(runDateStr)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("runDate harus YYYY-MM-DD"))
		return
	}
	res, err := s.repo.GenerateDunningRun(r.Context(), scope, scope[0], user, runNo, runDate)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, hash, http.StatusCreated, res.RowVersion, res)
}

func (s *Server) sendDunningRun(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "ar:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	res, err := s.repo.SendDunningRun(r.Context(), scope, id, user, httpx.CorrelationUUID(r))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, res.RowVersion, res)
}
