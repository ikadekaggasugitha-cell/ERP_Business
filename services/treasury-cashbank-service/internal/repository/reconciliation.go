package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"math/big"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

type ReconcileMatch struct {
	StatementLineID uuid.UUID `json:"statementLineId"`
	PaymentID       uuid.UUID `json:"paymentId"`
	PaymentNo       string    `json:"paymentNo"`
	Amount          string    `json:"amount"`
}

// ReconcileBankAccountAndEmit auto-matches unreconciled statement lines against
// Settled payments on the same bank account and emits treasury.payment.reconciled.
func (r *PaymentRepository) ReconcileBankAccountAndEmit(
	ctx context.Context, scope []uuid.UUID,
	bankAccountID, actorID, correlationID uuid.UUID,
) ([]ReconcileMatch, error) {
	var matches []ReconcileMatch
	err := r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		acct, err := q.GetBankAccount(ctx, bankAccountID)
		if err != nil {
			return err
		}
		lines, err := q.ListUnreconciledStatementLines(ctx, bankAccountID)
		if err != nil {
			return err
		}
		payments, err := q.ListSettledPaymentsForBank(ctx, bankAccountID)
		if err != nil {
			return err
		}
		pairs := MatchStatementLines(lines, payments)
		for _, pair := range pairs {
			n, err := q.MarkStatementLineReconciled(ctx, treasurydb.MarkStatementLineReconciledParams{
				ID:               pair.line.ID,
				RowVersion:       pair.line.RowVersion,
				MatchedPaymentID: &pair.payment.ID,
				UpdatedBy:        &actorID,
			})
			if err != nil {
				return err
			}
			if n != 1 {
				return fmt.Errorf("stale statement line %s", pair.line.ID)
			}
			if _, err := q.ReconcilePayment(ctx, treasurydb.ReconcilePaymentParams{
				ID:         pair.payment.ID,
				RowVersion: pair.payment.RowVersion,
				UpdatedBy:  &actorID,
			}); err != nil {
				return err
			}
			amtStr := platform.FormatNumeric(pair.payment.Amount, 4)
			payload, _ := json.Marshal(map[string]any{
				"paymentId":       pair.payment.ID,
				"paymentNo":       pair.payment.PaymentNo,
				"bankAccountId":   acct.ID,
				"statementLineId": pair.line.ID,
				"amount":          amtStr,
				"statementDate":   platform.FormatDate(pair.line.StatementDate),
			})
			if err := q.InsertOutbox(ctx, treasurydb.InsertOutboxParams{
				AggregateType:  "payment",
				AggregateID:    pair.payment.ID,
				EventType:      "treasury.payment.reconciled",
				Payload:        payload,
				OrganizationID: acct.OrganizationID,
				CorrelationID:  correlationID,
			}); err != nil {
				return err
			}
			matches = append(matches, ReconcileMatch{
				StatementLineID: pair.line.ID,
				PaymentID:       pair.payment.ID,
				PaymentNo:       pair.payment.PaymentNo,
				Amount:          amtStr,
			})
		}
		return nil
	})
	return matches, err
}

// ManualReconcileAndEmit records a manual match or unmatch override between a bank
// statement line and a payment, emitting an audit outbox event in the same transaction.
func (r *PaymentRepository) ManualReconcileAndEmit(
	ctx context.Context, scope []uuid.UUID,
	bankAccountID, statementLineID, paymentID uuid.UUID,
	action, reason string, actorID, correlationID uuid.UUID,
) error {
	return r.db.WithOrgScope(ctx, scope, func(tx pgx.Tx) error {
		q := r.q.WithTx(tx)
		acct, err := q.GetBankAccount(ctx, bankAccountID)
		if err != nil {
			return err
		}
		evType := "treasury.payment.reconciled"
		if action == "unmatch" {
			evType = "treasury.payment.unreconciled"
		} else {
			lines, err := q.ListUnreconciledStatementLines(ctx, bankAccountID)
			if err != nil {
				return err
			}
			for _, l := range lines {
				if l.ID == statementLineID {
					if _, err := q.MarkStatementLineReconciled(ctx, treasurydb.MarkStatementLineReconciledParams{
						ID:               l.ID,
						RowVersion:       l.RowVersion,
						MatchedPaymentID: &paymentID,
						UpdatedBy:        &actorID,
					}); err != nil {
						return err
					}
					break
				}
			}
			payments, err := q.ListSettledPaymentsForBank(ctx, bankAccountID)
			if err != nil {
				return err
			}
			for _, p := range payments {
				if p.ID == paymentID {
					if _, err := q.ReconcilePayment(ctx, treasurydb.ReconcilePaymentParams{
						ID:         p.ID,
						RowVersion: p.RowVersion,
						UpdatedBy:  &actorID,
					}); err != nil {
						return err
					}
					break
				}
			}
		}
		payload, _ := json.Marshal(map[string]any{
			"mode":            "manual",
			"action":          action,
			"bankAccountId":   acct.ID,
			"statementLineId": statementLineID,
			"paymentId":       paymentID,
			"reason":          reason,
			"actorId":         actorID,
		})
		return q.InsertOutbox(ctx, treasurydb.InsertOutboxParams{
			AggregateType:  "payment",
			AggregateID:    paymentID,
			EventType:      evType,
			Payload:        payload,
			OrganizationID: acct.OrganizationID,
			CorrelationID:  correlationID,
		})
	})
}

type matchedPair struct {
	line    treasurydb.ListUnreconciledStatementLinesRow
	payment treasurydb.ListSettledPaymentsForBankRow
}

// MatchStatementLines pairs unreconciled bank statement lines with settled payments:
//   - Pass 1: exact ExternalRef match (PaymentNo or payment.ExternalRef) + exact magnitude
//   - Pass 2: unique 1-to-1 signed direction + exact magnitude (Outgoing < 0, Incoming > 0)
//   - Pass 3: positive-only bank exports ONLY when no negative statement lines exist AND
//     there is a unique 1-to-1 magnitude match (ambiguous duplicate amounts remain unmatched).
func MatchStatementLines(lines []treasurydb.ListUnreconciledStatementLinesRow, payments []treasurydb.ListSettledPaymentsForBankRow) []matchedPair {
	usedLines := make([]bool, len(lines))
	usedPay := make([]bool, len(payments))
	var out []matchedPair

	lineAbs := make([]*big.Rat, len(lines))
	lineRaw := make([]*big.Rat, len(lines))
	hasNegativeLine := false
	for i, l := range lines {
		if r := platform.NumericToRat(l.Amount); r != nil {
			lineRaw[i] = r
			lineAbs[i] = new(big.Rat).Abs(r)
			if r.Sign() < 0 {
				hasNegativeLine = true
			}
		}
	}
	payAbs := make([]*big.Rat, len(payments))
	for j, p := range payments {
		if r := platform.NumericToRat(p.Amount); r != nil {
			payAbs[j] = new(big.Rat).Abs(r)
		}
	}

	assign := func(i, j int) {
		usedLines[i] = true
		usedPay[j] = true
		out = append(out, matchedPair{line: lines[i], payment: payments[j]})
	}

	// Pass 1: ExternalRef matches PaymentNo or payment.ExternalRef AND exact magnitude
	// (respecting sign direction when statement lines carry explicit negative signs).
	for i, l := range lines {
		if lineAbs[i] == nil || l.ExternalRef == nil || *l.ExternalRef == "" {
			continue
		}
		for j, p := range payments {
			if usedPay[j] || payAbs[j] == nil || lineAbs[i].Cmp(payAbs[j]) != 0 {
				continue
			}
			if hasNegativeLine {
				s := lineRaw[i].Sign()
				if (p.PaymentType == "Outgoing" && s > 0) || (p.PaymentType == "Incoming" && s < 0) {
					continue
				}
			}
			if *l.ExternalRef == p.PaymentNo || (p.ExternalRef != nil && *l.ExternalRef == *p.ExternalRef) {
				assign(i, j)
				break
			}
		}
	}

	// Pass 2: Signed direction + exact magnitude, ONLY when unique 1-to-1 (no duplicate-amount ambiguity).
	for i := range lines {
		if usedLines[i] || lineAbs[i] == nil || lineRaw[i].Sign() == 0 {
			continue
		}
		s := lineRaw[i].Sign()
		wantType := "Incoming"
		if s < 0 {
			wantType = "Outgoing"
		}
		// Count matching unmatched lines with same direction + magnitude.
		lineCount := 0
		for k := range lines {
			if !usedLines[k] && lineAbs[k] != nil && lineRaw[k].Sign() == s && lineAbs[k].Cmp(lineAbs[i]) == 0 {
				lineCount++
			}
		}
		if lineCount != 1 {
			continue
		}
		// Count matching unmatched payments with same type + magnitude.
		matchJ := -1
		payCount := 0
		for j, p := range payments {
			if !usedPay[j] && payAbs[j] != nil && p.PaymentType == wantType && payAbs[j].Cmp(lineAbs[i]) == 0 {
				matchJ = j
				payCount++
			}
		}
		if payCount == 1 && matchJ >= 0 {
			assign(i, matchJ)
		}
	}

	// Pass 3: Positive-only bank exports ONLY when no negative line exists AND unique 1-to-1 magnitude match.
	if !hasNegativeLine {
		for i := range lines {
			if usedLines[i] || lineAbs[i] == nil {
				continue
			}
			lineCount := 0
			for k := range lines {
				if !usedLines[k] && lineAbs[k] != nil && lineAbs[k].Cmp(lineAbs[i]) == 0 {
					lineCount++
				}
			}
			if lineCount != 1 {
				continue
			}
			matchJ := -1
			payCount := 0
			for j := range payments {
				if !usedPay[j] && payAbs[j] != nil && payAbs[j].Cmp(lineAbs[i]) == 0 {
					matchJ = j
					payCount++
				}
			}
			if payCount == 1 && matchJ >= 0 {
				assign(i, matchJ)
			}
		}
	}

	return out
}
