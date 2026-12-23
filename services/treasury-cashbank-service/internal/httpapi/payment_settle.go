package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

func requireTreasuryApprove(r *http.Request) error {
	if err := httpx.RequirePermission(r, "treasury.approve"); err != nil {
		if httpx.RequirePermission(r, "treasury:approve") == nil {
			return nil
		}
		return err
	}
	return nil
}

func (s *Server) settlePayment(w http.ResponseWriter, r *http.Request) {
	if err := requireTreasuryApprove(r); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	scope, err := httpx.RequireScope(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	actor, err := httpx.RequireUser(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	id, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	ver, err := httpx.IfMatch(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	p, allocs, err := s.repo.GetWithAllocations(r.Context(), scope, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.NotFound("pembayaran tidak ditemukan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	if p.CreatedBy != uuid.Nil && p.CreatedBy == actor && !httpx.HasRole(r.Context(), "SYSTEM_ADMIN") {
		httpx.WriteError(w, r, httpx.Forbidden("maker-checker separation of duties: creator cannot settle own payment"))
		return
	}
	if p.Status != "Draft" || p.RowVersion != ver {
		httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "pembayaran bukan Draft atau row_version sudah berubah"))
		return
	}
	invType := "AP"
	if strings.EqualFold(p.PaymentType, "Incoming") {
		invType = "AR"
	}
	amtStr := platform.FormatNumeric(p.Amount, 4)
	allocPayloads := make([]map[string]any, 0, len(allocs))
	for _, a := range allocs {
		allocPayloads = append(allocPayloads, map[string]any{
			"id":                a.ID,
			"invoiceId":         a.TargetDocumentRef,
			"targetDocumentRef": a.TargetDocumentRef,
			"invoiceType":       invType,
			"allocatedAmount":   platform.FormatNumeric(a.AllocatedAmount, 4),
			"discountAmount":    platform.FormatNumeric(a.DiscountAmount, 4),
		})
	}
	if len(allocPayloads) == 0 && p.ExternalRef != nil && strings.TrimSpace(*p.ExternalRef) != "" {
		ref := strings.TrimSpace(*p.ExternalRef)
		allocPayloads = append(allocPayloads, map[string]any{
			"invoiceId":         ref,
			"targetDocumentRef": ref,
			"invoiceType":       invType,
			"allocatedAmount":   amtStr,
			"discountAmount":    "0.0000",
		})
	}
	payloadMap := map[string]any{
		"paymentId":     p.ID,
		"paymentNo":     p.PaymentNo,
		"paymentType":   p.PaymentType,
		"bankAccountId": p.BankAccountID,
		"partyId":       p.PartyID,
		"amount":        amtStr,
		"exchangeRate":  platform.FormatNumeric(p.ExchangeRate, 8),
		"paymentDate":   platform.FormatDate(p.PaymentDate),
		"externalRef":   p.ExternalRef,
		"allocations":   allocPayloads,
	}
	if bank, berr := s.repo.GetBankAccount(r.Context(), scope, p.BankAccountID); berr == nil {
		if bank.CurrencyCode != "" {
			payloadMap["currencyCode"] = bank.CurrencyCode
		}
		if bank.GlAccountID != uuid.Nil {
			payloadMap["glAccountId"] = bank.GlAccountID
		}
	}
	payload, _ := json.Marshal(payloadMap)
	corr := httpx.CorrelationUUID(r)
	evTreasury := treasurydb.InsertOutboxParams{
		AggregateType:  "payment",
		AggregateID:    p.ID,
		EventType:      "treasury.payment.settled",
		Payload:        payload,
		OrganizationID: p.OrganizationID,
		CorrelationID:  corr,
	}
	evCashbank := treasurydb.InsertOutboxParams{
		AggregateType:  "payment",
		AggregateID:    p.ID,
		EventType:      "cashbank.payment.settled",
		Payload:        payload,
		OrganizationID: p.OrganizationID,
		CorrelationID:  corr,
	}
	newVer, err := s.repo.SettleAndEmit(r.Context(), scope, treasurydb.SettlePaymentParams{
		ID:         id,
		RowVersion: ver,
		UpdatedBy:  &actor,
	}, evTreasury, evCashbank)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httpx.WriteError(w, r, httpx.Conflict("VERSION_CONFLICT", "pembayaran berubah secara bersamaan"))
			return
		}
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	httpx.WriteIDResponse(w, http.StatusOK, newVer, map[string]any{
		"id":         p.ID,
		"paymentNo":  p.PaymentNo,
		"status":     "Settled",
		"rowVersion": newVer,
	})
}
