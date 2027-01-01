package consumer

import (
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/audit-service/internal/auditdb"
	"github.com/sinergiinvestasiproperti/erp/services/audit-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/shared/eventbus"
)

type stubRecorder struct {
	called bool
	scope  []uuid.UUID
	proc   auditdb.MarkEventProcessedParams
	entry  auditdb.RecordAuditLogParams
	doc    *repository.ChangeDocument
}

func (s *stubRecorder) RecordFromEvent(_ context.Context, scope []uuid.UUID, proc auditdb.MarkEventProcessedParams, entry auditdb.RecordAuditLogParams, doc *repository.ChangeDocument) (bool, error) {
	s.called = true
	s.scope = scope
	s.proc = proc
	s.entry = entry
	s.doc = doc
	return false, nil
}

func TestHandleRoutesPoisonAndPersistsValidEvents(t *testing.T) {
	rec := &stubRecorder{}
	c := NewHandler(rec)

	err := c.Handle(context.Background(), eventbus.Envelope{
		EventID:        "not-a-uuid",
		EventType:      "gl.journal.posted",
		OrganizationID: uuid.NewString(),
	})
	var poison eventbus.ErrPoison
	if !errors.As(err, &poison) {
		t.Fatalf("expected ErrPoison for invalid eventId, got %v", err)
	}
	if rec.called {
		t.Fatal("repo must not be called on poison message")
	}

	evID := uuid.New()
	orgID := uuid.New()
	aggID := uuid.New()
	corrID := uuid.New()
	actorID := uuid.New()
	err = c.Handle(context.Background(), eventbus.Envelope{
		EventID:        evID.String(),
		EventType:      "gl.journal.posted",
		AggregateType:  "JournalEntry",
		AggregateID:    aggID.String(),
		CorrelationID:  corrID.String(),
		OrganizationID: orgID.String(),
		Data:           []byte(`{"journalNumber":"JV-1","actorId":"` + actorID.String() + `"}`),
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !rec.called || rec.proc.EventID != evID || rec.entry.Action != "gl.journal.posted" {
		t.Fatalf("unexpected recorded args: proc=%+v entry=%+v", rec.proc, rec.entry)
	}
	if rec.entry.ActorID == nil || *rec.entry.ActorID != actorID {
		t.Fatalf("expected ActorID=%s, got %v", actorID, rec.entry.ActorID)
	}
}

func TestHandlePersistsCurrencyEvents(t *testing.T) {
	tenantOrgID := uuid.New()
	cases := []struct {
		name      string
		eventType string
		aggType   string
		orgID     uuid.UUID
		payload   string
	}{
		{
			name:      "currency.created/tenant_org",
			eventType: "currency.created",
			aggType:   "Currency",
			orgID:     tenantOrgID,
			payload:   `{"code":"SGD","name":"Singapore Dollar","precision":2}`,
		},
		{
			name:      "currency.created/system_org",
			eventType: "currency.created",
			aggType:   "Currency",
			orgID:     uuid.Nil,
			payload:   `{"code":"JPY","name":"Japanese Yen","precision":0}`,
		},
		{
			name:      "currency.rate.created/system_org",
			eventType: "currency.rate.created",
			aggType:   "ExchangeRate",
			orgID:     uuid.Nil,
			payload:   `{"fromCurrency":"USD","toCurrency":"IDR","rate":"15850.00000000"}`,
		},
		{
			name:      "currency.rate.updated/tenant_org",
			eventType: "currency.rate.updated",
			aggType:   "ExchangeRate",
			orgID:     tenantOrgID,
			payload:   `{"rate":"15900.00000000"}`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := &stubRecorder{}
			c := NewHandler(rec)
			evID := uuid.New()
			aggID := uuid.New()

			err := c.Handle(context.Background(), eventbus.Envelope{
				EventID:        evID.String(),
				EventType:      tc.eventType,
				AggregateType:  tc.aggType,
				AggregateID:    aggID.String(),
				OrganizationID: tc.orgID.String(),
				Data:           []byte(tc.payload),
			})
			if err != nil {
				t.Fatalf("Handle(%s): %v", tc.eventType, err)
			}
			if !rec.called {
				t.Fatalf("expected recorder to be called for %s", tc.eventType)
			}
			if len(rec.scope) != 1 || rec.scope[0] != tc.orgID {
				t.Fatalf("scope = %v, want [%s]", rec.scope, tc.orgID)
			}
			if rec.proc.EventID != evID || rec.proc.EventType != tc.eventType {
				t.Fatalf("unexpected processed params: %+v", rec.proc)
			}
			if rec.entry.Action != tc.eventType || rec.entry.EntityType != tc.aggType || rec.entry.OrganizationID != tc.orgID {
				t.Fatalf("unexpected audit entry: %+v", rec.entry)
			}
			if rec.entry.EntityID == nil || *rec.entry.EntityID != aggID {
				t.Fatalf("unexpected entityID: %v, want %s", rec.entry.EntityID, aggID)
			}
			if string(rec.entry.AfterValue) != tc.payload {
				t.Fatalf("AfterValue = %s, want %s", rec.entry.AfterValue, tc.payload)
			}
		})
	}
}

func TestHandleRejectsPoisonInputsAndTenantNilOrg(t *testing.T) {
	validUUID := uuid.NewString()
	cases := []struct {
		name string
		env  eventbus.Envelope
	}{
		{
			name: "nil eventId",
			env: eventbus.Envelope{
				EventID:        uuid.Nil.String(),
				EventType:      "currency.created",
				OrganizationID: uuid.Nil.String(),
			},
		},
		{
			name: "empty eventType",
			env: eventbus.Envelope{
				EventID:        validUUID,
				EventType:      "   ",
				OrganizationID: validUUID,
			},
		},
		{
			name: "empty organizationId",
			env: eventbus.Envelope{
				EventID:        validUUID,
				EventType:      "currency.created",
				OrganizationID: "",
			},
		},
		{
			name: "malformed organizationId",
			env: eventbus.Envelope{
				EventID:        validUUID,
				EventType:      "currency.created",
				OrganizationID: "not-a-uuid",
			},
		},
		{
			name: "nil organizationId on non-currency tenant event",
			env: eventbus.Envelope{
				EventID:        validUUID,
				EventType:      "gl.journal.posted",
				OrganizationID: uuid.Nil.String(),
			},
		},
		{
			name: "invalid correlationId",
			env: eventbus.Envelope{
				EventID:        validUUID,
				EventType:      "gl.journal.posted",
				OrganizationID: validUUID,
				CorrelationID:  "bad-corr",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := &stubRecorder{}
			c := NewHandler(rec)
			err := c.Handle(context.Background(), tc.env)
			var poison eventbus.ErrPoison
			if !errors.As(err, &poison) {
				t.Fatalf("expected ErrPoison, got %v", err)
			}
			if rec.called {
				t.Fatal("repo must not be called on poison message")
			}
		})
	}
}

func TestAllTopicsContainsExpectedDomainTopics(t *testing.T) {
	required := []string{
		eventbus.TopicFor("gl.journal.posted"),
		eventbus.TopicFor("gl.journal.reversed"),
		eventbus.TopicFor("coa.account.upserted"),
		eventbus.TopicFor("coa.period.updated"),
		eventbus.TopicFor("ap.invoice.recorded"),
		eventbus.TopicFor("ap.debit_note.issued"),
		eventbus.TopicFor("ar.invoice.issued"),
		eventbus.TopicFor("ar.invoice.paid"),
		eventbus.TopicFor("ar.credit_note.issued"),
		eventbus.TopicFor("ar.invoice.written_off"),
		eventbus.TopicFor("tax.invoice.issued"),
		eventbus.TopicFor("tax.efaktur.reported"),
		eventbus.TopicFor("treasury.payment.settled"),
		eventbus.TopicFor("treasury.payment.reconciled"),
		eventbus.TopicFor("cashbank.payment.settled"),
		eventbus.TopicFor("hr.employee.updated"),
		eventbus.TopicFor("payroll.run.calculated"),
		eventbus.TopicFor("payroll.run.completed"),
		eventbus.TopicFor("payroll.run.approved"),
		eventbus.TopicFor("payroll.run.posted"),
		eventbus.TopicFor("procurement.po.approved"),
		eventbus.TopicFor("procurement.goods.received"),
		eventbus.TopicFor("inventory.stock.reserved"),
		eventbus.TopicFor("inventory.goods.issued"),
		eventbus.TopicFor("inventory.reservation.failed"),
		eventbus.TopicFor("sales.order.confirmed"),
		eventbus.TopicFor("sales.delivery.completed"),
		eventbus.TopicFor("manufacturing.workorder.released"),
		eventbus.TopicFor("manufacturing.workorder.completed"),
		eventbus.TopicFor("masterdata.party.upserted"),
		eventbus.TopicFor("masterdata.item.upserted"),
		eventbus.TopicFor("masterdata.party_role.upserted"),
		eventbus.TopicFor("masterdata.partner_function.upserted"),
		eventbus.TopicFor("org.unit.upserted"),
		eventbus.TopicFor("org.functional_unit.upserted"),
		eventbus.TopicFor("org.functional_assignment.upserted"),
		eventbus.TopicFor("security.role.upserted"),
		eventbus.TopicFor("user.account.upserted"),
		eventbus.TopicFor("user.privacy.deletion_requested"),
		eventbus.TopicFor("workflow.approval.requested"),
		eventbus.TopicFor("workflow.approval.completed"),
		eventbus.TopicFor("currency.created"),
		eventbus.TopicFor("currency.rate.created"),
		eventbus.TopicFor("currency.rate.updated"),
		eventbus.TopicFor("dimension.cost_center.upserted"),
		eventbus.TopicFor("dimension.profit_center.upserted"),
		eventbus.TopicFor("dimension.allocation_rule.upserted"),
		eventbus.TopicFor("dimension.allocation_rule.executed"),
		eventbus.TopicFor("localization.language.updated"),
		eventbus.TopicFor("localization.bundle.updated"),
		eventbus.TopicFor("localization.locale_format.updated"),
		eventbus.TopicFor("fixedasset.asset.acquired"),
		eventbus.TopicFor("fixedasset.depreciation.posted"),
		eventbus.TopicFor("fixedasset.asset.disposed"),
		eventbus.TopicFor("budget.approved"),
		eventbus.TopicFor("budget.commitment.created"),
		eventbus.TopicFor("financialclose.period.closed"),
		eventbus.TopicFor("financialclose.period.locked"),
		eventbus.TopicFor("financialclose.period.reopened"),
		eventbus.TopicFor("consolidation.run.finalized"),
		eventbus.TopicFor("project.billing.approved"),
		eventbus.TopicFor("asset.movement.completed"),
		eventbus.TopicFor("asset.verification.recorded"),
		eventbus.TopicFor("maintenance.workorder.parts_requested"),
		eventbus.TopicFor("maintenance.workorder.completed"),
		eventbus.TopicFor("crm.opportunity.won"),
		eventbus.TopicFor("ap.payment_run.executed"),
		eventbus.TopicFor("ar.dunning.sent"),
		eventbus.TopicFor("crm.lead.qualified"),
		eventbus.TopicFor("crm.lead.converted"),
		eventbus.TopicFor("dimension.internal_order.settled"),
		eventbus.TopicFor("financialclose.fx_revaluation.completed"),
		eventbus.TopicFor("fixedasset.asset.transferred"),
		eventbus.TopicFor("fixedasset.asset.revalued"),
		eventbus.TopicFor("hr.expense.reimbursed"),
		eventbus.TopicFor("inventory.stock_opname.posted"),
		eventbus.TopicFor("inventory.qm.decision_recorded"),
		eventbus.TopicFor("maintenance.work_order.created"),
		eventbus.TopicFor("project.change_order.approved"),
		eventbus.TopicFor("sales.freight.delivered"),
		eventbus.TopicFor("treasury.payment.unreconciled"),
		eventbus.TopicFor("document.uploaded"),
		eventbus.TopicFor("document.versioned"),
		eventbus.TopicFor("document.archived"),
		eventbus.TopicFor("notification.message.sent"),
		eventbus.TopicFor("notification.webhook.delivered"),
		eventbus.TopicFor("notification.webhook.received"),
		eventbus.TopicFor("treasury.bank_account.upserted"),
		eventbus.TopicFor("hr.compensation.updated"),
		eventbus.TopicFor("output.document.rendered"),
		eventbus.TopicFor("output.document.dispatched"),
		eventbus.TopicFor("job.run.triggered"),
		eventbus.TopicFor("job.run.completed"),
		eventbus.TopicFor("job.run.failed"),
		eventbus.TopicFor("migration.batch.validated"),
		eventbus.TopicFor("migration.batch.executed"),
		eventbus.TopicFor("masterdata.item_view.upserted"),
		eventbus.TopicFor("masterdata.item_variant.upserted"),
		eventbus.TopicFor("masterdata.item_uom.upserted"),
		eventbus.TopicFor("procurement.pir.upserted"),
		eventbus.TopicFor("procurement.delivery_cost.upserted"),
		eventbus.TopicFor("procurement.subcontract.upserted"),
		eventbus.TopicFor("procurement.ers.settled"),
		eventbus.TopicFor("inventory.hu.upserted"),
		eventbus.TopicFor("inventory.serial.upserted"),
		eventbus.TopicFor("inventory.pick_wave.created"),
		eventbus.TopicFor("inventory.pick_wave.picked"),
		eventbus.TopicFor("inventory.special_stock.created"),
		eventbus.TopicFor("inventory.special_stock.issued"),
		eventbus.TopicFor("inventory.qm.certificate.created"),
		eventbus.TopicFor("inventory.qm.certificate.issued"),
		eventbus.TopicFor("inventory.qm.capa.created"),
		eventbus.TopicFor("inventory.qm.capa.updated"),
		eventbus.TopicFor("inventory.qm.skip_lot.updated"),
		eventbus.TopicFor("sales.condition_contract.created"),
		eventbus.TopicFor("sales.condition_contract.settled"),
		eventbus.TopicFor("sales.order.drop_ship_updated"),
		eventbus.TopicFor("sales.billing_plan.created"),
		eventbus.TopicFor("sales.billing_plan.cancelled"),
		eventbus.TopicFor("ar.credit_account.created"),
		eventbus.TopicFor("ar.credit_account.updated"),
		eventbus.TopicFor("ar.credit_document.blocked"),
		eventbus.TopicFor("ar.credit_document.released"),
		eventbus.TopicFor("manufacturing.work_order.mto_created"),
		eventbus.TopicFor("manufacturing.work_order.scheduled"),
		eventbus.TopicFor("manufacturing.bom_co_product.created"),
		eventbus.TopicFor("manufacturing.repetitive_order.created"),
		eventbus.TopicFor("manufacturing.repetitive_order.backflushed"),
		eventbus.TopicFor("manufacturing.capacity_schedule.created"),
		eventbus.TopicFor("maintenance.measuring_point.created"),
		eventbus.TopicFor("maintenance.measurement_reading.recorded"),
		eventbus.TopicFor("asset.equipment_bom.created"),
		eventbus.TopicFor("asset.equipment_bom.updated"),
		eventbus.TopicFor("asset.equipment_bom.deleted"),
		eventbus.TopicFor("treasury.cash_forecast_line.created"),
		eventbus.TopicFor("treasury.cash_forecast_line.updated"),
		eventbus.TopicFor("treasury.cash_forecast_line.deleted"),
		eventbus.TopicFor("treasury.loan_contract.created"),
		eventbus.TopicFor("treasury.loan_contract.updated"),
		eventbus.TopicFor("treasury.loan_contract.deleted"),
		eventbus.TopicFor("treasury.fx_hedge_contract.created"),
		eventbus.TopicFor("treasury.fx_hedge_contract.updated"),
		eventbus.TopicFor("treasury.fx_hedge_contract.deleted"),
	}

	seen := make(map[string]bool, len(AllTopics))
	for _, topic := range AllTopics {
		if seen[topic] {
			t.Fatalf("duplicate topic %q in AllTopics", topic)
		}
		seen[topic] = true
	}
	for _, want := range required {
		if !seen[want] {
			t.Fatalf("expected AllTopics to contain %q", want)
		}
	}
	if len(AllTopics) != len(required) {
		t.Fatalf("AllTopics len=%d, want %d", len(AllTopics), len(required))
	}
}

func TestAllTopicsParityWithGatewayDomainTopics(t *testing.T) {
	hubPath := filepath.Join("..", "..", "..", "api-gateway", "internal", "sse", "hub.go")
	if _, err := os.Stat(hubPath); os.IsNotExist(err) {
		t.Skipf("sibling api-gateway file not present at %s", hubPath)
	} else if err != nil {
		t.Fatalf("stat %s: %v", hubPath, err)
	}

	domainTopics := parseStringSliceVar(t, hubPath, "DomainTopics")
	auditSet := make(map[string]bool, len(AllTopics))
	for _, topic := range AllTopics {
		auditSet[topic] = true
	}
	domainSet := make(map[string]bool, len(domainTopics))
	for _, topic := range domainTopics {
		if domainSet[topic] {
			t.Fatalf("duplicate topic %q in api-gateway DomainTopics", topic)
		}
		domainSet[topic] = true
		if !auditSet[topic] {
			t.Fatalf("api-gateway DomainTopics has %q missing from audit-service AllTopics", topic)
		}
	}
	for _, topic := range AllTopics {
		if !domainSet[topic] {
			t.Fatalf("audit-service AllTopics has %q missing from api-gateway DomainTopics", topic)
		}
	}
}

func TestAllTopicsParityWithStrimziKafkaTopics(t *testing.T) {
	strimziPath := filepath.Join("..", "..", "..", "..", "deploy", "k8s", "base", "kafka-strimzi.yaml")
	raw, err := os.ReadFile(strimziPath)
	if os.IsNotExist(err) {
		t.Skipf("strimzi manifest not present at %s", strimziPath)
	} else if err != nil {
		t.Fatalf("read %s: %v", strimziPath, err)
	}

	strimziTopics := parseStrimziKafkaTopics(string(raw))
	strimziSet := make(map[string]bool, len(strimziTopics))
	for _, topic := range strimziTopics {
		if strimziSet[topic] {
			t.Fatalf("duplicate KafkaTopic %q in %s", topic, strimziPath)
		}
		strimziSet[topic] = true
	}

	auditSet := make(map[string]bool, len(AllTopics))
	for _, topic := range AllTopics {
		auditSet[topic] = true
		if !strimziSet[topic] {
			t.Fatalf("audit-service AllTopics has %q missing from %s", topic, strimziPath)
		}
	}
	for _, topic := range strimziTopics {
		if !auditSet[topic] {
			t.Fatalf("%s has KafkaTopic %q missing from audit-service AllTopics", strimziPath, topic)
		}
	}
}

func parseStrimziKafkaTopics(yamlText string) []string {
	var topics []string
	for _, doc := range strings.Split(yamlText, "\n---") {
		var isKafkaTopic bool
		var metaName, specTopicName string
		section := ""
		for _, line := range strings.Split(doc, "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" || strings.HasPrefix(trimmed, "#") {
				continue
			}
			indent := len(line) - len(strings.TrimLeft(line, " "))
			if indent == 0 {
				section = ""
				if trimmed == "kind: KafkaTopic" {
					isKafkaTopic = true
				} else if trimmed == "metadata:" {
					section = "metadata"
				} else if trimmed == "spec:" {
					section = "spec"
				}
				continue
			}
			if section == "metadata" && indent == 2 && strings.HasPrefix(trimmed, "name:") {
				metaName = strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "name:")), `"'`)
			}
			if section == "spec" && indent == 2 && strings.HasPrefix(trimmed, "topicName:") {
				specTopicName = strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "topicName:")), `"'`)
			}
		}
		if !isKafkaTopic {
			continue
		}
		if specTopicName != "" {
			topics = append(topics, specTopicName)
		} else if metaName != "" {
			topics = append(topics, metaName)
		}
	}
	return topics
}

func parseStringSliceVar(t *testing.T, filePath, varName string) []string {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filePath, nil, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", filePath, err)
	}
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		for _, spec := range gen.Specs {
			vs, ok := spec.(*ast.ValueSpec)
			if !ok || len(vs.Names) == 0 || vs.Names[0].Name != varName || len(vs.Values) == 0 {
				continue
			}
			lit, ok := vs.Values[0].(*ast.CompositeLit)
			if !ok {
				t.Fatalf("%s: %s is not a composite literal", filePath, varName)
			}
			out := make([]string, 0, len(lit.Elts))
			for _, elt := range lit.Elts {
				switch node := elt.(type) {
				case *ast.BasicLit:
					if node.Kind != token.STRING {
						t.Fatalf("%s: non-string literal in %s", filePath, varName)
					}
					v, err := strconv.Unquote(node.Value)
					if err != nil {
						t.Fatalf("%s: unquote %s: %v", filePath, node.Value, err)
					}
					out = append(out, v)
				case *ast.CallExpr:
					sel, ok := node.Fun.(*ast.SelectorExpr)
					if !ok {
						t.Fatalf("%s: unsupported call expr in %s", filePath, varName)
					}
					pkg, pkgOK := sel.X.(*ast.Ident)
					if !pkgOK || pkg.Name != "eventbus" || sel.Sel.Name != "TopicFor" || len(node.Args) != 1 {
						t.Fatalf("%s: unsupported call expr in %s", filePath, varName)
					}
					arg, ok := node.Args[0].(*ast.BasicLit)
					if !ok || arg.Kind != token.STRING {
						t.Fatalf("%s: unsupported TopicFor arg in %s", filePath, varName)
					}
					v, err := strconv.Unquote(arg.Value)
					if err != nil {
						t.Fatalf("%s: unquote %s: %v", filePath, arg.Value, err)
					}
					out = append(out, eventbus.TopicFor(v))
				default:
					t.Fatalf("%s: unsupported AST element %T in %s", filePath, elt, varName)
				}
			}
			return out
		}
	}
	t.Fatalf("%s: var %s not found", filePath, varName)
	return nil
}
