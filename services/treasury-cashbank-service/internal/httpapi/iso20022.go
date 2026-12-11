package httpapi

import (
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
	"github.com/sinergiinvestasiproperti/erp/services/treasury-cashbank-service/internal/treasurydb"
)

type camt053Doc struct {
	Statements []camt053Stmt `xml:"BkToCstmrStmt>Stmt"`
}

type camt053Stmt struct {
	Entries []camt053Ntry `xml:"Ntry"`
}

type camt053Ntry struct {
	Amt          string            `xml:"Amt"`
	CdtDbtInd    string            `xml:"CdtDbtInd"`
	BookgDt      camt053Dt         `xml:"BookgDt"`
	ValDt        camt053Dt         `xml:"ValDt"`
	AcctSvcrRef  string            `xml:"AcctSvcrRef"`
	NtryRef      string            `xml:"NtryRef"`
	AddtlNtryInf string            `xml:"AddtlNtryInf"`
	Details      []camt053TxDtl    `xml:"NtryDtls>TxDtls"`
}

type camt053Dt struct {
	Dt   string `xml:"Dt"`
	DtTm string `xml:"DtTm"`
}

type camt053TxDtl struct {
	EndToEndID string `xml:"Refs>EndToEndId"`
	RemitInfo  string `xml:"RmtInf>Ustrd"`
}

// ParseCamt053 parses ISO 20022 camt.053 bank statement XML without float64.
func ParseCamt053(raw []byte) ([]parsedStatementLine, error) {
	var doc camt053Doc
	if err := xml.Unmarshal(raw, &doc); err != nil {
		return nil, fmt.Errorf("invalid camt.053 XML: %w", err)
	}
	var out []parsedStatementLine
	for _, st := range doc.Statements {
		for _, n := range st.Entries {
			amtStr, err := normalizeBankDecimal(n.Amt)
			if err != nil {
				return nil, fmt.Errorf("invalid camt.053 amount %q: %w", n.Amt, err)
			}
			amtNum, err := platform.ParseNumeric(amtStr)
			if err != nil {
				return nil, err
			}
			if strings.EqualFold(strings.TrimSpace(n.CdtDbtInd), "DBIT") {
				rat := platform.NumericToRat(amtNum)
				amtNum, _ = platform.RatToNumeric(new(big.Rat).Neg(rat), 4)
				amtStr = platform.FormatNumeric(amtNum, 4)
			}
			dtRaw := httpx.FirstNonEmpty(n.BookgDt.Dt, n.ValDt.Dt, n.BookgDt.DtTm, n.ValDt.DtTm)
			if len(dtRaw) >= 10 {
				dtRaw = dtRaw[:10]
			}
			stmtDate, err := parseFlexBankDate(dtRaw)
			if err != nil {
				return nil, fmt.Errorf("invalid camt.053 booking date %q: %w", dtRaw, err)
			}
			ref := strings.TrimSpace(httpx.FirstNonEmpty(n.NtryRef, n.AcctSvcrRef))
			desc := strings.TrimSpace(n.AddtlNtryInf)
			if len(n.Details) > 0 {
				if ref == "" {
					ref = strings.TrimSpace(n.Details[0].EndToEndID)
				}
				if desc == "" {
					desc = strings.TrimSpace(n.Details[0].RemitInfo)
				}
			}
			out = append(out, parsedStatementLine{
				StatementDate: stmtDate,
				Amount:        amtNum,
				AmountStr:     amtStr,
				ExternalRef:   ref,
				Description:   desc,
			})
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("no Ntry statement lines found in camt.053 XML")
	}
	return out, nil
}

type pain001Document struct {
	XMLName xml.Name        `xml:"Document"`
	Xmlns   string          `xml:"xmlns,attr"`
	Initn   pain001Initn    `xml:"CstmrCdtTrfInitn"`
}

type pain001Initn struct {
	GrpHdr pain001GrpHdr `xml:"GrpHdr"`
	PmtInf pain001PmtInf `xml:"PmtInf"`
}

type pain001GrpHdr struct {
	MsgID    string `xml:"MsgId"`
	CreDtTm  string `xml:"CreDtTm"`
	NbOfTxs  int    `xml:"NbOfTxs"`
	CtrlSum  string `xml:"CtrlSum"`
}

type pain001PmtInf struct {
	PmtInfID string          `xml:"PmtInfId"`
	PmtMtd   string          `xml:"PmtMtd"`
	NbOfTxs  int             `xml:"NbOfTxs"`
	CtrlSum  string          `xml:"CtrlSum"`
	TxInfos  []pain001CdtTrf `xml:"CdtTrfTxInf"`
}

type pain001CdtTrf struct {
	EndToEndID string        `xml:"PmtId>EndToEndId"`
	InstdAmt   pain001Amt    `xml:"Amt>InstdAmt"`
	RemitInfo  string        `xml:"RmtInf>Ustrd,omitempty"`
}

type pain001Amt struct {
	Ccy   string `xml:"Ccy,attr"`
	Value string `xml:",chardata"`
}

// RenderPain001 encodes outgoing payments into ISO 20022 pain.001.001.03 XML with exact *big.Rat CtrlSum.
func RenderPain001(payments []treasurydb.ListPaymentsRow) ([]byte, error) {
	totalRat := new(big.Rat)
	txs := make([]pain001CdtTrf, 0, len(payments))
	for _, p := range payments {
		if !strings.EqualFold(p.PaymentType, "Outgoing") {
			continue
		}
		if r := platform.NumericToRat(p.Amount); r != nil {
			totalRat.Add(totalRat, r)
		}
		ref := p.PaymentNo
		if p.ExternalRef != nil && strings.TrimSpace(*p.ExternalRef) != "" {
			ref = strings.TrimSpace(*p.ExternalRef)
		}
		txs = append(txs, pain001CdtTrf{
			EndToEndID: p.PaymentNo,
			InstdAmt: pain001Amt{
				Ccy:   "IDR",
				Value: platform.FormatNumeric(p.Amount, 2),
			},
			RemitInfo: fmt.Sprintf("Status:%s Ref:%s", p.Status, ref),
		})
	}
	ctrlNum, _ := platform.RatToNumeric(totalRat, 2)
	ctrlSum := platform.FormatNumeric(ctrlNum, 2)
	now := time.Now().UTC().Format(time.RFC3339)
	doc := pain001Document{
		Xmlns: "urn:iso:std:iso:20022:tech:xsd:pain.001.001.03",
		Initn: pain001Initn{
			GrpHdr: pain001GrpHdr{
				MsgID:   "ERP-" + time.Now().UTC().Format("20060102150405"),
				CreDtTm: now,
				NbOfTxs: len(txs),
				CtrlSum: ctrlSum,
			},
			PmtInf: pain001PmtInf{
				PmtInfID: "PMT-BATCH-1",
				PmtMtd:   "TRF",
				NbOfTxs:  len(txs),
				CtrlSum:  ctrlSum,
				TxInfos:  txs,
			},
		},
	}
	body, err := xml.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append([]byte(xml.Header), body...), nil
}

func (s *Server) importBankStatementCamt053(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "treasury:write")
	if !ok {
		return
	}
	bankID, err := httpx.ParseUUIDParam("id", r.PathValue("id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	rawBody, err := io.ReadAll(io.LimitReader(r.Body, 2<<20))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("gagal membaca body camt.053"))
		return
	}
	trimmed := strings.TrimSpace(string(rawBody))
	if strings.Contains(strings.ToLower(r.Header.Get("Content-Type")), "xml") || strings.HasPrefix(trimmed, "<") {
		wrapped, _ := json.Marshal(struct {
			Content string `json:"content"`
		}{Content: trimmed})
		rawBody = wrapped
	}
	r.Body = io.NopCloser(strings.NewReader(string(rawBody)))

	var req struct {
		Content string `json:"content"`
	}
	key, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	content := req.Content
	if strings.TrimSpace(content) == "" {
		httpx.WriteError(w, r, httpx.BadRequest("content XML camt.053 wajib diisi"))
		return
	}

	acct, err := s.repo.GetBankAccount(r.Context(), scope, bankID)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	parsed, err := ParseCamt053([]byte(content))
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
		return
	}
	orgID := acct.OrganizationID
	if orgID == uuid.Nil {
		orgID = scope[0]
	}
	params := make([]treasurydb.CreateBankStatementLineParams, 0, len(parsed))
	for _, p := range parsed {
		var extRef *string
		if p.ExternalRef != "" {
			v := p.ExternalRef
			extRef = &v
		}
		params = append(params, treasurydb.CreateBankStatementLineParams{
			OrganizationID: orgID,
			BankAccountID:  bankID,
			StatementDate:  p.StatementDate,
			ExternalRef:    extRef,
			Description:    p.Description,
			Amount:         p.Amount,
			CreatedBy:      actor,
		})
	}
	ids, ver, err := s.repo.CreateStatementLinesBatch(r.Context(), scope, params)
	if err != nil {
		httpx.WriteError(w, r, httpx.MapDBError(err, ""))
		return
	}
	idStrs := make([]string, 0, len(ids))
	for _, id := range ids {
		idStrs = append(idStrs, id.String())
	}
	httpx.SaveIDResponse(w, s.idem, scope, key, reqHash, http.StatusCreated, ver, map[string]any{
		"bankAccountId": bankID.String(),
		"format":        "camt.053",
		"importedCount": len(params),
		"ids":           idStrs,
	})
}
