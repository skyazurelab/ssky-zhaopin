package files_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"os"
	"path/filepath"
	"recruit/server/internal/testkit/dbtest"
	"strings"
	"testing"
	"time"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"

	apifiles "recruit/server/api/v1/files"
	"recruit/server/internal/authn"
	"recruit/server/internal/bootstrap"
	"recruit/server/internal/consts"
	"recruit/server/internal/middleware"
	tenantrepo "recruit/server/internal/repository/tenant"
	tenantctx "recruit/server/internal/tenant"
	"recruit/server/internal/trace"
)

const testSecret = "files-test-secret"

// ---------------------------------------------------------------------------
// 测试环境
// ---------------------------------------------------------------------------

type testEnv struct {
	t          *testing.T
	base       string
	db         gdb.DB
	server     *ghttp.Server
	uploadRoot string
}

type envelope struct {
	Code    int             `json:"code"`
	Msg     string          `json:"msg"`
	Data    json.RawMessage `json:"data"`
	TraceID string          `json:"trace_id"`
}

type fakeResolver struct{}

func (fakeResolver) ResolveHost(context.Context, string) (tenantctx.Info, bool, error) {
	return tenantctx.Info{}, false, nil
}

func (fakeResolver) ResolveCode(_ context.Context, code string) (tenantctx.Info, bool, error) {
	switch code {
	case "tenant-a":
		return tenantctx.Info{ID: 1, Code: "tenant-a", Status: consts.TenantStatusActive}, true, nil
	case "tenant-b":
		return tenantctx.Info{ID: 2, Code: "tenant-b", Status: consts.TenantStatusActive}, true, nil
	}
	return tenantctx.Info{}, false, nil
}

func (fakeResolver) ResolveID(_ context.Context, id int64) (tenantctx.Info, bool, error) {
	return tenantctx.Info{ID: id, Code: "default", Status: consts.TenantStatusActive}, true, nil
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()
	t.Setenv("RECRUIT_JWT_SECRET", testSecret)
	uploadRoot := t.TempDir()
	t.Setenv("UPLOAD_ROOT", uploadRoot)

	db := dbtest.Open(t)
	seedSchema(t, db)

	tenantrepo.SetDBProvider(func() gdb.DB { return db })
	t.Cleanup(func() { tenantrepo.SetDBProvider(nil) })
	middleware.SetTenantResolver(fakeResolver{})
	t.Cleanup(func() { middleware.SetTenantResolver(nil) })

	s := g.Server("files-test-" + trace.New())
	s.SetAddr("127.0.0.1:0")
	s.SetDumpRouterMap(false)
	s.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(
			middleware.Recovery,
			middleware.TraceID,
			middleware.Response,
			middleware.Tenant,
			middleware.Auth,
			middleware.Permission,
		)
		bootstrap.Build(group)
	})
	if err := s.Start(); err != nil {
		t.Fatalf("start server: %v", err)
	}
	t.Cleanup(func() { _ = s.Shutdown() })
	deadline := time.Now().Add(10 * time.Second)
	for s.GetListenedPort() <= 0 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if s.GetListenedPort() <= 0 {
		t.Fatal("server did not listen")
	}
	return &testEnv{
		t:          t,
		base:       fmt.Sprintf("http://127.0.0.1:%d", s.GetListenedPort()),
		db:         db,
		server:     s,
		uploadRoot: uploadRoot,
	}
}

func seedSchema(t *testing.T, db gdb.DB) {
	t.Helper()
	statements := []string{
		`CREATE TABLE file (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			purpose TEXT NOT NULL DEFAULT '',
			storage TEXT NOT NULL DEFAULT 'oss',
			object_key TEXT NOT NULL,
			url TEXT NOT NULL DEFAULT '',
			name TEXT NOT NULL DEFAULT '',
			mime TEXT NOT NULL DEFAULT '',
			size_bytes INTEGER NOT NULL DEFAULT 0,
			checksum TEXT NOT NULL DEFAULT '',
			scan_status TEXT NOT NULL DEFAULT 'pending',
			owner_type TEXT NOT NULL DEFAULT 'user',
			owner_id INTEGER NOT NULL DEFAULT 0,
			expires_at TEXT,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		)`,
		`CREATE UNIQUE INDEX uk_file_tenant_object_key ON file (tenant_id, object_key)`,
		`CREATE INDEX idx_file_tenant_checksum ON file (tenant_id, checksum)`,
		`CREATE TABLE tenant_quota (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			resource TEXT NOT NULL DEFAULT '',
			limit_value INTEGER NOT NULL DEFAULT 0,
			used_value INTEGER NOT NULL DEFAULT 0,
			period TEXT NOT NULL DEFAULT 'total',
			reset_at TEXT,
			created_at TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT ''
		)`,
		`CREATE UNIQUE INDEX uk_tenant_quota ON tenant_quota (tenant_id, resource)`,
		`CREATE TABLE resume_attachment (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			tenant_id INTEGER NOT NULL DEFAULT 0,
			file_id INTEGER NOT NULL DEFAULT 0
		)`,
	}
	dbtest.ApplySchema(t, db, statements...)
}

// ---------------------------------------------------------------------------
// HTTP 辅助
// ---------------------------------------------------------------------------

func (e *testEnv) token(tenantID int64, subject, scope string) string {
	e.t.Helper()
	claims := authn.NewClaims(tenantID, subject, scope, "jti-"+trace.New(), 1, time.Now().Add(time.Hour))
	value, err := authn.Issue(claims, []byte(testSecret))
	if err != nil {
		e.t.Fatalf("issue token: %v", err)
	}
	return value
}

func (e *testEnv) request(method, path, tenant, token string, body io.Reader, contentType string, headers map[string]string) (*http.Response, []byte) {
	e.t.Helper()
	req, err := http.NewRequest(method, e.base+path, body)
	if err != nil {
		e.t.Fatalf("new request: %v", err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if tenant != "" {
		req.Header.Set("X-Tenant", tenant)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}
	client := &http.Client{Timeout: 15 * time.Second}
	response, err := client.Do(req)
	if err != nil {
		e.t.Fatalf("do request: %v", err)
	}
	defer response.Body.Close()
	payload, err := io.ReadAll(response.Body)
	if err != nil {
		e.t.Fatalf("read body: %v", err)
	}
	return response, payload
}

func (e *testEnv) doJSON(method, path, tenant, token string, payload any) (*http.Response, envelope) {
	e.t.Helper()
	var body io.Reader
	if payload != nil {
		encoded, err := json.Marshal(payload)
		if err != nil {
			e.t.Fatalf("marshal body: %v", err)
		}
		body = bytes.NewReader(encoded)
	}
	response, raw := e.request(method, path, tenant, token, body, "application/json", nil)
	return response, parseEnvelope(e.t, raw)
}

func (e *testEnv) upload(tenant, token, filename, purpose, mimeType string, content []byte) (*http.Response, envelope) {
	e.t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	header := make(textproto.MIMEHeader)
	header.Set("Content-Disposition", fmt.Sprintf(`form-data; name="file"; filename="%s"`, filename))
	header.Set("Content-Type", mimeType)
	part, err := writer.CreatePart(header)
	if err != nil {
		e.t.Fatalf("create multipart file: %v", err)
	}
	if _, err = part.Write(content); err != nil {
		e.t.Fatalf("write multipart file: %v", err)
	}
	if err = writer.WriteField("purpose", purpose); err != nil {
		e.t.Fatalf("write purpose: %v", err)
	}
	if err = writer.Close(); err != nil {
		e.t.Fatalf("close multipart: %v", err)
	}
	response, raw := e.request(http.MethodPost, "/files/v1/uploads", tenant, token, &body, writer.FormDataContentType(), nil)
	return response, parseEnvelope(e.t, raw)
}

func (e *testEnv) presign(tenant, token, filename string, size int64, mimeType, purpose string) (*http.Response, envelope) {
	e.t.Helper()
	return e.doJSON(http.MethodPost, "/files/v1/uploads/presign", tenant, token, map[string]any{
		"filename": filename,
		"size":     size,
		"mime":     mimeType,
		"purpose":  purpose,
	})
}

func (e *testEnv) put(tenant, token, path, mimeType string, content []byte) *http.Response {
	e.t.Helper()
	response, _ := e.request(http.MethodPut, path, tenant, token, bytes.NewReader(content), mimeType, nil)
	return response
}

func parseEnvelope(t *testing.T, payload []byte) envelope {
	t.Helper()
	var env envelope
	if len(bytes.TrimSpace(payload)) == 0 {
		return env
	}
	if err := json.Unmarshal(payload, &env); err != nil {
		t.Fatalf("decode envelope %q: %v", payload, err)
	}
	return env
}

func decode[T any](t *testing.T, env envelope) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(env.Data, &value); err != nil {
		t.Fatalf("decode data %s: %v", env.Data, err)
	}
	return value
}

// ---------------------------------------------------------------------------
// 数据库辅助
// ---------------------------------------------------------------------------

type dbFile struct {
	ID         int64  `orm:"id"`
	TenantID   int64  `orm:"tenant_id"`
	Purpose    string `orm:"purpose"`
	Storage    string `orm:"storage"`
	ObjectKey  string `orm:"object_key"`
	URL        string `orm:"url"`
	Name       string `orm:"name"`
	MIME       string `orm:"mime"`
	SizeBytes  int64  `orm:"size_bytes"`
	Checksum   string `orm:"checksum"`
	ScanStatus string `orm:"scan_status"`
	OwnerType  string `orm:"owner_type"`
	OwnerID    int64  `orm:"owner_id"`
	CreatedAt  string `orm:"created_at"`
	UpdatedAt  string `orm:"updated_at"`
}

func (e *testEnv) file(id int64) dbFile {
	e.t.Helper()
	var row dbFile
	err := e.db.Model("file").Unscoped().Ctx(context.Background()).
		Fields("id", "tenant_id", "purpose", "storage", "object_key", "url", "name", "mime",
			"size_bytes", "checksum", "scan_status", "owner_type", "owner_id", "created_at", "updated_at").
		Where("id", id).
		Scan(&row)
	if err != nil {
		e.t.Fatalf("query file %d: %v", id, err)
	}
	if row.ID == 0 {
		e.t.Fatalf("file %d not found", id)
	}
	return row
}

func (e *testEnv) fileCount() int {
	e.t.Helper()
	count, err := e.db.Model("file").Unscoped().Ctx(context.Background()).Count()
	if err != nil {
		e.t.Fatalf("count files: %v", err)
	}
	return count
}

func (e *testEnv) addAttachment(tenantID, fileID int64) {
	e.t.Helper()
	if _, err := e.db.Model("resume_attachment").Unscoped().Ctx(context.Background()).Data(g.Map{
		"tenant_id": tenantID,
		"resume_id": 1,
		"file_id":   fileID,
		"url":       "https://cdn.example.com/attachment.pdf",
	}).Insert(); err != nil {
		e.t.Fatalf("insert attachment: %v", err)
	}
}

func (e *testEnv) removeAttachment(fileID int64) {
	e.t.Helper()
	if _, err := e.db.Model("resume_attachment").Unscoped().Ctx(context.Background()).Where("file_id", fileID).Delete(); err != nil {
		e.t.Fatalf("delete attachment: %v", err)
	}
}

func (e *testEnv) objectPath(key string) string {
	return filepath.Join(e.uploadRoot, filepath.FromSlash(key))
}

func checksumOf(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// ---------------------------------------------------------------------------
// 用例
// ---------------------------------------------------------------------------

func TestUploadSimpleLocal(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	content := []byte("%PDF-1.4\nsimple local upload\n")

	response, body := env.upload("tenant-a", token, "resume.pdf", "resume_attachment", "application/pdf", content)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("upload status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	if location := response.Header.Get("Location"); location == "" || !strings.HasPrefix(location, "/files/v1/uploads/") {
		t.Fatalf("Location = %q, want /files/v1/uploads/{id}", location)
	}
	object := decode[apifiles.FileObject](t, body)
	if object.ID <= 0 || object.ScanStatus != "pending" || object.Purpose != "resume_attachment" {
		t.Fatalf("unexpected object: %+v", object)
	}
	if object.Size != int64(len(content)) || object.Name != "resume.pdf" || object.MIME != "application/pdf" {
		t.Fatalf("unexpected metadata: %+v", object)
	}
	if object.CreatedAt == "" {
		t.Fatal("created_at is empty")
	}

	row := env.file(object.ID)
	if row.TenantID != 1 || row.Storage != "local" || row.ScanStatus != "pending" {
		t.Fatalf("unexpected file row: %+v", row)
	}
	if !strings.HasPrefix(row.ObjectKey, "1/") {
		t.Fatalf("object_key = %q, want tenant prefix 1/", row.ObjectKey)
	}
	if row.Checksum != checksumOf(content) || row.OwnerType != "user" || row.OwnerID != 1001 {
		t.Fatalf("unexpected checksum/owner: %+v", row)
	}
	if !strings.Contains(row.URL, "/files/v1/content/1/") {
		t.Fatalf("url = %q, want local content url with tenant prefix", row.URL)
	}
	stored, err := os.ReadFile(env.objectPath(row.ObjectKey))
	if err != nil {
		t.Fatalf("read stored file: %v", err)
	}
	if !bytes.Equal(stored, content) {
		t.Fatalf("stored content = %q, want %q", stored, content)
	}
}

func TestUploadRejectsOversize(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	content := bytes.Repeat([]byte("x"), int(5*1024*1024)+1)

	response, body := env.upload("tenant-a", token, "big.pdf", "resume_attachment", "application/pdf", content)
	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversize status = %d, want 413, body=%+v", response.StatusCode, body)
	}
	if body.Code != consts.CodePayloadTooLarge {
		t.Fatalf("oversize code = %d, want %d", body.Code, consts.CodePayloadTooLarge)
	}
	if count := env.fileCount(); count != 0 {
		t.Fatalf("file count = %d, want 0 after rejected upload", count)
	}
}

func TestUploadObjectKeyHasTenantPrefix(t *testing.T) {
	env := newEnv(t)
	token := env.token(2, "2001", consts.ScopeCompany)
	response, body := env.upload("tenant-b", token, "logo.png", "company_logo", "image/png", []byte("png-bytes"))
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("upload status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	object := decode[apifiles.FileObject](t, body)
	row := env.file(object.ID)
	if row.TenantID != 2 {
		t.Fatalf("tenant_id = %d, want 2", row.TenantID)
	}
	if !strings.HasPrefix(row.ObjectKey, "2/") {
		t.Fatalf("object_key = %q, want prefix 2/", row.ObjectKey)
	}
	if !strings.HasPrefix(row.URL, "/files/v1/content/2/") {
		t.Fatalf("url = %q, want content url under tenant 2", row.URL)
	}
}

func TestPresignLocalIssuesPutURL(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	content := []byte("%PDF-1.4\npresigned local upload\n")

	response, body := env.presign("tenant-a", token, "report.pdf", int64(len(content)), "application/pdf", "resume_attachment")
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("presign status = %d, want 201, body=%+v", response.StatusCode, body)
	}
	if location := response.Header.Get("Location"); location == "" {
		t.Fatal("presign Location is empty")
	}
	result := decode[apifiles.PresignResult](t, body)
	if result.FileID <= 0 {
		t.Fatalf("file_id = %d, want positive", result.FileID)
	}
	wantURL := fmt.Sprintf("/files/v1/local-uploads/%d", result.FileID)
	if result.UploadURL != wantURL || result.Method != http.MethodPut {
		t.Fatalf("presign result = %+v, want url %s and method PUT", result, wantURL)
	}
	if result.Headers["Content-Type"] != "application/pdf" {
		t.Fatalf("headers = %+v, want Content-Type application/pdf", result.Headers)
	}
	if _, err := time.Parse(time.RFC3339, result.ExpiresAt); err != nil {
		t.Fatalf("expires_at = %q: %v", result.ExpiresAt, err)
	}

	row := env.file(result.FileID)
	if row.ScanStatus != "pending" || row.Checksum != "" || row.Storage != "local" {
		t.Fatalf("unexpected presign row: %+v", row)
	}
	if !strings.HasPrefix(row.ObjectKey, "1/") {
		t.Fatalf("object_key = %q, want tenant prefix", row.ObjectKey)
	}

	putResponse := env.put("tenant-a", token, result.UploadURL, "application/pdf", content)
	if putResponse.StatusCode != http.StatusNoContent {
		t.Fatalf("local put status = %d, want 204", putResponse.StatusCode)
	}
	row = env.file(result.FileID)
	if row.Checksum != checksumOf(content) || row.ScanStatus != "pending" {
		t.Fatalf("unexpected row after put: %+v", row)
	}
}

func TestLocalPutThenComplete(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	content := []byte("%PDF-1.4\ncomplete flow\n")

	_, body := env.presign("tenant-a", token, "flow.pdf", int64(len(content)), "application/pdf", "resume_attachment")
	result := decode[apifiles.PresignResult](t, body)
	if response := env.put("tenant-a", token, result.UploadURL, "application/pdf", content); response.StatusCode != http.StatusNoContent {
		t.Fatalf("local put status = %d, want 204", response.StatusCode)
	}

	response, completeBody := env.doJSON(http.MethodPost, fmt.Sprintf("/files/v1/uploads/%d/complete", result.FileID), "tenant-a", token, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("complete status = %d, want 200, body=%+v", response.StatusCode, completeBody)
	}
	object := decode[apifiles.FileObject](t, completeBody)
	if object.ID != result.FileID || object.ScanStatus != "pending" {
		t.Fatalf("complete object = %+v", object)
	}
	row := env.file(result.FileID)
	if row.Checksum != checksumOf(content) {
		t.Fatalf("checksum = %q, want %q", row.Checksum, checksumOf(content))
	}
	stored, err := os.ReadFile(env.objectPath(row.ObjectKey))
	if err != nil || !bytes.Equal(stored, content) {
		t.Fatalf("stored object = %q, err=%v", stored, err)
	}

	// url 可以直接匿名打开。
	contentResponse, downloaded := env.request(http.MethodGet, row.URL, "", "", nil, "", nil)
	if contentResponse.StatusCode != http.StatusOK {
		t.Fatalf("content status = %d, want 200", contentResponse.StatusCode)
	}
	if !bytes.Equal(downloaded, content) {
		t.Fatalf("content body = %q, want %q", downloaded, content)
	}
}

func TestFileCrossTenantInvisible(t *testing.T) {
	env := newEnv(t)
	tokenA := env.token(1, "1001", consts.ScopeApp)
	response, body := env.upload("tenant-a", tokenA, "private.pdf", "resume_attachment", "application/pdf", []byte("%PDF-1.4\nprivate\n"))
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("upload status = %d, want 201", response.StatusCode)
	}
	object := decode[apifiles.FileObject](t, body)

	tokenB := env.token(2, "2001", consts.ScopeApp)
	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/files/v1/uploads/%d", object.ID), "tenant-b", tokenB, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-tenant get status = %d, want 404", response.StatusCode)
	}

	otherUser := env.token(1, "1002", consts.ScopeApp)
	response, _ = env.doJSON(http.MethodGet, fmt.Sprintf("/files/v1/uploads/%d", object.ID), "tenant-a", otherUser, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("cross-owner get status = %d, want 404", response.StatusCode)
	}
}

func TestDeleteReferencedFileConflict(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	response, body := env.upload("tenant-a", token, "attachment.pdf", "resume_attachment", "application/pdf", []byte("%PDF-1.4\nreferenced\n"))
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("upload status = %d, want 201", response.StatusCode)
	}
	object := decode[apifiles.FileObject](t, body)
	row := env.file(object.ID)
	env.addAttachment(1, object.ID)

	response, conflictBody := env.doJSON(http.MethodDelete, fmt.Sprintf("/files/v1/uploads/%d", object.ID), "tenant-a", token, nil)
	if response.StatusCode != http.StatusConflict {
		t.Fatalf("delete referenced status = %d, want 409, body=%+v", response.StatusCode, conflictBody)
	}
	_ = env.file(object.ID)

	env.removeAttachment(object.ID)
	response, _ = env.doJSON(http.MethodDelete, fmt.Sprintf("/files/v1/uploads/%d", object.ID), "tenant-a", token, nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status = %d, want 204", response.StatusCode)
	}
	if count := env.fileCount(); count != 0 {
		t.Fatalf("file count = %d, want 0 after delete", count)
	}
	if _, err := os.Stat(env.objectPath(row.ObjectKey)); !os.IsNotExist(err) {
		t.Fatalf("object still exists, err=%v", err)
	}
}

func TestUploadRequiresAuth(t *testing.T) {
	env := newEnv(t)
	response, body := env.upload("tenant-a", "", "anonymous.pdf", "resume_attachment", "application/pdf", []byte("anonymous"))
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated status = %d, want 401, body=%+v", response.StatusCode, body)
	}
	if count := env.fileCount(); count != 0 {
		t.Fatalf("file count = %d, want 0", count)
	}
}

func TestChecksumDedup(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	content := []byte("%PDF-1.4\nduplicate bytes\n")

	firstResponse, firstBody := env.upload("tenant-a", token, "first.pdf", "resume_attachment", "application/pdf", content)
	if firstResponse.StatusCode != http.StatusCreated {
		t.Fatalf("first upload status = %d, want 201", firstResponse.StatusCode)
	}
	first := decode[apifiles.FileObject](t, firstBody)

	secondResponse, secondBody := env.upload("tenant-a", token, "second.pdf", "resume_attachment", "application/pdf", content)
	if secondResponse.StatusCode != http.StatusCreated {
		t.Fatalf("second upload status = %d, want 201", secondResponse.StatusCode)
	}
	second := decode[apifiles.FileObject](t, secondBody)
	if second.ID != first.ID {
		t.Fatalf("dedup file id = %d, want %d", second.ID, first.ID)
	}
	if count := env.fileCount(); count != 1 {
		t.Fatalf("file count = %d, want 1", count)
	}
	row := env.file(first.ID)
	if row.Checksum != checksumOf(content) {
		t.Fatalf("checksum = %q, want %q", row.Checksum, checksumOf(content))
	}
}

func TestChecksumDedupScopedToOwner(t *testing.T) {
	env := newEnv(t)
	content := []byte("%PDF-1.4\nsame bytes different owner\n")
	firstToken := env.token(1, "1001", consts.ScopeApp)
	secondToken := env.token(1, "1002", consts.ScopeApp)

	firstResponse, firstBody := env.upload("tenant-a", firstToken, "first.pdf", "resume_attachment", "application/pdf", content)
	if firstResponse.StatusCode != http.StatusCreated {
		t.Fatalf("first owner upload status = %d, want 201", firstResponse.StatusCode)
	}
	first := decode[apifiles.FileObject](t, firstBody)
	secondResponse, secondBody := env.upload("tenant-a", secondToken, "second.pdf", "resume_attachment", "application/pdf", content)
	if secondResponse.StatusCode != http.StatusCreated {
		t.Fatalf("second owner upload status = %d, want 201", secondResponse.StatusCode)
	}
	second := decode[apifiles.FileObject](t, secondBody)
	if second.ID == first.ID {
		t.Fatalf("dedup leaked across owners: both file id = %d", first.ID)
	}
	if count := env.fileCount(); count != 2 {
		t.Fatalf("file count = %d, want 2", count)
	}

	ownResponse, _ := env.request(http.MethodGet, fmt.Sprintf("/files/v1/uploads/%d", second.ID), "tenant-a", secondToken, nil, "", nil)
	if ownResponse.StatusCode != http.StatusOK {
		t.Fatalf("second owner GET own file status = %d, want 200", ownResponse.StatusCode)
	}
	otherResponse, _ := env.request(http.MethodGet, fmt.Sprintf("/files/v1/uploads/%d", first.ID), "tenant-a", secondToken, nil, "", nil)
	if otherResponse.StatusCode != http.StatusNotFound {
		t.Fatalf("second owner GET first owner file status = %d, want 404", otherResponse.StatusCode)
	}
}

func storageUsed(t *testing.T, env *testEnv) int64 {
	t.Helper()
	record, err := env.db.Model("tenant_quota").Unscoped().Ctx(context.Background()).
		Where("tenant_id", 1).
		Where("resource", "storage_mb").
		One()
	if err != nil {
		t.Fatalf("load storage quota: %v", err)
	}
	return record["used_value"].Int64()
}

func TestUploadStorageQuotaEnforced(t *testing.T) {
	env := newEnv(t)
	token := env.token(1, "1001", consts.ScopeApp)
	if _, err := env.db.Model("tenant_quota").Unscoped().Ctx(context.Background()).Data(g.Map{
		"tenant_id": 1, "resource": "storage_mb", "limit_value": 1, "used_value": 0, "period": "total",
	}).Insert(); err != nil {
		t.Fatalf("seed storage quota: %v", err)
	}

	response, body := env.upload("tenant-a", token, "too-big.pdf", "resume_attachment", "application/pdf", bytes.Repeat([]byte("a"), 2*1024*1024))
	if response.StatusCode != http.StatusUnprocessableEntity || body.Code != consts.CodeUnprocessable {
		t.Fatalf("over quota status=%d code=%d, want 422, body=%+v", response.StatusCode, body.Code, body)
	}
	var quotaData struct {
		Errors []struct {
			Code string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body.Data, &quotaData); err != nil || len(quotaData.Errors) == 0 || quotaData.Errors[0].Code != "quota_exceeded" {
		t.Fatalf("quota error payload = %s", body.Data)
	}
	if count := env.fileCount(); count != 0 {
		t.Fatalf("file count = %d, want 0 after quota rejection", count)
	}

	small := bytes.Repeat([]byte("b"), 256*1024)
	response, body = env.upload("tenant-a", token, "small.pdf", "resume_attachment", "application/pdf", small)
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("small upload status=%d, want 201, body=%+v", response.StatusCode, body)
	}
	created := decode[apifiles.FileObject](t, body)
	if used := storageUsed(t, env); used != int64(len(small)) {
		t.Fatalf("storage used = %d, want %d", used, len(small))
	}

	response, _ = env.upload("tenant-a", token, "another.pdf", "resume_attachment", "application/pdf", bytes.Repeat([]byte("c"), 1024*1024))
	if response.StatusCode != http.StatusUnprocessableEntity {
		t.Fatalf("second upload status=%d, want 422", response.StatusCode)
	}

	response, _ = env.request(http.MethodDelete, fmt.Sprintf("/files/v1/uploads/%d", created.ID), "tenant-a", token, nil, "", nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status=%d, want 204", response.StatusCode)
	}
	if used := storageUsed(t, env); used != 0 {
		t.Fatalf("storage used after delete = %d, want 0", used)
	}

	response, body = env.upload("tenant-a", token, "full.pdf", "resume_attachment", "application/pdf", bytes.Repeat([]byte("d"), 1024*1024))
	if response.StatusCode != http.StatusCreated {
		t.Fatalf("upload after delete status=%d, want 201, body=%+v", response.StatusCode, body)
	}
}

func TestAdminFileLibraryListAndDelete(t *testing.T) {
	env := newEnv(t)
	middleware.SetPermissionResolver(func(context.Context, authn.Principal) ([]string, bool, error) {
		return []string{"*"}, true, nil
	})
	t.Cleanup(func() { middleware.SetPermissionResolver(nil) })

	companyToken := env.token(1, "900", consts.ScopeCompany)
	adminToken := env.token(1, "1", consts.ScopeAdmin)
	otherAdmin := env.token(2, "2", consts.ScopeAdmin)

	_, body := env.upload("tenant-a", companyToken, "resume-a.pdf", "resume_attachment", "application/pdf", []byte("%PDF-1.4 resume"))
	created := decode[apifiles.FileObject](t, body)
	if created.ID == 0 {
		t.Fatalf("upload failed: %+v", body)
	}
	_, body = env.upload("tenant-a", companyToken, "logo.png", "company_logo", "image/png", []byte("png-bytes"))

	// 用途过滤 + 关键字过滤
	response, page := env.doJSON(http.MethodGet, "/admin/v1/files?purpose=company_logo", "tenant-a", adminToken, nil)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("admin list status=%d body=%+v", response.StatusCode, page)
	}
	list := decode[apifiles.FilePage](t, page)
	if list.Total != 1 || len(list.List) != 1 || list.List[0].Purpose != "company_logo" {
		t.Fatalf("filtered page = %+v", list)
	}

	_, page = env.doJSON(http.MethodGet, "/admin/v1/files?keyword=resume-a", "tenant-a", adminToken, nil)
	list = decode[apifiles.FilePage](t, page)
	if list.Total != 1 || list.List[0].ID != created.ID {
		t.Fatalf("keyword page = %+v", list)
	}

	// 跨租户不可见
	_, page = env.doJSON(http.MethodGet, "/admin/v1/files", "tenant-b", otherAdmin, nil)
	if other := decode[apifiles.FilePage](t, page); other.Total != 0 {
		t.Fatalf("cross tenant page = %+v", other)
	}

	// 后台删除后记录与对象都清理
	response, _ = env.request(http.MethodDelete, fmt.Sprintf("/admin/v1/files/%d", created.ID), "tenant-a", adminToken, nil, "", nil)
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("admin delete status=%d", response.StatusCode)
	}
	_, page = env.doJSON(http.MethodGet, "/admin/v1/files", "tenant-a", adminToken, nil)
	if remaining := decode[apifiles.FilePage](t, page); remaining.Total != 1 {
		t.Fatalf("remaining page = %+v", remaining)
	}
}
