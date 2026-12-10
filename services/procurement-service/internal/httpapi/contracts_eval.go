package httpapi

import (
	"errors"
	"math/big"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/procurementdb"
	"github.com/sinergiinvestasiproperti/erp/services/procurement-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type outlineAgreementDTO struct {
	ID             string `json:"id"`
	AgreementNo    string `json:"agreementNo"`
	VendorID       string `json:"vendorId"`
	AgreementType  string `json:"agreementType"`
	ValidFrom      string `json:"validFrom"`
	ValidTo        string `json:"validTo"`
	TargetValue    string `json:"targetValue"`
	ConsumedValue  string `json:"consumedValue"`
	RemainingValue string `json:"remainingValue"`
	CurrencyCode   string `json:"currencyCode"`
	Status         string `json:"status"`
	RowVersion     int32  `json:"rowVersion"`
}

type supplierEvalDTO struct {
	ID           string `json:"id"`
	VendorID     string `json:"vendorId"`
	EvalPeriod   string `json:"evalPeriod"`
	OtdScore     string `json:"otdScore"`
	QualityScore string `json:"qualityScore"`
	PriceScore   string `json:"priceScore"`
	OverallScore string `json:"overallScore"`
	Grade        string `json:"grade"`
	Notes        string `json:"notes,omitempty"`
	RowVersion   int32  `json:"rowVersion"`
}

func toAgreementDTO(id, vendorID uuid.UUID, no, typ, curr, status string, vf, vt any, target, consumed any, rv int32) outlineAgreementDTO {
	// Overloaded via concrete helper below
	return outlineAgreementDTO{ID: id.String(), AgreementNo: no, VendorID: vendorID.String(), AgreementType: typ, CurrencyCode: curr, Status: status, RowVersion: rv}
}

func buildAgreementDTO(r procurementdb.ListOutlineAgreementsRow) outlineAgreementDTO {
	tRat := platform.NumericToRat(r.TargetValue)
	if tRat == nil {
		tRat = new(big.Rat)
	}
	cRat := platform.NumericToRat(r.ConsumedValue)
	if cRat == nil {
		cRat = new(big.Rat)
	}
	remRat := new(big.Rat).Sub(tRat, cRat)
	return outlineAgreementDTO{
		ID:             r.ID.String(),
		AgreementNo:    r.AgreementNo,
		VendorID:       r.VendorID.String(),
		AgreementType:  r.AgreementType,
		ValidFrom:      platform.FormatDate(r.ValidFrom),
		ValidTo:        platform.FormatDate(r.ValidTo),
		TargetValue:    platform.FormatNumeric(r.TargetValue, 4),
		ConsumedValue:  platform.FormatNumeric(r.ConsumedValue, 4),
		RemainingValue: remRat.FloatString(4),
		CurrencyCode:   r.CurrencyCode,
		Status:         r.Status,
		RowVersion:     r.RowVersion,
	}
}

func gradeForScore(score *big.Rat) string {
	if score == nil {
		return "C"
	}
	if score.Cmp(big.NewRat(85, 1)) >= 0 {
		return "A"
	}
	if score.Cmp(big.NewRat(70, 1)) >= 0 {
		return "B"
	}
	return "C"
}

func (s *Server) listOutlineAgreements(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "procurement:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var st *string
	if v := strings.TrimSpace(r.URL.Query().Get("status")); v != "" && v != "ALL" {
		st = &v
	}
	rows, total, err := s.repo.ListOutlineAgreementsWithCount(r.Context(), scope, procurementdb.ListOutlineAgreementsParams{
		Limit:  limit,
		Offset: offset,
		Status: st,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]outlineAgreementDTO, 0, len(rows))
	for _, row := range rows {
		out = append(out, buildAgreementDTO(row))
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createOutlineAgreement(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
		return
	}
	var req struct {
		AgreementNo   string `json:"agreementNo"`
		VendorID      string `json:"vendorId"`
		AgreementType string `json:"agreementType"`
		ValidFrom     string `json:"validFrom"`
		ValidTo       string `json:"validTo"`
		TargetValue   string `json:"targetValue"`
		CurrencyCode  string `json:"currencyCode"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	if strings.TrimSpace(req.AgreementNo) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("agreementNo wajib diisi"))
		return
	}
	vendorID, err := httpx.ParseUUIDParam("vendorId", req.VendorID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	typ := strings.TrimSpace(req.AgreementType)
	if typ == "" {
		typ = "Contract"
	}
	if typ != "Contract" && typ != "SchedulingAgreement" && typ != "BlanketPO" {
		httpx.WriteError(w, r, httpx.BadRequest("agreementType tidak valid"))
		return
	}
	vf, err := platform.ParseDate(req.ValidFrom)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("validFrom harus YYYY-MM-DD"))
		return
	}
	vt, err := platform.ParseDate(req.ValidTo)
	if err != nil || vt.Time.Before(vf.Time) {
		httpx.WriteError(w, r, httpx.BadRequest("validTo harus YYYY-MM-DD dan >= validFrom"))
		return
	}
	tNum, err := platform.ParseNumeric(req.TargetValue)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("targetValue tidak valid"))
		return
	}
	if tRat := platform.NumericToRat(tNum); tRat == nil || tRat.Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("targetValue harus > 0"))
		return
	}
	curr := strings.ToUpper(httpx.DefaultString(req.CurrencyCode, "IDR"))
	if len(curr) != 3 {
		curr = "IDR"
	}

	created, err := s.repo.CreateOutlineAgreement(r.Context(), scope, procurementdb.CreateOutlineAgreementParams{
		OrganizationID: scope[0],
		AgreementNo:    strings.TrimSpace(req.AgreementNo),
		VendorID:       vendorID,
		AgreementType:  typ,
		ValidFrom:      vf,
		ValidTo:        vt,
		TargetValue:    tNum,
		CurrencyCode:   curr,
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, "outline agreement gagal dibuat"))
		return
	}
	dto := buildAgreementDTO(procurementdb.ListOutlineAgreementsRow(created))
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, dto)
}

func (s *Server) consumeOutlineAgreement(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	var req struct {
		Amount string `json:"amount"`
	}
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	amtNum, err := platform.ParseNumeric(req.Amount)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("amount tidak valid"))
		return
	}
	if rAmt := platform.NumericToRat(amtNum); rAmt == nil || rAmt.Sign() <= 0 {
		httpx.WriteError(w, r, httpx.BadRequest("amount harus > 0"))
		return
	}
	updated, err := s.repo.ConsumeOutlineAgreementAmount(r.Context(), scope, id, amtNum, user)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("outline agreement tidak ditemukan"))
			return
		}
		if errors.Is(err, repository.ErrAgreementExceeded) {
			httpx.WriteError(w, r, &httpx.APIError{Status: http.StatusUnprocessableEntity, Code: "AGREEMENT_EXCEEDED", Message: err.Error()})
			return
		}
		if errors.Is(err, repository.ErrRFQNotOpen) {
			httpx.WriteError(w, r, httpx.Conflict("AGREEMENT_INACTIVE", "outline agreement tidak aktif"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, updated.RowVersion, buildAgreementDTO(procurementdb.ListOutlineAgreementsRow(updated)))
}

func (s *Server) listSupplierEvaluations(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "procurement:read")
	if !ok {
		return
	}
	page, size, limit, offset := httpx.PaginateParams(r)
	var vPtr *uuid.UUID
	if raw := strings.TrimSpace(r.URL.Query().Get("vendorId")); raw != "" {
		vid, err := httpx.ParseUUIDParam("vendorId", raw)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		vPtr = &vid
	}
	rows, total, err := s.repo.ListSupplierEvaluationsWithCount(r.Context(), scope, procurementdb.ListSupplierEvaluationsParams{
		Limit:    limit,
		Offset:   offset,
		VendorID: vPtr,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	out := make([]supplierEvalDTO, 0, len(rows))
	for _, row := range rows {
		notes := ""
		if row.Notes != nil {
			notes = *row.Notes
		}
		out = append(out, supplierEvalDTO{
			ID:           row.ID.String(),
			VendorID:     row.VendorID.String(),
			EvalPeriod:   row.EvalPeriod,
			OtdScore:     platform.FormatNumeric(row.OtdScore, 2),
			QualityScore: platform.FormatNumeric(row.QualityScore, 2),
			PriceScore:   platform.FormatNumeric(row.PriceScore, 2),
			OverallScore: platform.FormatNumeric(row.OverallScore, 2),
			Grade:        gradeForScore(platform.NumericToRat(row.OverallScore)),
			Notes:        notes,
			RowVersion:   row.RowVersion,
		})
	}
	httpx.WriteJSON(w, http.StatusOK, httpx.ListEnvelope{
		Data: out,
		Page: httpx.NewPageMeta(int(page), int(size), int(total)),
	})
}

func (s *Server) createSupplierEvaluation(w http.ResponseWriter, r *http.Request) {
	scope, user, ok := httpx.RequireWrite(w, r, "procurement:write")
	if !ok {
		return
	}
	var req struct {
		VendorID     string `json:"vendorId"`
		EvalPeriod   string `json:"evalPeriod"`
		OtdScore     string `json:"otdScore"`
		QualityScore string `json:"qualityScore"`
		PriceScore   string `json:"priceScore"`
		Notes        string `json:"notes"`
	}
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	vendorID, err := httpx.ParseUUIDParam("vendorId", req.VendorID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	period := strings.TrimSpace(req.EvalPeriod)
	if period == "" {
		httpx.WriteError(w, r, httpx.BadRequest("evalPeriod wajib diisi"))
		return
	}

	parseScore := func(name, raw string) (any, *big.Rat, error) {
		n, e := platform.ParseNumeric(strings.TrimSpace(raw))
		if e != nil {
			return nil, nil, httpx.BadRequest(name + " tidak valid")
		}
		rat := platform.NumericToRat(n)
		if rat == nil || rat.Sign() < 0 || rat.Cmp(big.NewRat(100, 1)) > 0 {
			return nil, nil, httpx.BadRequest(name + " harus 0..100")
		}
		return n, rat, nil
	}
	otdRaw, otdRat, err := parseScore("otdScore", req.OtdScore)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	qualRaw, qualRat, err := parseScore("qualityScore", req.QualityScore)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	priceRaw, priceRat, err := parseScore("priceScore", req.PriceScore)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	_ = otdRaw
	_ = qualRaw
	_ = priceRaw

	otdNum, _ := platform.RatToNumeric(otdRat, 2)
	qualNum, _ := platform.RatToNumeric(qualRat, 2)
	priceNum, _ := platform.RatToNumeric(priceRat, 2)

	// Overall = 40% OTD + 35% Quality + 25% Price using exact *big.Rat
	overallRat := new(big.Rat).Add(
		new(big.Rat).Mul(otdRat, big.NewRat(2, 5)),
		new(big.Rat).Add(
			new(big.Rat).Mul(qualRat, big.NewRat(7, 20)),
			new(big.Rat).Mul(priceRat, big.NewRat(1, 4)),
		),
	)
	overallNum, _ := platform.RatToNumeric(overallRat, 2)

	var notesPtr *string
	if t := strings.TrimSpace(req.Notes); t != "" {
		notesPtr = &t
	}
	created, err := s.repo.CreateSupplierEvaluation(r.Context(), scope, procurementdb.CreateSupplierEvaluationParams{
		OrganizationID: scope[0],
		VendorID:       vendorID,
		EvalPeriod:     period,
		OtdScore:       otdNum,
		QualityScore:   qualNum,
		PriceScore:     priceNum,
		OverallScore:   overallNum,
		Notes:          notesPtr,
		CreatedBy:      user,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	dto := supplierEvalDTO{
		ID:           created.ID.String(),
		VendorID:     created.VendorID.String(),
		EvalPeriod:   created.EvalPeriod,
		OtdScore:     platform.FormatNumeric(created.OtdScore, 2),
		QualityScore: platform.FormatNumeric(created.QualityScore, 2),
		PriceScore:   platform.FormatNumeric(created.PriceScore, 2),
		OverallScore: platform.FormatNumeric(created.OverallScore, 2),
		Grade:        gradeForScore(overallRat),
		Notes:        strings.TrimSpace(req.Notes),
		RowVersion:   created.RowVersion,
	}
	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusCreated, created.RowVersion, dto)
}
