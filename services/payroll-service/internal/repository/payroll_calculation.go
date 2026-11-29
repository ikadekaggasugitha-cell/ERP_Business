package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/payroll-service/internal/calc"
	"github.com/sinergiinvestasiproperti/erp/services/payroll-service/internal/payrolldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

func (r *PayrollRunRepository) EncryptAmounts(gross, tax, net string) (encGross, encTax, encNet string, err error) {
	if encGross, err = platform.EncryptField(r.piiKey, gross); err != nil {
		return "", "", "", err
	}
	if encTax, err = platform.EncryptField(r.piiKey, tax); err != nil {
		return "", "", "", err
	}
	if encNet, err = platform.EncryptField(r.piiKey, net); err != nil {
		return "", "", "", err
	}
	return encGross, encTax, encNet, nil
}

func (r *PayrollRunRepository) CalculateAndEmit(
	ctx context.Context,
	scope []uuid.UUID,
	id uuid.UUID,
	version int32,
	summaryGross *big.Rat,
	employees []calc.EmployeeInput,
	updatedBy uuid.UUID,
) (PayrollRunDetail, error) {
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
		if run.Status != "Draft" {
			return httpx.Conflict("INVALID_STATE", "hanya payroll run berstatus Draft yang dapat dihitung")
		}
		if run.RowVersion != version {
			return httpx.Conflict("VERSION_CONFLICT", "rowVersion tidak cocok")
		}
		if len(employees) == 0 {
			return httpx.Unprocessable("EMPTY_EMPLOYEES", "minimal 1 karyawan wajib disertakan dalam perhitungan payroll")
		}
		if err := qt.DeletePayrollResultsByRun(ctx, id); err != nil {
			return httpx.MapDBError(err, "")
		}

		zeroNum, _ := platform.ParseNumeric("0.0000")
		piiVer := "v1"
		grossSum := new(big.Rat)
		taxSum := new(big.Rat)
		netSum := new(big.Rat)
		empBpjsSum := new(big.Rat)
		emprBpjsSum := new(big.Rat)

		for _, emp := range employees {
			if cached, errCache := qt.GetEmployeeCache(ctx, payrolldb.GetEmployeeCacheParams{
				OrganizationID: run.OrganizationID,
				EmployeeID:     emp.EmployeeID,
			}); errCache == nil && cached.Status != "" && cached.Status != "Active" {
				return httpx.Unprocessable("EMPLOYEE_INACTIVE", "karyawan tidak aktif atau sudah diterminasi")
			}
			comp, err := calc.ComputeEmployee(emp)
			if err != nil {
				return httpx.Unprocessable("CALCULATION_ERROR", err.Error())
			}
			gStr := platform.FormatNumeric(comp.Gross, 4)
			dStr := platform.FormatNumeric(comp.Deduction, 4)
			tStr := platform.FormatNumeric(comp.TaxPPh21, 4)
			nStr := platform.FormatNumeric(comp.Net, 4)
			grossSum.Add(grossSum, platform.NumericToRat(comp.Gross))
			taxSum.Add(taxSum, platform.NumericToRat(comp.TaxPPh21))
			netSum.Add(netSum, platform.NumericToRat(comp.Net))

			encG, encT, encN, err := r.EncryptAmounts(gStr, tStr, nStr)
			if err != nil {
				return err
			}
			encD, err := platform.EncryptField(r.piiKey, dStr)
			if err != nil {
				return err
			}
			resRow, err := qt.CreatePayrollResult(ctx, payrolldb.CreatePayrollResultParams{
				OrganizationID:     run.OrganizationID,
				PayrollRunID:       run.ID,
				EmployeeID:         emp.EmployeeID,
				GrossAmount:        zeroNum,
				DeductionAmount:    zeroNum,
				TaxAmount:          zeroNum,
				NetAmount:          zeroNum,
				EncryptedGross:     &encG,
				EncryptedDeduction: &encD,
				EncryptedNet:       &encN,
				EncryptedTax:       &encT,
				PiiKeyVersion:      &piiVer,
				CreatedBy:          updatedBy,
			})
			if err != nil {
				return httpx.MapDBError(err, "duplikat employeeId pada payroll run")
			}

			linePairs := []struct {
				code string
				amt  pgtype.Numeric
			}{
				{code: "BASIC", amt: comp.Basic},
				{code: "ALLOWANCE", amt: comp.Allowance},
				{code: "BONUS", amt: comp.Bonus},
				{code: "OTHER_DEDUCTIONS", amt: comp.OtherDeductions},
				{code: "BPJS_KES_EMP", amt: comp.BPJSKesEmp},
				{code: "BPJS_JHT_EMP", amt: comp.BPJSJHTEmp},
				{code: "BPJS_JP_EMP", amt: comp.BPJSJPEmp},
				{code: "PPH21", amt: comp.TaxPPh21},
			}
			for _, lp := range linePairs {
				if rVal := platform.NumericToRat(lp.amt); rVal == nil || rVal.Sign() == 0 {
					continue
				}
				encAmt, err := platform.EncryptField(r.piiKey, platform.FormatNumeric(lp.amt, 4))
				if err != nil {
					return err
				}
				if err := qt.CreatePayrollResultLine(ctx, payrolldb.CreatePayrollResultLineParams{
					OrganizationID:  run.OrganizationID,
					PayrollResultID: resRow.ID,
					ComponentCode:   lp.code,
					Amount:          zeroNum,
					EncryptedAmount: &encAmt,
					CreatedBy:       updatedBy,
				}); err != nil {
					return httpx.MapDBError(err, "")
				}
			}

			statPairs := []struct {
				typ string
				emp pgtype.Numeric
				emr pgtype.Numeric
			}{
				{typ: "BPJS-Kesehatan", emp: comp.BPJSKesEmp, emr: comp.BPJSKesEmployer},
				{typ: "BPJS-TK-JHT", emp: comp.BPJSJHTEmp, emr: comp.BPJSJHTEmployer},
				{typ: "BPJS-TK-JP", emp: comp.BPJSJPEmp, emr: comp.BPJSJPEmployer},
				{typ: "BPJS-TK-JKK-JKM", emp: zeroNum, emr: comp.BPJSJKKJKMEmp},
			}
			for _, sp := range statPairs {
				if rEmp := platform.NumericToRat(sp.emp); rEmp != nil {
					empBpjsSum.Add(empBpjsSum, rEmp)
				}
				if rEmr := platform.NumericToRat(sp.emr); rEmr != nil {
					emprBpjsSum.Add(emprBpjsSum, rEmr)
				}
				encEmp, err := platform.EncryptField(r.piiKey, platform.FormatNumeric(sp.emp, 4))
				if err != nil {
					return err
				}
				encEmr, err := platform.EncryptField(r.piiKey, platform.FormatNumeric(sp.emr, 4))
				if err != nil {
					return err
				}
				if err := qt.CreateStatutoryContribution(ctx, payrolldb.CreateStatutoryContributionParams{
					OrganizationID:          run.OrganizationID,
					PayrollResultID:         resRow.ID,
					ContributionType:        sp.typ,
					EmployeeAmount:          zeroNum,
					EmployerAmount:          zeroNum,
					EncryptedEmployeeAmount: &encEmp,
					EncryptedEmployerAmount: &encEmr,
					CreatedBy:               updatedBy,
				}); err != nil {
					return httpx.MapDBError(err, "")
				}
			}
		}

		newVer, err := qt.CalculatePayrollRun(ctx, payrolldb.CalculatePayrollRunParams{
			ID:         run.ID,
			RowVersion: version,
			UpdatedBy:  &updatedBy,
		})
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return httpx.Conflict("VERSION_CONFLICT", "payroll run gagal diperbarui karena perubahan paralel")
			}
			return httpx.MapDBError(err, "")
		}
		run.Status = "Calculated"
		run.RowVersion = newVer

		grossNum, _ := platform.RatToNumeric(grossSum, 4)
		taxNum, _ := platform.RatToNumeric(taxSum, 4)
		netNum, _ := platform.RatToNumeric(netSum, 4)
		empBpjsNum, _ := platform.RatToNumeric(empBpjsSum, 4)
		emprBpjsNum, _ := platform.RatToNumeric(emprBpjsSum, 4)
		totGrossStr := platform.FormatNumeric(grossNum, 4)
		totTaxStr := platform.FormatNumeric(taxNum, 4)
		totNetStr := platform.FormatNumeric(netNum, 4)
		totEmpBpjsStr := platform.FormatNumeric(empBpjsNum, 4)
		totEmprBpjsStr := platform.FormatNumeric(emprBpjsNum, 4)

		payload, err := json.Marshal(map[string]any{
			"runNo":             run.RunNo,
			"period":            fmt.Sprintf("%d-%d", run.PeriodYear, run.PeriodMonth),
			"periodCode":        fmt.Sprintf("%04d-%02d", run.PeriodYear, run.PeriodMonth),
			"status":            "Calculated",
			"totalAmount":       totGrossStr,
			"totalGross":        totGrossStr,
			"totalTax":          totTaxStr,
			"totalNet":          totNetStr,
			"totalEmployeeBpjs": totEmpBpjsStr,
			"totalEmployerBpjs": totEmprBpjsStr,
			"employeeCount":     len(employees),
		})
		if err != nil {
			return err
		}
		if err := qt.InsertOutbox(ctx, payrolldb.InsertOutboxParams{
			AggregateType:  "PayrollRun",
			AggregateID:    run.ID,
			EventType:      "payroll.run.calculated",
			Payload:        payload,
			OrganizationID: run.OrganizationID,
			CorrelationID:  run.CorrelationID,
		}); err != nil {
			return httpx.MapDBError(err, "")
		}
		out, err = r.loadDetail(ctx, qt, run)
		return err
	})
	return out, err
}
