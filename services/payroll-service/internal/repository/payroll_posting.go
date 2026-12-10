package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/payroll-service/internal/payrolldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (r *PayrollRunRepository) loadDetail(ctx context.Context, qt *payrolldb.Queries, run payrolldb.GetPayrollRunRow) (PayrollRunDetail, error) {
	out := PayrollRunDetail{
		ID:             run.ID,
		OrganizationID: run.OrganizationID,
		RunNo:          run.RunNo,
		PeriodMonth:    run.PeriodMonth,
		PeriodYear:     run.PeriodYear,
		Status:         run.Status,
		CorrelationID:  run.CorrelationID,
		RowVersion:     run.RowVersion,
	}
	if run.GlJournalRef != nil {
		out.GLJournalRef = *run.GlJournalRef
	}
	resRows, err := qt.ListPayrollResultsByRun(ctx, run.ID)
	if err != nil {
		return out, httpx.MapDBError(err, "")
	}
	lineRows, err := qt.ListPayrollResultLinesByRun(ctx, run.ID)
	if err != nil {
		return out, httpx.MapDBError(err, "")
	}
	contribRows, err := qt.ListStatutoryContributionsByRun(ctx, run.ID)
	if err != nil {
		return out, httpx.MapDBError(err, "")
	}

	verByResultID := make(map[uuid.UUID]string, len(resRows))
	for _, row := range resRows {
		if row.PiiKeyVersion != nil {
			verByResultID[row.ID] = *row.PiiKeyVersion
		}
	}

	lineMap := make(map[uuid.UUID][]PayrollResultLineDTO)
	for _, l := range lineRows {
		amtStr := platform.FormatNumeric(l.Amount, 4)
		if l.EncryptedAmount != nil && *l.EncryptedAmount != "" {
			if pt, err := r.piiKeyring.DecryptField(verByResultID[l.PayrollResultID], *l.EncryptedAmount); err == nil {
				amtStr = pt
			} else {
				return out, fmt.Errorf("decrypt result_line amount: %w", err)
			}
		}
		lineMap[l.PayrollResultID] = append(lineMap[l.PayrollResultID], PayrollResultLineDTO{
			ID:            l.ID,
			ComponentCode: l.ComponentCode,
			Amount:        amtStr,
		})
	}
	contribMap := make(map[uuid.UUID][]StatutoryContributionDTO)
	for _, c := range contribRows {
		empAmtStr := platform.FormatNumeric(c.EmployeeAmount, 4)
		emprAmtStr := platform.FormatNumeric(c.EmployerAmount, 4)
		verHint := verByResultID[c.PayrollResultID]
		if c.EncryptedEmployeeAmount != nil && *c.EncryptedEmployeeAmount != "" {
			if pt, err := r.piiKeyring.DecryptField(verHint, *c.EncryptedEmployeeAmount); err == nil {
				empAmtStr = pt
			} else {
				return out, fmt.Errorf("decrypt statutory employee_amount: %w", err)
			}
		}
		if c.EncryptedEmployerAmount != nil && *c.EncryptedEmployerAmount != "" {
			if pt, err := r.piiKeyring.DecryptField(verHint, *c.EncryptedEmployerAmount); err == nil {
				emprAmtStr = pt
			} else {
				return out, fmt.Errorf("decrypt statutory employer_amount: %w", err)
			}
		}
		contribMap[c.PayrollResultID] = append(contribMap[c.PayrollResultID], StatutoryContributionDTO{
			ID:               c.ID,
			ContributionType: c.ContributionType,
			EmployeeAmount:   empAmtStr,
			EmployerAmount:   emprAmtStr,
		})
	}
	results := make([]PayrollResultDTO, 0, len(resRows))
	for _, row := range resRows {
		grossStr := platform.FormatNumeric(row.GrossAmount, 4)
		dedStr := platform.FormatNumeric(row.DeductionAmount, 4)
		taxStr := platform.FormatNumeric(row.TaxAmount, 4)
		netStr := platform.FormatNumeric(row.NetAmount, 4)
		verHint := ""
		if row.PiiKeyVersion != nil {
			verHint = *row.PiiKeyVersion
		}
		if row.EncryptedGross != nil && *row.EncryptedGross != "" {
			if pt, err := r.piiKeyring.DecryptField(verHint, *row.EncryptedGross); err == nil {
				grossStr = pt
			} else {
				return out, fmt.Errorf("decrypt gross_amount: %w", err)
			}
		}
		if row.EncryptedDeduction != nil && *row.EncryptedDeduction != "" {
			if pt, err := r.piiKeyring.DecryptField(verHint, *row.EncryptedDeduction); err == nil {
				dedStr = pt
			} else {
				return out, fmt.Errorf("decrypt deduction_amount: %w", err)
			}
		}
		if row.EncryptedTax != nil && *row.EncryptedTax != "" {
			if pt, err := r.piiKeyring.DecryptField(verHint, *row.EncryptedTax); err == nil {
				taxStr = pt
			} else {
				return out, fmt.Errorf("decrypt tax_amount: %w", err)
			}
		}
		if row.EncryptedNet != nil && *row.EncryptedNet != "" {
			if pt, err := r.piiKeyring.DecryptField(verHint, *row.EncryptedNet); err == nil {
				netStr = pt
			} else {
				return out, fmt.Errorf("decrypt net_amount: %w", err)
			}
		}
		results = append(results, PayrollResultDTO{
			ID:                     row.ID,
			EmployeeID:             row.EmployeeID,
			GrossAmount:            grossStr,
			DeductionAmount:        dedStr,
			TaxAmount:              taxStr,
			NetAmount:              netStr,
			RowVersion:             row.RowVersion,
			Lines:                  lineMap[row.ID],
			StatutoryContributions: contribMap[row.ID],
		})
	}
	out.Results = results
	return out, nil
}

func (r *PayrollRunRepository) ApproveAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, updatedBy, corrID uuid.UUID) (PayrollRunDetail, error) {
	var out PayrollRunDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		run, err := qt.GetPayrollRun(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("payroll run tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if run.Status != "Calculated" {
			return httpx.Conflict("INVALID_STATE", "hanya payroll run berstatus Calculated yang dapat disetujui")
		}
		if run.RowVersion != version {
			return httpx.Conflict("VERSION_CONFLICT", "rowVersion tidak cocok")
		}
		if run.CreatedBy != uuid.Nil && updatedBy == run.CreatedBy && !httpx.HasRole(ctx, "SYSTEM_ADMIN") {
			return &httpx.APIError{Status: 403, Code: "SOD_VIOLATION", Message: "pembuat payroll run tidak boleh menyetujui run sendiri"}
		}
		newVer, err := qt.ApprovePayrollRun(ctx, payrolldb.ApprovePayrollRunParams{
			ID:         id,
			RowVersion: version,
			UpdatedBy:  &updatedBy,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.Conflict("VERSION_CONFLICT", "payroll run gagal disetujui")
			}
			return httpx.MapDBError(err, "")
		}
		run.Status = "Approved"
		run.RowVersion = newVer

		payload, _ := json.Marshal(map[string]any{"runNo": run.RunNo, "status": "Approved"})
		if err := qt.InsertOutbox(ctx, payrolldb.InsertOutboxParams{
			AggregateType:  "PayrollRun",
			AggregateID:    run.ID,
			EventType:      "payroll.run.approved",
			Payload:        payload,
			OrganizationID: run.OrganizationID,
			CorrelationID:  corrID,
		}); err != nil {
			return httpx.MapDBError(err, "")
		}
		out, err = r.loadDetail(ctx, qt, run)
		return err
	})
	return out, err
}

func sumPayrollResultTotals(results []PayrollResultDTO) (grossStr, taxStr, netStr, empBpjsStr, emprBpjsStr string, err error) {
	grossSum := new(big.Rat)
	taxSum := new(big.Rat)
	netSum := new(big.Rat)
	empBpjsSum := new(big.Rat)
	emprBpjsSum := new(big.Rat)
	for _, res := range results {
		gNum, e := platform.ParseOptionalNumeric(res.GrossAmount)
		if e != nil {
			return "", "", "", "", "", fmt.Errorf("invalid grossAmount %q: %w", res.GrossAmount, e)
		}
		tNum, e := platform.ParseOptionalNumeric(res.TaxAmount)
		if e != nil {
			return "", "", "", "", "", fmt.Errorf("invalid taxAmount %q: %w", res.TaxAmount, e)
		}
		nNum, e := platform.ParseOptionalNumeric(res.NetAmount)
		if e != nil {
			return "", "", "", "", "", fmt.Errorf("invalid netAmount %q: %w", res.NetAmount, e)
		}
		grossSum.Add(grossSum, platform.NumericToRat(gNum))
		taxSum.Add(taxSum, platform.NumericToRat(tNum))
		netSum.Add(netSum, platform.NumericToRat(nNum))
		for _, c := range res.StatutoryContributions {
			if eNum, e := platform.ParseOptionalNumeric(c.EmployeeAmount); e == nil {
				empBpjsSum.Add(empBpjsSum, platform.NumericToRat(eNum))
			}
			if rNum, e := platform.ParseOptionalNumeric(c.EmployerAmount); e == nil {
				emprBpjsSum.Add(emprBpjsSum, platform.NumericToRat(rNum))
			}
		}
	}
	gOut, _ := platform.RatToNumeric(grossSum, 4)
	tOut, _ := platform.RatToNumeric(taxSum, 4)
	nOut, _ := platform.RatToNumeric(netSum, 4)
	ebOut, _ := platform.RatToNumeric(empBpjsSum, 4)
	rbOut, _ := platform.RatToNumeric(emprBpjsSum, 4)
	return platform.FormatNumeric(gOut, 4), platform.FormatNumeric(tOut, 4), platform.FormatNumeric(nOut, 4),
		platform.FormatNumeric(ebOut, 4), platform.FormatNumeric(rbOut, 4), nil
}

func (r *PayrollRunRepository) PostAndEmit(ctx context.Context, scope []uuid.UUID, id uuid.UUID, version int32, glJournalRef string, updatedBy, corrID uuid.UUID) (PayrollRunDetail, error) {
	var out PayrollRunDetail
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		qt := r.q.WithTx(tx)
		run, err := qt.GetPayrollRun(ctx, id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.NotFound("payroll run tidak ditemukan")
			}
			return httpx.MapDBError(err, "")
		}
		if run.Status != "Approved" {
			return httpx.Conflict("INVALID_STATE", "hanya payroll run berstatus Approved yang dapat diposting")
		}
		if run.RowVersion != version {
			return httpx.Conflict("VERSION_CONFLICT", "rowVersion tidak cocok")
		}
		if glJournalRef == "" {
			glJournalRef = "AUTO-" + run.RunNo
		}
		newVer, err := qt.PostPayrollRun(ctx, payrolldb.PostPayrollRunParams{
			ID:           id,
			RowVersion:   version,
			UpdatedBy:    &updatedBy,
			GlJournalRef: &glJournalRef,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.Conflict("VERSION_CONFLICT", "payroll run gagal diposting")
			}
			return httpx.MapDBError(err, "")
		}
		run.Status = "Posted"
		run.GlJournalRef = &glJournalRef
		run.RowVersion = newVer

		out, err = r.loadDetail(ctx, qt, run)
		if err != nil {
			return err
		}
		totGrossStr, totTaxStr, totNetStr, totEmpBpjsStr, totEmprBpjsStr, err := sumPayrollResultTotals(out.Results)
		if err != nil {
			return err
		}

		postedPayload, err := json.Marshal(map[string]any{
			"runNo":             run.RunNo,
			"period":            fmt.Sprintf("%d-%d", run.PeriodYear, run.PeriodMonth),
			"periodCode":        fmt.Sprintf("%04d-%02d", run.PeriodYear, run.PeriodMonth),
			"status":            "Posted",
			"glJournalRef":      glJournalRef,
			"totalAmount":       totGrossStr,
			"totalGross":        totGrossStr,
			"totalTax":          totTaxStr,
			"totalNet":          totNetStr,
			"totalEmployeeBpjs": totEmpBpjsStr,
			"totalEmployerBpjs": totEmprBpjsStr,
			"employeeCount":     len(out.Results),
		})
		if err != nil {
			return err
		}
		if err := qt.InsertOutbox(ctx, payrolldb.InsertOutboxParams{
			AggregateType:  "PayrollRun",
			AggregateID:    run.ID,
			EventType:      "payroll.run.posted",
			Payload:        postedPayload,
			OrganizationID: run.OrganizationID,
			CorrelationID:  corrID,
		}); err != nil {
			return httpx.MapDBError(err, "")
		}
		if err := qt.InsertOutbox(ctx, payrolldb.InsertOutboxParams{
			AggregateType:  "PayrollRun",
			AggregateID:    run.ID,
			EventType:      "payroll.run.completed",
			Payload:        postedPayload,
			OrganizationID: run.OrganizationID,
			CorrelationID:  corrID,
		}); err != nil {
			return httpx.MapDBError(err, "")
		}
		return nil
	})
	return out, err
}
