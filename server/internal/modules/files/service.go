package files

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gogf/gf/v2/frame/g"

	apifiles "recruit/server/api/v1/files"
	"recruit/server/internal/authn"
	"recruit/server/internal/consts"
	filerepo "recruit/server/internal/repository/file"
	platformrepo "recruit/server/internal/repository/platform"
	resp "recruit/server/internal/response"
	"recruit/server/internal/storage"
	tenantctx "recruit/server/internal/tenant"
)

const (
	maxDirectSize  int64 = 5 * 1024 * 1024
	maxPresignSize int64 = 20 * 1024 * 1024
	signedURLTTL         = 15 * time.Minute

	storageLocal = "local"
	scanPending  = "pending"

	dbTimeLayout = "2006-01-02 15:04:05"
)

var (
	cst             = time.FixedZone("CST", 8*3600)
	errFileTooLarge = errors.New("file exceeds direct upload limit")
)

// Service 承载文件域的校验、去重、存储与生命周期逻辑。
type Service struct {
	driver storage.Driver
}

// NewService 创建文件服务。local 根目录由 UPLOAD_ROOT 决定。
func NewService() *Service {
	return &Service{driver: storage.NewLocal(os.Getenv("UPLOAD_ROOT"))}
}

// UploadInput 是直传接口的输入。
type UploadInput struct {
	Name    string
	MIME    string
	Purpose string
	Data    []byte
}

// PresignInput 是预签名接口的输入。
type PresignInput struct {
	Filename string
	Size     int64
	MIME     string
	Purpose  string
}

// Upload 处理小文件直传：先登记 file，再落盘，落盘失败回滚记录。
func (s *Service) Upload(ctx context.Context, in UploadInput) (*apifiles.FileObject, error) {
	ownerType, ownerID, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	name, err := validateName(in.Name)
	if err != nil {
		return nil, err
	}
	purpose, mimeType, err := validateUpload(in.Purpose, in.MIME)
	if err != nil {
		return nil, err
	}
	if len(in.Data) == 0 {
		return nil, errValidation("文件不能为空")
	}
	if int64(len(in.Data)) > maxDirectSize {
		return nil, errFileTooLarge
	}

	checksum := sha256Hex(in.Data)
	existing, err := filerepo.FindByChecksum(ctx, checksum, ownerType, ownerID)
	if err != nil {
		return nil, errInternal("查询文件失败")
	}
	if existing != nil {
		return toObject(existing), nil
	}
	if err = s.checkStorageQuota(ctx, int64(len(in.Data))); err != nil {
		return nil, err
	}

	objectKey, err := newObjectKey(ctx, name)
	if err != nil {
		return nil, err
	}
	now := nowString()
	id, err := filerepo.Create(ctx, g.Map{
		"purpose":     purpose,
		"storage":     storageLocal,
		"object_key":  objectKey,
		"url":         s.driver.URL(objectKey),
		"name":        name,
		"mime":        mimeType,
		"size_bytes":  int64(len(in.Data)),
		"checksum":    checksum,
		"scan_status": scanPending,
		"owner_type":  ownerType,
		"owner_id":    ownerID,
		"created_at":  now,
		"updated_at":  now,
	})
	if err != nil {
		return nil, errInternal("登记文件失败")
	}
	if err = s.driver.Put(ctx, objectKey, bytes.NewReader(in.Data), int64(len(in.Data)), mimeType); err != nil {
		_, _ = filerepo.Delete(ctx, id)
		return nil, errInternal("写入文件失败")
	}
	s.syncStorageUsage(ctx)

	row, err := filerepo.Get(ctx, id)
	if err != nil || row == nil {
		return nil, errInternal("读取文件失败")
	}
	return toObject(row), nil
}

// Presign 登记文件并签发 local 直传地址。
func (s *Service) Presign(ctx context.Context, in PresignInput) (*apifiles.PresignResult, error) {
	ownerType, ownerID, err := actor(ctx)
	if err != nil {
		return nil, err
	}
	name, err := validateName(in.Filename)
	if err != nil {
		return nil, err
	}
	purpose, mimeType, err := validateUpload(in.Purpose, in.MIME)
	if err != nil {
		return nil, err
	}
	if in.Size < 1 || in.Size > maxPresignSize {
		return nil, errValidation("文件大小必须在 1 字节到 20MB 之间")
	}
	if err = s.checkStorageQuota(ctx, in.Size); err != nil {
		return nil, err
	}

	objectKey, err := newObjectKey(ctx, name)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	expiresAt := now.Add(signedURLTTL)
	id, err := filerepo.Create(ctx, g.Map{
		"purpose":     purpose,
		"storage":     storageLocal,
		"object_key":  objectKey,
		"url":         s.driver.URL(objectKey),
		"name":        name,
		"mime":        mimeType,
		"size_bytes":  in.Size,
		"checksum":    "",
		"scan_status": scanPending,
		"owner_type":  ownerType,
		"owner_id":    ownerID,
		"expires_at":  expiresAt.Format(dbTimeLayout),
		"created_at":  now.Format(dbTimeLayout),
		"updated_at":  now.Format(dbTimeLayout),
	})
	if err != nil {
		return nil, errInternal("登记文件失败")
	}
	s.syncStorageUsage(ctx)

	uploadURL, method, headers, err := s.driver.Sign(ctx, objectKey, signedURLTTL, map[string]string{
		"Content-Type": mimeType,
	})
	if err != nil {
		_, _ = filerepo.Delete(ctx, id)
		return nil, errInternal("签发上传地址失败")
	}
	// local 驱动的一次直传地址按契约指向记录 ID，而不是对象 key。
	if _, ok := s.driver.(*storage.Local); ok {
		uploadURL = fmt.Sprintf("/files/v1/local-uploads/%d", id)
	}
	if method == "" {
		method = http.MethodPut
	}
	if headers == nil {
		headers = map[string]string{}
	}
	if _, exists := headers["Content-Type"]; !exists {
		headers["Content-Type"] = mimeType
	}
	return &apifiles.PresignResult{
		FileID:    id,
		UploadURL: uploadURL,
		Method:    method,
		Headers:   headers,
		ExpiresAt: expiresAt.In(cst).Format(time.RFC3339),
	}, nil
}

// Complete 校验直传对象后确认文件可用。
func (s *Service) Complete(ctx context.Context, id int64) (*apifiles.FileObject, error) {
	row, err := s.visible(ctx, id)
	if err != nil {
		return nil, err
	}
	reader, err := s.driver.Open(ctx, row.ObjectKey)
	if err != nil {
		return nil, errValidation("文件尚未上传或已失效")
	}
	size, copyErr := io.Copy(io.Discard, reader)
	_ = reader.Close()
	if copyErr != nil {
		return nil, errValidation("读取文件失败")
	}
	if size != row.SizeBytes {
		_ = s.driver.Delete(ctx, row.ObjectKey)
		return nil, errValidation("文件大小与申请不一致")
	}
	_, err = filerepo.Update(ctx, id, g.Map{
		"scan_status": scanPending,
		"url":         s.driver.URL(row.ObjectKey),
		"updated_at":  nowString(),
	})
	if err != nil {
		return nil, errInternal("更新文件状态失败")
	}
	row, err = s.visible(ctx, id)
	if err != nil {
		return nil, err
	}
	return toObject(row), nil
}

// Get 返回文件元数据。跨租户与跨 owner 一律按不存在处理。
func (s *Service) Get(ctx context.Context, id int64) (*apifiles.FileObject, error) {
	row, err := s.visible(ctx, id)
	if err != nil {
		return nil, err
	}
	return toObject(row), nil
}

// Delete 删除文件。被简历附件引用时返回 409；否则先删记录再删对象。
func (s *Service) Delete(ctx context.Context, id int64) error {
	row, err := s.visible(ctx, id)
	if err != nil {
		return err
	}
	referenced, err := filerepo.IsReferenced(ctx, id)
	if err != nil {
		return errInternal("检查文件引用失败")
	}
	if referenced {
		return errConflict("文件已被引用，请先解除引用")
	}
	if _, err = filerepo.Delete(ctx, id); err != nil {
		return errInternal("删除文件失败")
	}
	if err = s.driver.Delete(ctx, row.ObjectKey); err != nil {
		g.Log().Warningf(ctx, "delete file object %s failed: %v", row.ObjectKey, err)
	}
	s.syncStorageUsage(ctx)
	return nil
}

// AdminList 返回后台文件库分页；仅后台账号可调用。
func (s *Service) AdminList(ctx context.Context, purpose, keyword, ownerType string, page, pageSize int) (*apifiles.FilePage, error) {
	if err := requireAdmin(ctx); err != nil {
		return nil, err
	}
	purpose = strings.TrimSpace(purpose)
	if purpose != "" && !validPurpose(purpose) {
		return nil, errValidation("purpose 不合法")
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	rows, total, err := filerepo.List(ctx, filerepo.Filter{
		Purpose:   purpose,
		Keyword:   keyword,
		OwnerType: strings.TrimSpace(ownerType),
		Page:      page,
		PageSize:  pageSize,
	})
	if err != nil {
		return nil, errInternal("文件查询失败")
	}
	list := make([]apifiles.FileObject, 0, len(rows))
	for index := range rows {
		list = append(list, *toObject(&rows[index]))
	}
	return &apifiles.FilePage{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// AdminDelete 删除任意本租户文件；被简历附件引用时仍返回 409。
func (s *Service) AdminDelete(ctx context.Context, id int64) error {
	if err := requireAdmin(ctx); err != nil {
		return err
	}
	row, err := filerepo.Get(ctx, id)
	if err != nil {
		return errInternal("读取文件失败")
	}
	if row == nil {
		return errNotFound()
	}
	referenced, err := filerepo.IsReferenced(ctx, id)
	if err != nil {
		return errInternal("检查文件引用失败")
	}
	if referenced {
		return errConflict("文件已被引用，请先解除引用")
	}
	if _, err = filerepo.Delete(ctx, id); err != nil {
		return errInternal("删除文件失败")
	}
	if err = s.driver.Delete(ctx, row.ObjectKey); err != nil {
		g.Log().Warningf(ctx, "delete file object %s failed: %v", row.ObjectKey, err)
	}
	s.syncStorageUsage(ctx)
	return nil
}

func requireAdmin(ctx context.Context) error {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return errUnauthorized()
	}
	if principal.Scope != consts.ScopeAdmin {
		return errForbidden("需要后台账号")
	}
	return nil
}

// LocalPut 接收 local 预签名后的真实字节，校验大小与 MIME 后仍保持 pending。
func (s *Service) LocalPut(ctx context.Context, id int64, contentType string, body io.Reader, contentLength int64) error {
	row, err := s.visible(ctx, id)
	if err != nil {
		return err
	}
	if row.Storage != storageLocal {
		return errNotFound()
	}
	if row.Checksum != "" {
		return errConflict("文件已上传")
	}
	contentType = strings.TrimSpace(contentType)
	if contentType == "" {
		return errValidation("缺少 Content-Type")
	}
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err != nil || !strings.EqualFold(mediaType, row.MIME) {
		return errValidation("Content-Type 与申请不一致")
	}
	if contentLength >= 0 && contentLength != row.SizeBytes {
		return errValidation("文件大小与申请不一致")
	}

	data, err := io.ReadAll(io.LimitReader(body, row.SizeBytes+1))
	if err != nil {
		return errValidation("读取上传内容失败")
	}
	if int64(len(data)) != row.SizeBytes {
		return errValidation("文件大小与申请不一致")
	}
	if err = s.driver.Put(ctx, row.ObjectKey, bytes.NewReader(data), row.SizeBytes, row.MIME); err != nil {
		return errInternal("写入文件失败")
	}
	checksum := sha256Hex(data)
	if _, err = filerepo.Update(ctx, id, g.Map{
		"checksum":    checksum,
		"scan_status": scanPending,
		"url":         s.driver.URL(row.ObjectKey),
		"updated_at":  nowString(),
	}); err != nil {
		_ = s.driver.Delete(ctx, row.ObjectKey)
		return errInternal("更新文件失败")
	}
	return nil
}

// OpenContent 返回 local 存储的对象读取流与 MIME。
func (s *Service) OpenContent(ctx context.Context, key string) (io.ReadCloser, string, error) {
	key = strings.TrimSpace(strings.TrimPrefix(key, "/"))
	if key == "" {
		return nil, "", errNotFound()
	}
	reader, err := s.driver.Open(ctx, key)
	if err != nil {
		return nil, "", errNotFound()
	}
	mimeType := mime.TypeByExtension(path.Ext(key))
	if mimeType == "" {
		mimeType = "application/octet-stream"
	}
	return reader, mimeType, nil
}

func (s *Service) visible(ctx context.Context, id int64) (*filerepo.File, error) {
	row, err := filerepo.Get(ctx, id)
	if err != nil {
		return nil, errInternal("读取文件失败")
	}
	if row == nil {
		return nil, errNotFound()
	}
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return nil, errUnauthorized()
	}
	if principal.Scope == consts.ScopeAdmin || principal.Scope == consts.ScopePlatform {
		return row, nil
	}
	ownerType, ownerID, err := actorFromPrincipal(principal)
	if err != nil || row.OwnerType != ownerType || row.OwnerID != ownerID {
		return nil, errNotFound()
	}
	return row, nil
}

func actor(ctx context.Context) (ownerType string, ownerID int64, err error) {
	principal, ok := authn.PrincipalFrom(ctx)
	if !ok {
		return "", 0, errUnauthorized()
	}
	return actorFromPrincipal(principal)
}

func actorFromPrincipal(principal authn.Principal) (string, int64, error) {
	var ownerType string
	switch principal.Scope {
	case consts.ScopeApp:
		ownerType = "user"
	case consts.ScopeCompany:
		ownerType = "company"
	case consts.ScopeAdmin, consts.ScopePlatform:
		ownerType = "admin"
	default:
		return "", 0, errForbidden("身份类型不支持文件操作")
	}
	id, err := subjectID(principal.Subject)
	if err != nil {
		return "", 0, errForbidden("登录主体无效")
	}
	return ownerType, id, nil
}

func subjectID(subject string) (int64, error) {
	value := strings.TrimSpace(subject)
	if index := strings.LastIndexByte(value, ':'); index >= 0 {
		value = value[index+1:]
	}
	id, err := strconv.ParseInt(value, 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("invalid subject")
	}
	return id, nil
}

func validateName(name string) (string, error) {
	name = path.Base(strings.ReplaceAll(strings.TrimSpace(name), `\`, "/"))
	if name == "" || name == "." || name == ".." || name == "/" {
		return "", errValidation("filename 不能为空")
	}
	if utf8.RuneCountInString(name) > 200 {
		return "", errValidation("filename 不能超过 200 个字符")
	}
	return name, nil
}

func validateUpload(purpose, mimeType string) (string, string, error) {
	purpose = strings.TrimSpace(purpose)
	if !validPurpose(purpose) {
		return "", "", errValidation("purpose 不合法")
	}
	mimeType = strings.TrimSpace(mimeType)
	if mimeType == "" {
		return "", "", errValidation("mime 不能为空")
	}
	mediaType, _, err := mime.ParseMediaType(mimeType)
	if err != nil {
		return "", "", errValidation("mime 不合法")
	}
	mediaType = strings.ToLower(mediaType)
	if utf8.RuneCountInString(mediaType) > 100 {
		return "", "", errValidation("mime 不能超过 100 个字符")
	}
	if !allowedMIME(purpose, mediaType) {
		return "", "", errValidation("该用途不支持此 MIME 类型")
	}
	return purpose, mediaType, nil
}

func validPurpose(purpose string) bool {
	switch purpose {
	case "avatar", "company_logo", "company_image", "license", "job_image",
		"resume_attachment", "article_cover", "banner", "invoice", "other":
		return true
	}
	return false
}

func allowedMIME(purpose, mediaType string) bool {
	isImage := strings.HasPrefix(mediaType, "image/") && mediaType != "image/svg+xml"
	switch purpose {
	case "avatar", "company_logo", "company_image", "job_image", "article_cover", "banner":
		return isImage
	case "license":
		return mediaType == "application/pdf" || isImage
	case "resume_attachment":
		return mediaType == "application/pdf" ||
			mediaType == "application/msword" ||
			mediaType == "application/vnd.openxmlformats-officedocument.wordprocessingml.document" ||
			isImage
	case "invoice":
		return mediaType == "application/pdf" || isImage
	case "other":
		return mediaType != ""
	}
	return false
}

func newObjectKey(ctx context.Context, name string) (string, error) {
	tenantID := tenantctx.ID(ctx)
	if tenantID <= 0 {
		return "", errUnauthorized()
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", errInternal("生成对象 key 失败")
	}
	return fmt.Sprintf("%d/%s/%s%s", tenantID, time.Now().UTC().Format("200601"), hex.EncodeToString(random[:]), safeExtension(name)), nil
}

func safeExtension(name string) string {
	extension := strings.ToLower(path.Ext(name))
	if extension == "" || len(extension) > 10 {
		return ""
	}
	for _, char := range extension[1:] {
		if (char < 'a' || char > 'z') && (char < '0' || char > '9') {
			return ""
		}
	}
	return extension
}

func sha256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func toObject(row *filerepo.File) *apifiles.FileObject {
	return &apifiles.FileObject{
		ID:         row.ID,
		URL:        row.URL,
		Name:       row.Name,
		Size:       row.SizeBytes,
		MIME:       row.MIME,
		Purpose:    row.Purpose,
		ScanStatus: row.ScanStatus,
		Width:      nil,
		Height:     nil,
		CreatedAt:  formatTime(row.CreatedAt),
	}
}

func formatTime(value string) string {
	if parsed, err := time.ParseInLocation(dbTimeLayout, value, time.UTC); err == nil {
		return parsed.In(cst).Format(time.RFC3339)
	}
	return time.Now().In(cst).Format(time.RFC3339)
}

// storageQuotaResource 是 tenant_quota 中存储额度的资源名，单位为 MB。
const storageQuotaResource = "storage_mb"

// checkStorageQuota 校验租户存储额度。
//
// 来源是平台台账 tenant_quota.storage_mb，未配置或 limit=0 表示不限；
// 用量以 file 表实时汇总为准（含有效期内未完成的预签名）。
func (s *Service) checkStorageQuota(ctx context.Context, incoming int64) error {
	info, ok := tenantctx.From(ctx)
	if !ok || info.ID <= 0 {
		return nil
	}
	quota, err := platformrepo.GetQuota(ctx, info.ID, storageQuotaResource)
	if err != nil {
		return errInternal("查询存储配额失败")
	}
	if quota == nil || quota.LimitValue <= 0 {
		return nil
	}
	used, err := filerepo.UsedBytes(ctx)
	if err != nil {
		return errInternal("统计存储用量失败")
	}
	limitBytes := quota.LimitValue * 1024 * 1024
	if incoming > limitBytes-used {
		return errQuotaExceeded("租户存储额度已用尽，请升级套餐或删除文件")
	}
	return nil
}

// syncStorageUsage 把实时存储用量回写平台台账，失败只记录不阻塞业务。
func (s *Service) syncStorageUsage(ctx context.Context) {
	info, ok := tenantctx.From(ctx)
	if !ok || info.ID <= 0 {
		return
	}
	used, err := filerepo.UsedBytes(ctx)
	if err != nil {
		g.Log().Warningf(ctx, "sum tenant storage usage failed: %v", err)
		return
	}
	if err = platformrepo.SetQuotaUsed(ctx, info.ID, storageQuotaResource, used); err != nil {
		g.Log().Warningf(ctx, "sync tenant storage usage failed: %v", err)
	}
}

func nowString() string {
	return time.Now().UTC().Format(dbTimeLayout)
}

func errNotFound() error { return resp.NewError(consts.CodeNotFound, "资源不存在") }
func errUnauthorized() error {
	return resp.NewError(consts.CodeUnauthorized, "未认证")
}
func errForbidden(message string) error {
	if message == "" {
		message = "无权执行该操作"
	}
	return resp.NewError(consts.CodeForbidden, message)
}
func errValidation(message string) error {
	return resp.NewError(consts.CodeUnprocessable, message)
}

// storageFieldError 与契约 data.errors[] 结构一致。
type storageFieldError struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// errQuotaExceeded 按契约返回 422 + data.errors[0].code=quota_exceeded。
func errQuotaExceeded(message string) error {
	return resp.NewErrorData(consts.CodeUnprocessable, "字段校验失败", g.Map{
		"errors": []storageFieldError{{Field: "size", Code: "quota_exceeded", Message: message}},
	})
}

func errConflict(message string) error {
	if message == "" {
		message = "当前状态不允许该操作"
	}
	return resp.NewError(consts.CodeConflict, message)
}
func errInternal(message string) error {
	return resp.NewError(consts.CodeInternal, message)
}
