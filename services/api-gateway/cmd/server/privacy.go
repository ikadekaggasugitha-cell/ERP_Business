package main

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
)

type publicDeletionReq struct {
	Email  string `json:"email"`
	Reason string `json:"reason,omitempty"`
}

func handlePublicDeletionRequest(brokers []string) http.HandlerFunc {
	var pub *eventbus.Publisher
	if len(brokers) > 0 {
		pub = eventbus.NewPublisher(brokers)
	}
	return func(w http.ResponseWriter, r *http.Request) {
		corrID := strings.TrimSpace(r.Header.Get("X-Correlation-Id"))
		if corrID == "" {
			corrID = uuid.NewString()
		}
		r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
		var req publicDeletionReq
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeErr(w, http.StatusBadRequest, "INVALID_REQUEST", "Payload permintaan tidak valid", corrID)
			return
		}
		email := strings.ToLower(strings.TrimSpace(req.Email))
		addr, err := mail.ParseAddress(email)
		if err != nil || addr.Address != email || !strings.Contains(email, ".") {
			writeErr(w, http.StatusBadRequest, "INVALID_EMAIL", "Alamat email tidak valid", corrID)
			return
		}
		reason := strings.TrimSpace(req.Reason)
		if len(reason) > 1000 {
			reason = reason[:1000]
		}

		reqID := uuid.New()
		ticket := "DSR-" + strings.ToUpper(reqID.String()[:8])
		acceptedAt := time.Now().UTC()

		log.Printf("[privacy-dsr] ticket=%s email=%s correlationId=%s", ticket, email, corrID)

		if pub != nil {
			data, _ := json.Marshal(map[string]any{
				"ticket":     ticket,
				"email":      email,
				"reason":     reason,
				"acceptedAt": acceptedAt,
			})
			env := eventbus.Envelope{
				EventID:        reqID.String(),
				EventType:      "user.privacy.deletion_requested",
				AggregateType:  "DataSubjectRequest",
				AggregateID:    reqID.String(),
				OccurredAt:     acceptedAt,
				CorrelationID:  corrID,
				OrganizationID: systemOrgID,
				SchemaVersion:  "1.0",
				Data:           data,
			}
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
				defer cancel()
				if err := pub.Publish(ctx, env); err != nil {
					log.Printf("[privacy-dsr] kafka publish failed ticket=%s: %v", ticket, err)
				}
			}()
		}

		writeJSON(w, http.StatusAccepted, map[string]any{
			"ticket":     ticket,
			"status":     "RECEIVED",
			"email":      email,
			"acceptedAt": acceptedAt,
		})
	}
}
