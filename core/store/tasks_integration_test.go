package store

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"
)

func taskTestUUID(t *testing.T) string {
	t.Helper()
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil { t.Fatal(err) }
	h := hex.EncodeToString(b[:])
	return fmt.Sprintf("%s-%s-%s-%s-%s",h[:8],h[8:12],h[12:16],h[16:20],h[20:])
}

func TestPostgresAssessmentTaskLifecycle(t *testing.T) {
	dsn:=os.Getenv("AEGIS_TEST_DATABASE_URL")
	if dsn=="" { t.Skip("AEGIS_TEST_DATABASE_URL is not configured") }
	ctx,cancel:=context.WithTimeout(context.Background(),30*time.Second);defer cancel()
	p,err:=OpenPostgres(ctx,dsn);if err!=nil{t.Fatal(err)};defer p.Close()
	if err:=p.Migrate(ctx);err!=nil{t.Fatal(err)}
	org,user,project,engagement,authorization:=taskTestUUID(t),taskTestUUID(t),taskTestUUID(t),taskTestUUID(t),taskTestUUID(t)
	_,err=p.db.ExecContext(ctx,`INSERT INTO aegis_users(id,email,password_hash) VALUES($1::uuid,$2,'test-hash')`,user,org+"@example.test");if err!=nil{t.Fatal(err)}
	_,err=p.db.ExecContext(ctx,`INSERT INTO aegis_organizations(id,name,slug) VALUES($1::uuid,'Task test',$2)`,org,"task-"+strings.ReplaceAll(org,"-",""));if err!=nil{t.Fatal(err)}
	_,err=p.db.ExecContext(ctx,`INSERT INTO aegis_projects(id,organization_id,name,slug,created_by) VALUES($1::uuid,$2::uuid,'Task project',$3,$4::uuid)`,project,org,"project-"+strings.ReplaceAll(project,"-",""),user);if err!=nil{t.Fatal(err)}
	_,err=p.db.ExecContext(ctx,`INSERT INTO aegis_authorizations(id,organization_id,project_id,assessment_id,approved_by,approval_evidence,valid_from,expires_at,scope) VALUES($1::uuid,$2::uuid,$3::uuid,$4::uuid,$5::uuid,'signed scope',now()-interval '1 minute',now()+interval '1 day',$6::jsonb)`,authorization,org,project,taskTestUUID(t),user,`{"targets":["example.test"],"schemes":["https"],"ports":[{"from":443,"to":443}]}`);if err!=nil{t.Fatal(err)}
	_,err=p.db.ExecContext(ctx,`INSERT INTO aegis_engagements(id,organization_id,project_id,name,status,authorization_record_id,created_by) VALUES($1::uuid,$2::uuid,$3::uuid,'Task engagement','authorized',$4::uuid,$5::uuid)`,engagement,org,project,authorization,user);if err!=nil{t.Fatal(err)}
	queue,err:=NewTaskStore(p.DB());if err!=nil{t.Fatal(err)}
	task:=AssessmentTask{ID:taskTestUUID(t),OrganizationID:org,ProjectID:project,EngagementID:engagement,AuthorizationID:authorization,EngineID:"artex",IdempotencyKey:"idempotency-"+taskTestUUID(t),Request:json.RawMessage(`{"target":"https://example.test"}`),CreatedBy:user}
	created,err:=queue.Enqueue(ctx,task);if err!=nil{t.Fatal(err)}
	if created.Status!=TaskQueued{t.Fatalf("expected queued, got %s",created.Status)}
	duplicate:=task;duplicate.ID=taskTestUUID(t)
	if _,err:=queue.Enqueue(ctx,duplicate);!errors.Is(err,ErrTaskAlreadyExists){t.Fatalf("expected idempotency conflict, got %v",err)}
	claimed,err:=queue.ClaimNext(ctx,"worker-a",30*time.Second);if err!=nil{t.Fatal(err)}
	if claimed.ID!=task.ID||claimed.Status!=TaskRunning||claimed.Attempt!=1{t.Fatalf("unexpected claim: %#v",claimed)}
	if err:=queue.Heartbeat(ctx,claimed.ID,"worker-a",30*time.Second);err!=nil{t.Fatal(err)}
	if err:=queue.Finish(ctx,claimed.ID,"worker-b",TaskSucceeded,json.RawMessage(`{"summary":"done"}`),"");!errors.Is(err,ErrTaskLeaseLost){t.Fatalf("expected lease owner check, got %v",err)}
	if err:=queue.Finish(ctx,claimed.ID,"worker-a",TaskSucceeded,json.RawMessage(`{"summary":"done"}`),"");err!=nil{t.Fatal(err)}
	got,err:=queue.Get(ctx,org,task.ID);if err!=nil{t.Fatal(err)}
	if got.Status!=TaskSucceeded||got.LeaseOwner!=""||got.FinishedAt==nil{t.Fatalf("unexpected terminal task: %#v",got)}
}
