// Package httpapi wires workflow-service REST endpoints (/workflow-definitions,
// /workflow-instances, /workflow-tasks with SoD-enforced approve/reject).
package httpapi

import (
	"context"
	"net/http"

	"github.com/google/uuid"

	"github.com/sinergiinvestasiproperti/erp/services/shared/httpx"
	"github.com/sinergiinvestasiproperti/erp/services/workflow-service/internal/repository"
	"github.com/sinergiinvestasiproperti/erp/services/workflow-service/internal/workflowdb"
)

type Store interface {
	CreateDefinition(ctx context.Context, scope []uuid.UUID, arg workflowdb.CreateWorkflowDefinitionParams, steps []workflowdb.CreateWorkflowStepParams) (workflowdb.CreateWorkflowDefinitionRow, error)
	ListDefinitionsWithCount(ctx context.Context, scope []uuid.UUID, arg workflowdb.ListWorkflowDefinitionsParams) ([]workflowdb.ListWorkflowDefinitionsRow, int64, error)
	CreateAndEmit(ctx context.Context, scope []uuid.UUID, arg workflowdb.CreateWorkflowInstanceParams, assigneeID uuid.UUID, ev workflowdb.InsertOutboxParams) (workflowdb.CreateWorkflowInstanceRow, uuid.UUID, error)
	GetWithTasks(ctx context.Context, scope []uuid.UUID, id uuid.UUID) (workflowdb.WfWorkflowInstance, []workflowdb.ListWorkflowTasksRow, error)
	ListWithCount(ctx context.Context, scope []uuid.UUID, arg workflowdb.ListWorkflowInstancesParams) ([]workflowdb.ListWorkflowInstancesRow, int64, error)
	ListTasksWithCount(ctx context.Context, scope []uuid.UUID, arg workflowdb.ListWorkflowTasksParams) ([]workflowdb.ListWorkflowTasksRow, int64, error)
	DecideTaskAndEmit(ctx context.Context, scope []uuid.UUID, taskID, actorID, correlationID uuid.UUID, expectedVer *int32, decision, comment string) (repository.TaskDecisionResult, error)
}

type Server struct {
	repo Store
	idem *httpx.IdemStore
}

func NewServer(repo Store) *Server {
	return &Server{repo: repo, idem: httpx.NewIdemStore()}
}

func (s *Server) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /workflow-definitions", s.createDef)
	mux.HandleFunc("GET /workflow-definitions", s.listDefs)
	mux.HandleFunc("POST /workflow-instances", s.createInstance)
	mux.HandleFunc("GET /workflow-instances", s.listInstances)
	mux.HandleFunc("GET /workflow-instances/{id}", s.getInstance)
	mux.HandleFunc("GET /workflow-tasks", s.listTasks)
	mux.HandleFunc("POST /workflow-tasks/{id}/approve", s.approveTask)
	mux.HandleFunc("POST /workflow-tasks/{id}/reject", s.rejectTask)
}
