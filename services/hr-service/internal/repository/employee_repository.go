package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/sinergiinvestasiproperti/erp/services/hr-service/internal/hrdb"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
	"github.com/sinergiinvestasiproperti/erp/services/shared/platform"
)

// EmployeeDTO represents an employee with application-layer PII decrypted
// for authorized readers and national ID masked per DBDD BAB 7.4.
type EmployeeDTO struct {
	ID               uuid.UUID  `json:"id"`
	OrganizationID   uuid.UUID  `json:"organizationId"`
	EmployeeNo       string     `json:"employeeNo"`
	FullName         string     `json:"fullName"`
	NationalIDMasked string     `json:"nationalIdMasked,omitempty"`
	DateOfBirth      string     `json:"dateOfBirth,omitempty"`
	Email            string     `json:"email,omitempty"`
	HireDate         string     `json:"hireDate"`
	Status           string     `json:"status"`
	UserRefID        *uuid.UUID `json:"userRefId,omitempty"`
	RowVersion       int32      `json:"rowVersion"`
}

type CreateEmployeeInput struct {
	OrganizationID uuid.UUID
	EmployeeNo     string
	FullName       string
	NationalID     string
	DateOfBirth    string
	Email          string
	HireDate       pgtype.Date
	UserRefID      *uuid.UUID
	CorrelationID  uuid.UUID
	CreatedBy      uuid.UUID
}

type UpdateEmployeeInput struct {
	ID            uuid.UUID
	RowVersion    int32
	FullName      string
	NationalID    string
	DateOfBirth   string
	Email         string
	UserRefID     *uuid.UUID
	CorrelationID uuid.UUID
	UpdatedBy     uuid.UUID
}

type encryptedEmployeeFields struct {
	FullName            string
	NationalID          *string
	Email               *string
	EncryptedFullName   *string
	EncryptedNationalID *string
	EncryptedDob        *string
	EncryptedEmail      *string
	NationalIDHash      *string
}

// EmployeeRepository persists HR employees, positions, employments, compensations,
// and outbox events while transparently encrypting PII fields at rest.
type EmployeeRepository struct {
	db         *platform.DB
	q          *hrdb.Queries
	piiKeyring *platform.PIIKeyring
}

func NewEmployeeRepository(db *platform.DB, piiKeyring *platform.PIIKeyring) *EmployeeRepository {
	var q *hrdb.Queries
	if db != nil && db.Pool != nil {
		q = hrdb.New(db.Pool)
	}
	return &EmployeeRepository{db: db, q: q, piiKeyring: piiKeyring}
}

func (r *EmployeeRepository) encryptPII(fullName, nationalID, dob, email string) (encryptedEmployeeFields, error) {
	var out encryptedEmployeeFields
	encName, err := r.piiKeyring.EncryptField(strings.TrimSpace(fullName))
	if err != nil {
		return out, fmt.Errorf("encrypt full_name: %w", err)
	}
	out.FullName = encName
	out.EncryptedFullName = &encName

	if nik := strings.TrimSpace(nationalID); nik != "" {
		encNIK, err := r.piiKeyring.EncryptField(nik)
		if err != nil {
			return out, fmt.Errorf("encrypt national_id: %w", err)
		}
		hash := r.piiKeyring.HashLookup(nik)
		// Store HMAC blind-index in national_id too so uq_employee_national_id
		// enforces per-org uniqueness without storing plaintext NIK at rest.
		out.NationalID = &hash
		out.NationalIDHash = &hash
		out.EncryptedNationalID = &encNIK
	}
	if d := strings.TrimSpace(dob); d != "" {
		encDOB, err := r.piiKeyring.EncryptField(d)
		if err != nil {
			return out, fmt.Errorf("encrypt date_of_birth: %w", err)
		}
		out.EncryptedDob = &encDOB
	}
	if em := strings.TrimSpace(email); em != "" {
		encEm, err := r.piiKeyring.EncryptField(em)
		if err != nil {
			return out, fmt.Errorf("encrypt email: %w", err)
		}
		out.EncryptedEmail = &encEm
	}
	return out, nil
}

func (r *EmployeeRepository) decryptString(enc *string, legacyPlain string) (string, error) {
	if enc != nil && *enc != "" {
		return r.piiKeyring.DecryptField("", *enc)
	}
	return legacyPlain, nil
}

func (r *EmployeeRepository) toDTO(
	id, orgID uuid.UUID,
	empNo, rawFullName string,
	encName, encNIK, encDOB, encEmail *string,
	legacyDOB pgtype.Date,
	legacyEmail *string,
	hireDate pgtype.Date,
	status string,
	userRefID *uuid.UUID,
	rowVer int32,
) (EmployeeDTO, error) {
	fullName, err := r.decryptString(encName, rawFullName)
	if err != nil {
		return EmployeeDTO{}, fmt.Errorf("decrypt full_name: %w", err)
	}
	nikPlain, err := r.decryptString(encNIK, "")
	if err != nil {
		return EmployeeDTO{}, fmt.Errorf("decrypt national_id: %w", err)
	}
	dobPlain, err := r.decryptString(encDOB, platform.FormatDate(legacyDOB))
	if err != nil {
		return EmployeeDTO{}, fmt.Errorf("decrypt date_of_birth: %w", err)
	}
	fallbackEmail := ""
	if legacyEmail != nil {
		fallbackEmail = *legacyEmail
	}
	emailPlain, err := r.decryptString(encEmail, fallbackEmail)
	if err != nil {
		return EmployeeDTO{}, fmt.Errorf("decrypt email: %w", err)
	}
	dto := EmployeeDTO{
		ID:             id,
		OrganizationID: orgID,
		EmployeeNo:     empNo,
		FullName:       fullName,
		DateOfBirth:    dobPlain,
		Email:          emailPlain,
		HireDate:       platform.FormatDate(hireDate),
		Status:         status,
		UserRefID:      userRefID,
		RowVersion:     rowVer,
	}
	if nikPlain != "" {
		dto.NationalIDMasked = platform.MaskNationalID(nikPlain)
	}
	return dto, nil
}

func (r *EmployeeRepository) DrainAndPublish(ctx context.Context, batch int32, pub *eventbus.Publisher) (int, error) {
	return eventbus.DrainOutbox(ctx, r.db.Pool, pub, func(ctx context.Context, tx pgx.Tx) ([]eventbus.OutboxItem, error) {
		q := r.q.WithTx(tx)
		rows, err := q.DrainOutbox(ctx, batch)
		if err != nil {
			return nil, err
		}
		items := make([]eventbus.OutboxItem, len(rows))
		for i, row := range rows {
			items[i] = eventbus.OutboxItem{
				Envelope: eventbus.Envelope{
					EventID:        row.ID.String(),
					EventType:      row.EventType,
					AggregateType:  row.AggregateType,
					AggregateID:    row.AggregateID.String(),
					OccurredAt:     row.CreatedAt.Time,
					CorrelationID:  row.CorrelationID.String(),
					OrganizationID: row.OrganizationID.String(),
					SchemaVersion:  "v1",
					Data:           row.Payload,
				},
				Mark: func(ctx context.Context) error {
					return q.MarkOutboxPublished(ctx, hrdb.MarkOutboxPublishedParams{ID: row.ID, CreatedAt: row.CreatedAt})
				},
			}
		}
		return items, nil
	})
}
