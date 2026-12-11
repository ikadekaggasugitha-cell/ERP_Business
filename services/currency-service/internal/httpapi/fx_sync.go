package httpapi

import (
	"bytes"
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/currency-service/internal/currencydb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

type fxSyncReq struct {
	BaseCurrency  string            `json:"baseCurrency"`
	RateTypeCode  string            `json:"rateTypeCode,omitempty"`
	EffectiveDate string            `json:"effectiveDate,omitempty"`
	FeedURL       string            `json:"feedUrl,omitempty"`
	Rates         map[string]string `json:"rates,omitempty"`
}

type ecbCube struct {
	Time     string    `xml:"time,attr"`
	Currency string    `xml:"currency,attr"`
	Rate     string    `xml:"rate,attr"`
	Cubes    []ecbCube `xml:"Cube"`
}

type ecbEnvelope struct {
	Cubes []ecbCube `xml:"Cube"`
}

func validateFeedURL(raw string) error {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return errors.New("feedUrl harus berupa URL http/https yang valid")
	}
	host := strings.ToLower(u.Hostname())
	if host == "169.254.169.254" || host == "metadata.google.internal" {
		return errors.New("feedUrl host tidak diizinkan")
	}
	return nil
}

func parseFXFeedBody(body []byte, fallbackBase, fallbackDate string) (baseCurr, effectiveDate string, rates map[string]string, err error) {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 {
		return "", "", nil, errors.New("FX feed response kosong")
	}
	baseCurr = strings.ToUpper(strings.TrimSpace(fallbackBase))
	effectiveDate = strings.TrimSpace(fallbackDate)
	rates = make(map[string]string)

	if trimmed[0] == '<' {
		var env ecbEnvelope
		if err := xml.Unmarshal(trimmed, &env); err != nil {
			return "", "", nil, err
		}
		if baseCurr == "" {
			baseCurr = "EUR"
		}
		var walk func(cubes []ecbCube)
		walk = func(cubes []ecbCube) {
			for _, c := range cubes {
				if c.Time != "" && effectiveDate == "" {
					effectiveDate = strings.TrimSpace(c.Time)
				}
				if c.Currency != "" && c.Rate != "" {
					rates[strings.ToUpper(strings.TrimSpace(c.Currency))] = strings.TrimSpace(c.Rate)
				}
				if len(c.Cubes) > 0 {
					walk(c.Cubes)
				}
			}
		}
		walk(env.Cubes)
		if len(rates) == 0 {
			return "", "", nil, errors.New("tidak ada kurs ditemukan pada XML feed")
		}
		return baseCurr, effectiveDate, rates, nil
	}

	var rawFeed struct {
		Base          string                     `json:"base"`
		BaseCurrency  string                     `json:"baseCurrency"`
		Date          string                     `json:"date"`
		EffectiveDate string                     `json:"effectiveDate"`
		Rates         map[string]json.RawMessage `json:"rates"`
	}
	if err := json.Unmarshal(trimmed, &rawFeed); err != nil {
		return "", "", nil, err
	}
	if b := httpx.FirstNonEmpty(rawFeed.BaseCurrency, rawFeed.Base); b != "" {
		baseCurr = strings.ToUpper(strings.TrimSpace(b))
	}
	if d := httpx.FirstNonEmpty(rawFeed.EffectiveDate, rawFeed.Date); d != "" {
		effectiveDate = strings.TrimSpace(d)
	}
	for k, v := range rawFeed.Rates {
		s := strings.Trim(strings.TrimSpace(string(v)), `"`)
		if s != "" {
			rates[strings.ToUpper(strings.TrimSpace(k))] = s
		}
	}
	if len(rates) == 0 {
		return "", "", nil, errors.New("tidak ada kurs ditemukan pada JSON feed")
	}
	return baseCurr, effectiveDate, rates, nil
}

func (s *Server) syncExchangeRates(w http.ResponseWriter, r *http.Request) {
	scope, actor, ok := httpx.RequireWrite(w, r, "currency:write")
	if !ok {
		return
	}
	var req fxSyncReq
	idemKey, reqHash, release, done := httpx.BeginIdempotent(w, r, s.idem, scope, &req)
	if done {
		return
	}
	defer release()

	baseCurr := strings.ToUpper(strings.TrimSpace(req.BaseCurrency))
	rateTypeCode := strings.ToUpper(httpx.DefaultString(req.RateTypeCode, "SPOT"))
	effDateStr := strings.TrimSpace(req.EffectiveDate)
	source := "payload"
	rates := req.Rates

	if len(rates) == 0 {
		feedURL := strings.TrimSpace(os.Getenv("FX_FEED_URL"))
		if feedURL == "" {
			feedURL = strings.TrimSpace(req.FeedURL)
		}
		if feedURL == "" {
			httpx.WriteError(w, r, httpx.BadRequest("rates atau FX_FEED_URL wajib disediakan"))
			return
		}
		if err := validateFeedURL(feedURL); err != nil {
			httpx.WriteError(w, r, httpx.BadRequest(err.Error()))
			return
		}
		client := &http.Client{Timeout: 10 * time.Second, Transport: http.DefaultTransport}
		httpReq, err := http.NewRequestWithContext(r.Context(), http.MethodGet, feedURL, nil)
		if err != nil {
			httpx.WriteError(w, r, httpx.BadRequest("invalid FX feed URL"))
			return
		}
		resp, err := client.Do(httpReq)
		if err != nil {
			httpx.WriteError(w, r, httpx.Unprocessable("FX_FEED_UNAVAILABLE", "gagal mengambil feed kurs FX"))
			return
		}
		body, readErr := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
		_ = resp.Body.Close()
		if readErr != nil || resp.StatusCode >= 400 {
			httpx.WriteError(w, r, httpx.Unprocessable("FX_FEED_ERROR", "FX feed mengembalikan respons error"))
			return
		}
		parsedBase, parsedDate, parsedRates, perr := parseFXFeedBody(body, baseCurr, effDateStr)
		if perr != nil {
			httpx.WriteError(w, r, httpx.BadRequest("format FX feed tidak valid: "+perr.Error()))
			return
		}
		baseCurr = parsedBase
		effDateStr = parsedDate
		rates = parsedRates
		source = "feed"
	}

	if len(baseCurr) != 3 {
		httpx.WriteError(w, r, httpx.BadRequest("baseCurrency harus 3 huruf ISO 4217"))
		return
	}
	if effDateStr == "" {
		effDateStr = time.Now().UTC().Format("2006-01-02")
	}
	validFrom, err := platform.ParseDate(effDateStr)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("effectiveDate harus YYYY-MM-DD"))
		return
	}
	rt, err := s.repo.GetExchangeRateTypeByCode(r.Context(), scope, rateTypeCode)
	if err != nil {
		httpx.WriteError(w, r, httpx.BadRequest("rateTypeCode tidak ditemukan: "+rateTypeCode))
		return
	}

	codes := make([]string, 0, len(rates))
	for k := range rates {
		codes = append(codes, k)
	}
	sort.Strings(codes)

	corrID := httpx.CorrelationUUID(r)
	synced := 0
	skipped := 0
	for _, rawTarget := range codes {
		target := strings.ToUpper(strings.TrimSpace(rawTarget))
		if len(target) != 3 || target == baseCurr {
			skipped++
			continue
		}
		numRate, err := platform.ParseNumeric(strings.TrimSpace(rates[rawTarget]))
		if err != nil {
			skipped++
			continue
		}
		rat := platform.NumericToRat(numRate)
		if rat == nil || rat.Sign() <= 0 {
			skipped++
			continue
		}
		_, cerr := s.repo.CreateExchangeRate(r.Context(), scope, currencydb.CreateExchangeRateParams{
			OrganizationID: scope[0],
			FromCurrency:   baseCurr,
			ToCurrency:     target,
			RateTypeID:     rt.ID,
			Rate:           numRate,
			ValidFrom:      validFrom,
			CreatedBy:      actor,
		}, corrID)
		if cerr != nil {
			var apiErr *httpx.APIError
			if errors.As(cerr, &apiErr) && apiErr.Status == http.StatusConflict {
				skipped++
				continue
			}
			httpx.WriteError(w, r, cerr)
			return
		}
		synced++
	}

	httpx.SaveIDResponse(w, s.idem, scope, idemKey, reqHash, http.StatusOK, 0, map[string]any{
		"baseCurrency":  baseCurr,
		"rateTypeCode":  rateTypeCode,
		"effectiveDate": effDateStr,
		"source":        source,
		"synced":        synced,
		"skipped":       skipped,
		"correlationId": func() uuid.UUID { return corrID }(),
	})
}
