package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

var (
	ErrInvalidTask       = errors.New("invalid assessment task")
	ErrTaskConflict      = errors.New("assessment task state conflict")
	ErrTaskNotFound      = errors.New("assessment task not found")
	ErrTaskLeaseLost     = errors.New("assessment task lease lost")
	ErrTaskAlreadyExists = errors.New("idempotency key already used")
)

type TaskStatus string

const (
	TaskQueued    TaskStatus = "queued"
	TaskRunning   TaskStatus = "running"
	TaskSucceeded TaskStatus = "succeeded"
	TaskFailed    TaskStatus = "failed"
	TaskCancelled TaskStatus = "cancelled"
)

type AssessmentTask struct {
	ID              string          `json:"id"`
	OrganizationID  string          `json:"organization_id"`
	ProjectID       string          `json:"project_id"`
	EngagementID    string          `json:"engagement_id"`
	AuthorizationID string          `json:"authorization_id"`
	EngineID        string          `json:"engine_id"`
	IdempotencyKey  string          `json:"idempotency_key"`
	Request         json.RawMessage `json:"request"`
	Status          TaskStatus      `json:"status"`
	Attempt         int             `json:"attempt"`
	MaxAttempts     int             `json:"max_attempts"`
	AvailableAt     time.Time       `json:"available_at"`
	LeaseOwner      string          `json:"lease_owner,omitempty"`
	LeaseExpiresAt  *time.Time      `json:"lease_expires_at,omitempty"`
	CancelRequested bool            `json:"cancel_requested"`
	Result          json.RawMessage `json:"result,omitempty"`
	ErrorCode       string          `json:"error_code,omitempty"`
	CreatedBy       string          `json:"created_by"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	StartedAt       *time.Time      `json:"started_at,omitempty"`
	FinishedAt      *time.Time      `json:"finished_at,omitempty"`
}

type TaskStore struct { db *sql.DB }

func NewTaskStore(db *sql.DB) (*TaskStore, error) {
	if db == nil { return nil, errors.New("database is required") }
	return &TaskStore{db: db}, nil
}

func (s *TaskStore) Enqueue(ctx context.Context, task AssessmentTask) (AssessmentTask, error) {
	if s == nil || s.db == nil || strings.TrimSpace(task.ID) == "" ||
		strings.TrimSpace(task.OrganizationID) == "" || strings.TrimSpace(task.ProjectID) == "" ||
		strings.TrimSpace(task.EngagementID) == "" || strings.TrimSpace(task.AuthorizationID) == "" ||
		strings.TrimSpace(task.CreatedBy) == "" || strings.TrimSpace(task.IdempotencyKey) == "" ||
		(task.EngineID != "artex" && task.EngineID != "strix") {
		return AssessmentTask{}, ErrInvalidTask
	}
	if task.MaxAttempts == 0 { task.MaxAttempts = 3 }
	if task.MaxAttempts < 1 || task.MaxAttempts > 10 { return AssessmentTask{}, ErrInvalidTask }
	if len(task.Request) == 0 { task.Request = json.RawMessage(`{}`) }
	var request any
	if err := json.Unmarshal(task.Request, &request); err != nil { return AssessmentTask{}, ErrInvalidTask }
	if _, ok := request.(map[string]any); !ok { return AssessmentTask{}, ErrInvalidTask }
	task.Request, _ = json.Marshal(request)
	if task.AvailableAt.IsZero() { task.AvailableAt = time.Now().UTC() }
	err := s.db.QueryRowContext(ctx, `
INSERT INTO aegis_assessment_tasks
(id,organization_id,project_id,engagement_id,authorization_id,engine_id,idempotency_key,request,max_attempts,available_at,created_by)
VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,$6,$7,$8::jsonb,$9,$10,$11::uuid)
ON CONFLICT (organization_id,idempotency_key) DO NOTHING
RETURNING id::text,organization_id::text,project_id::text,engagement_id::text,authorization_id::text,engine_id,idempotency_key,request,status,attempt,max_attempts,available_at,created_by::text,created_at,updated_at`,
		task.ID,task.OrganizationID,task.ProjectID,task.EngagementID,task.AuthorizationID,task.EngineID,task.IdempotencyKey,[]byte(task.Request),task.MaxAttempts,task.AvailableAt,task.CreatedBy).
		Scan(&task.ID,&task.OrganizationID,&task.ProjectID,&task.EngagementID,&task.AuthorizationID,&task.EngineID,&task.IdempotencyKey,&task.Request,&task.Status,&task.Attempt,&task.MaxAttempts,&task.AvailableAt,&task.CreatedBy,&task.CreatedAt,&task.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) { return AssessmentTask{}, ErrTaskAlreadyExists }
	if err != nil { return AssessmentTask{}, fmt.Errorf("enqueue assessment task: %w",err) }
	return task,nil
}

func (s *TaskStore) Get(ctx context.Context, organizationID, id string) (AssessmentTask,error) {
	var t AssessmentTask
	err := s.db.QueryRowContext(ctx, `SELECT id::text,organization_id::text,project_id::text,engagement_id::text,authorization_id::text,engine_id,idempotency_key,request,status,attempt,max_attempts,available_at,COALESCE(lease_owner,''),lease_expires_at,cancel_requested_at IS NOT NULL,COALESCE(result,'null'::jsonb),COALESCE(error_code,''),created_by::text,created_at,updated_at,started_at,finished_at FROM aegis_assessment_tasks WHERE organization_id=$1::uuid AND id=$2::uuid`,organizationID,id).
		Scan(&t.ID,&t.OrganizationID,&t.ProjectID,&t.EngagementID,&t.AuthorizationID,&t.EngineID,&t.IdempotencyKey,&t.Request,&t.Status,&t.Attempt,&t.MaxAttempts,&t.AvailableAt,&t.LeaseOwner,&t.LeaseExpiresAt,&t.CancelRequested,&t.Result,&t.ErrorCode,&t.CreatedBy,&t.CreatedAt,&t.UpdatedAt,&t.StartedAt,&t.FinishedAt)
	if errors.Is(err,sql.ErrNoRows) { return AssessmentTask{},ErrTaskNotFound }
	return t,err
}

// ClaimNext atomically leases one queued task. Expired leases are re-queued or
// terminally failed when the retry budget is exhausted. Workers must still
// re-check authorization and target scope immediately before native execution.
func (s *TaskStore) ClaimNext(ctx context.Context, workerID string, lease time.Duration) (AssessmentTask,error) {
	if strings.TrimSpace(workerID)=="" || lease < time.Second || lease > 15*time.Minute { return AssessmentTask{},ErrInvalidTask }
	tx,err:=s.db.BeginTx(ctx,&sql.TxOptions{Isolation:sql.LevelReadCommitted}); if err!=nil{return AssessmentTask{},err}
	defer func(){_ = tx.Rollback()}()
	_,err=tx.ExecContext(ctx,`UPDATE aegis_assessment_tasks SET status=CASE WHEN attempt>=max_attempts THEN 'failed' ELSE 'queued' END, lease_owner=NULL,lease_expires_at=NULL, finished_at=CASE WHEN attempt>=max_attempts THEN now() ELSE NULL END, error_code=CASE WHEN attempt>=max_attempts THEN 'worker_lease_expired' ELSE error_code END, updated_at=now() WHERE status='running' AND lease_expires_at<=now()`)
	if err!=nil{return AssessmentTask{},err}
	var t AssessmentTask
	err=tx.QueryRowContext(ctx,`SELECT id::text,organization_id::text,project_id::text,engagement_id::text,authorization_id::text,engine_id,idempotency_key,request,status,attempt,max_attempts,available_at,created_by::text,created_at,updated_at FROM aegis_assessment_tasks WHERE status='queued' AND available_at<=now() ORDER BY available_at,created_at FOR UPDATE SKIP LOCKED LIMIT 1`).Scan(&t.ID,&t.OrganizationID,&t.ProjectID,&t.EngagementID,&t.AuthorizationID,&t.EngineID,&t.IdempotencyKey,&t.Request,&t.Status,&t.Attempt,&t.MaxAttempts,&t.AvailableAt,&t.CreatedBy,&t.CreatedAt,&t.UpdatedAt)
	if errors.Is(err,sql.ErrNoRows){return AssessmentTask{},ErrTaskNotFound}; if err!=nil{return AssessmentTask{},err}
	err=tx.QueryRowContext(ctx,`UPDATE aegis_assessment_tasks SET status='running',attempt=attempt+1,lease_owner=$2,lease_expires_at=now()+($3 * interval '1 second'),started_at=COALESCE(started_at,now()),updated_at=now() WHERE id=$1::uuid RETURNING attempt,lease_expires_at,updated_at,started_at`,t.ID,workerID,int64(lease.Seconds())).Scan(&t.Attempt,&t.LeaseExpiresAt,&t.UpdatedAt,&t.StartedAt)
	if err!=nil{return AssessmentTask{},err}
	t.Status=TaskRunning;t.LeaseOwner=workerID
	if err=tx.Commit();err!=nil{return AssessmentTask{},err}
	return t,nil
}

func (s *TaskStore) Heartbeat(ctx context.Context, id, workerID string, lease time.Duration) error {
	if lease<time.Second || lease>15*time.Minute{return ErrInvalidTask}
	res,err:=s.db.ExecContext(ctx,`UPDATE aegis_assessment_tasks SET lease_expires_at=now()+($3 * interval '1 second'),updated_at=now() WHERE id=$1::uuid AND status='running' AND lease_owner=$2 AND cancel_requested_at IS NULL AND lease_expires_at>now()`,id,workerID,int64(lease.Seconds()))
	return requireOne(res,err,ErrTaskLeaseLost)
}

func (s *TaskStore) Finish(ctx context.Context,id,workerID string,status TaskStatus,result json.RawMessage,errorCode string) error {
	if status!=TaskSucceeded && status!=TaskFailed && status!=TaskCancelled{return ErrInvalidTask}
	if len(result)>0 {var v any;if err:=json.Unmarshal(result,&v);err!=nil{return ErrInvalidTask};if _,ok:=v.(map[string]any);!ok{return ErrInvalidTask}}
	if status==TaskFailed && strings.TrimSpace(errorCode)=="" {return ErrInvalidTask}
	res,err:=s.db.ExecContext(ctx,`UPDATE aegis_assessment_tasks SET status=$3,result=NULLIF($4,'')::jsonb,error_code=NULLIF($5,''),lease_owner=NULL,lease_expires_at=NULL,finished_at=now(),updated_at=now() WHERE id=$1::uuid AND status='running' AND lease_owner=$2 AND lease_expires_at>now()`,id,workerID,status,string(result),errorCode)
	return requireOne(res,err,ErrTaskLeaseLost)
}

func (s *TaskStore) RequestCancel(ctx context.Context,organizationID,id string) error {
	res,err:=s.db.ExecContext(ctx,`UPDATE aegis_assessment_tasks SET cancel_requested_at=COALESCE(cancel_requested_at,now()),status=CASE WHEN status='queued' THEN 'cancelled' ELSE status END,finished_at=CASE WHEN status='queued' THEN now() ELSE finished_at END,updated_at=now() WHERE organization_id=$1::uuid AND id=$2::uuid AND status IN ('queued','running')`,organizationID,id)
	return requireOne(res,err,ErrTaskNotFound)
}

func requireOne(res sql.Result,err error,fallback error) error {
	if err!=nil{return err}; n,e:=res.RowsAffected();if e!=nil{return e};if n!=1{return fallback};return nil
}
