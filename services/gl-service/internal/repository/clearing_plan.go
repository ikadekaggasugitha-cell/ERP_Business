package repository

import (
	"context"
	"errors"
	"fmt"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/gl-service/internal/gldb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// PostPlan is an atomic subledger event posting: one or more balanced journals
// plus GR/IR, open-item and clearing-document mutations with a single idempotency mark.
type PostPlan struct {
	Mark            gldb.MarkEventProcessedParams
	Journals        []JournalSpec
	GRIRCreates     []GRIRCreate
	OpenItemCreates []OpenItemCreate
	GRIRUpdates     []GRIRUpdate
	OpenItemUpdates []OpenItemUpdate
	ClearingDocs    []ClearingDocCreate
}

type JournalSpec struct {
	Entry           gldb.CreateJournalEntryParams
	Lines           []gldb.CreateJournalLineParams
	SourceEventType string
	SourceDocRef    string
}

type GRIRCreate struct {
	Params       gldb.CreateGRIRClearingParams
	JournalIndex int
}

type OpenItemCreate struct {
	Params       gldb.CreateOpenItemParams
	JournalIndex int
	LineNo       int32
}

type GRIRUpdate struct {
	ID              uuid.UUID
	RowVersion      int32
	ClearedAmount   pgtype.Numeric
	RemainingAmount pgtype.Numeric
	Status          string
	UpdatedBy       uuid.UUID
}

type OpenItemUpdate struct {
	ID                        uuid.UUID
	RowVersion                int32
	RemainingAmount           pgtype.Numeric
	RemainingFunctionalAmount pgtype.Numeric
	Status                    string
	UpdatedBy                 uuid.UUID
}

type ClearingDocCreate struct {
	Params         gldb.CreateClearingDocumentParams
	JournalIndex   int
	FXJournalIndex int
}

// GRIRState is the GR/IR clearing record plus its linked credit open item.
type GRIRState struct {
	Clearing gldb.GlGrIrClearing
	OpenItem gldb.GlOpenItem
}

func clearingConflict() error {
	return httpx.Conflict("CLEARING_CONFLICT", "open item atau GR/IR berubah bersamaan; ulangi event")
}

// GetGRIRClearingState reads the GR/IR clearing and its open item by goods receipt ref.
func (r *JournalRepository) GetGRIRClearingState(
	ctx context.Context,
	scope []uuid.UUID,
	orgID uuid.UUID,
	grRef string,
) (GRIRState, bool, error) {
	var state GRIRState
	var found bool
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		clearing, err := q.GetGRIRClearingByRef(ctx, gldb.GetGRIRClearingByRefParams{
			OrganizationID:  orgID,
			GoodsReceiptRef: grRef,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		item, err := q.GetOpenItemByModuleRef(ctx, gldb.GetOpenItemByModuleRefParams{
			OrganizationID:    orgID,
			SourceModule:      "GRIR",
			Side:              "Credit",
			SourceDocumentRef: grRef,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		state = GRIRState{Clearing: clearing, OpenItem: item}
		found = true
		return nil
	})
	return state, found, err
}

// GetOpenItemForClearing reads an open item by source document ref or UUID.
func (r *JournalRepository) GetOpenItemForClearing(
	ctx context.Context,
	scope []uuid.UUID,
	orgID uuid.UUID,
	module, ref, side string,
) (gldb.GlOpenItem, bool, error) {
	var item gldb.GlOpenItem
	var found bool
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		row, err := q.GetOpenItemByModuleRef(ctx, gldb.GetOpenItemByModuleRefParams{
			OrganizationID:    orgID,
			SourceModule:      module,
			Side:              side,
			SourceDocumentRef: ref,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return nil
		}
		if err != nil {
			return err
		}
		item = row
		found = true
		return nil
	})
	return item, found, err
}

func validatePlanLines(entry gldb.CreateJournalEntryParams, lines []gldb.CreateJournalLineParams) error {
	if len(lines) < 2 {
		return httpx.Unprocessable("GL_JOURNAL_UNBALANCED", "jurnal membutuhkan minimal 2 baris",
			httpx.Detail{Field: "lines", Issue: "jumlah baris=" + fmt.Sprint(len(lines))})
	}
	totalDr := new(big.Rat)
	totalCr := new(big.Rat)
	totalFDr := new(big.Rat)
	totalFCr := new(big.Rat)
	for _, l := range lines {
		if l.AccountID == uuid.Nil {
			return httpx.BadRequest("accountId baris jurnal wajib diisi")
		}
		dr := platform.NumericToRat(l.DebitAmount)
		cr := platform.NumericToRat(l.CreditAmount)
		fn := platform.NumericToRat(l.FunctionalAmount)
		if dr.Sign() < 0 || cr.Sign() < 0 || fn.Sign() < 0 {
			return httpx.Unprocessable("GL_JOURNAL_UNBALANCED", "nominal jurnal tidak boleh negatif",
				httpx.Detail{Field: "lines", Issue: "baris=" + fmt.Sprint(l.LineNo)})
		}
		if dr.Sign() > 0 && cr.Sign() > 0 {
			return httpx.Unprocessable("GL_JOURNAL_UNBALANCED", "satu baris tidak boleh berisi debit dan kredit",
				httpx.Detail{Field: "lines", Issue: "baris=" + fmt.Sprint(l.LineNo)})
		}
		totalDr.Add(totalDr, dr)
		totalCr.Add(totalCr, cr)
		if dr.Sign() > 0 {
			totalFDr.Add(totalFDr, fn)
		}
		if cr.Sign() > 0 {
			totalFCr.Add(totalFCr, fn)
		}
	}
	if totalDr.Sign() <= 0 || totalDr.Cmp(totalCr) != 0 {
		return httpx.Unprocessable("GL_JOURNAL_UNBALANCED", "total debit tidak sama dengan total kredit",
			httpx.Detail{Field: "lines", Issue: "debit=" + totalDr.FloatString(4) + ", credit=" + totalCr.FloatString(4)})
	}
	if totalFDr.Cmp(totalFCr) != 0 {
		return httpx.Unprocessable("GL_JOURNAL_UNBALANCED", "total functional debit tidak sama dengan total functional kredit",
			httpx.Detail{Field: "lines", Issue: "functionalDebit=" + totalFDr.FloatString(4) + ", functionalCredit=" + totalFCr.FloatString(4)})
	}
	if entry.JournalNo == "" {
		return httpx.BadRequest("journalNo wajib diisi")
	}
	return nil
}

// ConsumeAndPostPlan executes a multi-journal/open-item clearing plan idempotently in one tx.
func (r *JournalRepository) ConsumeAndPostPlan(ctx context.Context, scope []uuid.UUID, plan PostPlan) (bool, error) {
	if len(plan.Journals) == 0 {
		return false, httpx.BadRequest("rencana posting jurnal kosong")
	}
	var applied bool
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := gldb.New(tx)
		for _, j := range plan.Journals {
			if err := checkFiscalPeriodOpen(ctx, q, j.Entry.OrganizationID, j.Entry.FiscalPeriodID); err != nil {
				return err
			}
			if err := validatePlanLines(j.Entry, j.Lines); err != nil {
				return err
			}
		}
		n, err := q.MarkEventProcessed(ctx, plan.Mark)
		if err != nil || n == 0 {
			return err
		}
		rules, err := loadSplitRules(ctx, q, plan.Journals[0].Entry.OrganizationID)
		if err != nil {
			return err
		}
		journalIDs := make([]uuid.UUID, len(plan.Journals))
		for i, j := range plan.Journals {
			lines, err := splitLines(j.Lines, rules)
			if err != nil {
				return err
			}
			if err := validatePlanLines(j.Entry, lines); err != nil {
				return err
			}
			row, err := q.CreateJournalEntry(ctx, j.Entry)
			if err != nil {
				return err
			}
			journalIDs[i] = row.ID
			listLines := make([]gldb.ListJournalLinesRow, 0, len(lines))
			for _, l := range lines {
				l.JournalEntryID = row.ID
				l.PostingDate = row.PostingDate
				if err := q.CreateJournalLine(ctx, l); err != nil {
					return err
				}
				listLines = append(listLines, gldb.ListJournalLinesRow{
					LineNo:           l.LineNo,
					AccountID:        l.AccountID,
					DebitAmount:      l.DebitAmount,
					CreditAmount:     l.CreditAmount,
					FunctionalAmount: l.FunctionalAmount,
					ProfitCenterID:   l.ProfitCenterID,
					Description:      l.Description,
				})
			}
			if _, err := q.PostJournalEntry(ctx, gldb.PostJournalEntryParams{
				ID:          row.ID,
				PostingDate: row.PostingDate,
				RowVersion:  row.RowVersion,
				UpdatedBy:   &j.Entry.CreatedBy,
			}); err != nil {
				return err
			}
			fullEntry := gldb.GlJournalEntry{
				ID:                      row.ID,
				OrganizationID:          j.Entry.OrganizationID,
				JournalNo:               j.Entry.JournalNo,
				FinancialOrganizationID: j.Entry.FinancialOrganizationID,
				LedgerID:                j.Entry.LedgerID,
				FiscalPeriodID:          j.Entry.FiscalPeriodID,
				PostingDate:             row.PostingDate,
				CurrencyCode:            j.Entry.CurrencyCode,
				ExchangeRate:            j.Entry.ExchangeRate,
				CorrelationID:           j.Entry.CorrelationID,
			}
			if err := upsertBalancesAndEmitOutbox(ctx, q, fullEntry, listLines, j.Entry.CreatedBy, j.SourceEventType, j.SourceDocRef); err != nil {
				return err
			}
		}
		journalRef := func(idx int) (*uuid.UUID, error) {
			if idx < 0 {
				return nil, nil
			}
			if idx >= len(journalIDs) {
				return nil, fmt.Errorf("invalid journal index %d", idx)
			}
			id := journalIDs[idx]
			return &id, nil
		}
		for _, g := range plan.GRIRCreates {
			id, err := journalRef(g.JournalIndex)
			if err != nil {
				return err
			}
			g.Params.JournalEntryID = id
			if _, err := q.CreateGRIRClearing(ctx, g.Params); err != nil {
				return err
			}
		}
		for _, o := range plan.OpenItemCreates {
			id, err := journalRef(o.JournalIndex)
			if err != nil {
				return err
			}
			o.Params.JournalEntryID = id
			if o.LineNo > 0 {
				lineNo := o.LineNo
				o.Params.LineNo = &lineNo
			}
			if _, err := q.CreateOpenItem(ctx, o.Params); err != nil {
				return err
			}
		}
		for _, u := range plan.GRIRUpdates {
			updatedBy := u.UpdatedBy
			rows, err := q.UpdateGRIRClearingAmounts(ctx, gldb.UpdateGRIRClearingAmountsParams{
				ID:              u.ID,
				ClearedAmount:   u.ClearedAmount,
				RemainingAmount: u.RemainingAmount,
				Status:          u.Status,
				UpdatedBy:       &updatedBy,
				RowVersion:      u.RowVersion,
			})
			if err != nil {
				return err
			}
			if rows == 0 {
				return clearingConflict()
			}
		}
		for _, u := range plan.OpenItemUpdates {
			updatedBy := u.UpdatedBy
			rows, err := q.UpdateOpenItemAfterClearing(ctx, gldb.UpdateOpenItemAfterClearingParams{
				ID:                        u.ID,
				RemainingAmount:           u.RemainingAmount,
				RemainingFunctionalAmount: u.RemainingFunctionalAmount,
				Status:                    u.Status,
				UpdatedBy:                 &updatedBy,
				RowVersion:                u.RowVersion,
			})
			if err != nil {
				return err
			}
			if rows == 0 {
				return clearingConflict()
			}
		}
		for _, c := range plan.ClearingDocs {
			journalID, err := journalRef(c.JournalIndex)
			if err != nil {
				return err
			}
			fxID, err := journalRef(c.FXJournalIndex)
			if err != nil {
				return err
			}
			c.Params.JournalEntryID = journalID
			c.Params.FxJournalEntryID = fxID
			if _, err := q.CreateClearingDocument(ctx, c.Params); err != nil {
				return err
			}
		}
		applied = true
		return nil
	})
	return applied, err
}
