package httpapi

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

func (s *Server) exportDisbursement(w http.ResponseWriter, r *http.Request) {
	scope, ok := httpx.RequireRead(w, r, "treasury:read")
	if !ok {
		return
	}

	format := strings.ToUpper(httpx.DefaultString(r.URL.Query().Get("format"), "BIFAST"))
	switch format {
	case "BIFAST", "LLG", "SKN":
	case "ISO20022", "PAIN001":
		payments, _, err := s.repo.ListWithCount(r.Context(), scope, treasurydb.ListPaymentsParams{
			Limit:  1000,
			Offset: 0,
		})
		if err != nil {
			httpx.WriteError(w, r, httpx.MapDBError(err, ""))
			return
		}
		xmlBytes, err := RenderPain001(payments)
		if err != nil {
			httpx.WriteError(w, r, httpx.Internal("gagal merender pain.001"))
			return
		}
		w.Header().Set("Content-Type", "application/xml; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="disbursement-pain001.xml"`)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(xmlBytes)
		return
	default:
		httpx.WriteError(w, r, httpx.BadRequest("format harus BIFAST, LLG, SKN, ISO20022, atau PAIN001"))
		return
	}

	payments, _, err := s.repo.ListWithCount(r.Context(), scope, treasurydb.ListPaymentsParams{
		Limit:  1000,
		Offset: 0,
	})
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}

	var rows [][]string
	for _, p := range payments {
		if !strings.EqualFold(p.PaymentType, "Outgoing") {
			continue
		}
		extRef := ""
		if p.ExternalRef != nil {
			extRef = *p.ExternalRef
		}
		rows = append(rows, []string{
			format,
			p.PaymentNo,
			platform.FormatDate(p.PaymentDate),
			p.BankAccountID.String(),
			platform.FormatNumeric(p.Amount, 4),
			p.Status,
			extRef,
		})
	}

	filename := fmt.Sprintf("disbursement-%s.csv", strings.ToLower(format))
	_ = httpx.WriteCSV(w, filename, []string{"transfer_channel", "payment_no", "payment_date", "bank_account_id", "amount", "status", "external_ref"}, rows)
}
