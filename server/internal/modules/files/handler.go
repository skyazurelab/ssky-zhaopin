package files

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/gogf/gf/v2/net/ghttp"

	apifiles "recruit/server/api/v1/files"
	"recruit/server/internal/consts"
	resp "recruit/server/internal/response"
)

type handler struct {
	svc *Service
}

func newHandler() *handler {
	return &handler{svc: NewService()}
}

// upload 处理 multipart 直传。
func (h *handler) upload(r *ghttp.Request) {
	uploaded := r.GetUploadFile("file")
	if uploaded == nil {
		r.SetError(errValidation("file 不能为空"))
		return
	}
	if uploaded.Size > maxDirectSize || (r.ContentLength > maxDirectSize+1<<20) {
		writeTooLarge(r)
		return
	}
	source, err := uploaded.Open()
	if err != nil {
		r.SetError(errValidation("读取上传文件失败"))
		return
	}
	data, readErr := io.ReadAll(io.LimitReader(source, maxDirectSize+1))
	_ = source.Close()
	if readErr != nil {
		r.SetError(errValidation("读取上传文件失败"))
		return
	}
	if int64(len(data)) > maxDirectSize {
		writeTooLarge(r)
		return
	}

	mimeType := uploaded.Header.Get("Content-Type")
	if mimeType == "" || strings.EqualFold(mimeType, "application/octet-stream") {
		if inferred := mime.TypeByExtension(path.Ext(uploaded.Filename)); inferred != "" {
			mimeType = inferred
		}
	}
	if strings.TrimSpace(mimeType) == "" {
		mimeType = "application/octet-stream"
	}
	object, err := h.svc.Upload(r.Context(), UploadInput{
		Name:    uploaded.Filename,
		MIME:    mimeType,
		Purpose: strings.TrimSpace(r.Get("purpose").String()),
		Data:    data,
	})
	if errors.Is(err, errFileTooLarge) {
		writeTooLarge(r)
		return
	}
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, object, fmt.Sprintf("/files/v1/uploads/%d", object.ID))
}

// presign 处理预签名申请。
func (h *handler) presign(r *ghttp.Request) {
	var request apifiles.PresignRequest
	if err := decodeJSON(r, &request); err != nil {
		r.SetError(err)
		return
	}
	result, err := h.svc.Presign(r.Context(), PresignInput{
		Filename: request.Filename,
		Size:     request.Size,
		MIME:     request.MIME,
		Purpose:  request.Purpose,
	})
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Created(r, result, fmt.Sprintf("/files/v1/uploads/%d", result.FileID))
}

// complete 确认预签名上传完成。
func (h *handler) complete(r *ghttp.Request) {
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.Complete(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

// get 返回文件元数据。
func (h *handler) get(r *ghttp.Request) {
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	object, err := h.svc.Get(r.Context(), id)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, object)
}

// delete 删除文件。
func (h *handler) delete(r *ghttp.Request) {
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	if err = h.svc.Delete(r.Context(), id); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

// adminList 处理 GET /admin/v1/files，后台文件库分页。
func (h *handler) adminList(r *ghttp.Request) {
	result, err := h.svc.AdminList(r.Context(),
		r.Get("purpose").String(),
		r.Get("keyword").String(),
		r.Get("owner_type").String(),
		r.Get("page").Int(),
		r.Get("page_size").Int(),
	)
	if err != nil {
		r.SetError(err)
		return
	}
	resp.Success(r, result)
}

// adminDelete 处理 DELETE /admin/v1/files/:id。
func (h *handler) adminDelete(r *ghttp.Request) {
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	if err = h.svc.AdminDelete(r.Context(), id); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

// localPut 接收 local 预签名后的真实字节（契约外内部路由）。
func (h *handler) localPut(r *ghttp.Request) {
	id, err := parseID(r)
	if err != nil {
		r.SetError(err)
		return
	}
	var body io.Reader = http.NoBody
	if r.Body != nil {
		body = r.Body
	}
	if err = h.svc.LocalPut(r.Context(), id, r.Header.Get("Content-Type"), body, r.ContentLength); err != nil {
		r.SetError(err)
		return
	}
	resp.NoContent(r)
}

// content 读取 local 对象（契约外内部路由）。
func (h *handler) content(r *ghttp.Request) {
	key := strings.TrimPrefix(r.URL.Path, "/files/v1/content/")
	if key == r.URL.Path {
		key = r.Get("any").String()
	}
	reader, mimeType, err := h.svc.OpenContent(r.Context(), key)
	if err != nil {
		r.SetError(err)
		return
	}
	defer reader.Close()
	r.Response.Header().Set("Content-Type", mimeType)
	r.Response.Header().Set("Cache-Control", "private, max-age=300")
	data, err := io.ReadAll(reader)
	if err != nil {
		r.SetError(errInternal("读取文件内容失败"))
		return
	}
	r.Response.Write(data)
}

func parseID(r *ghttp.Request) (int64, error) {
	id := r.Get("id").Int64()
	if id < 1 {
		return 0, resp.NewError(consts.CodeBadRequest, "id 必须为正整数")
	}
	return id, nil
}

func decodeJSON(r *ghttp.Request, pointer any) error {
	body := r.GetBody()
	if len(strings.TrimSpace(string(body))) == 0 {
		return resp.NewError(consts.CodeBadRequest, "请求体不能为空")
	}
	if err := json.Unmarshal(body, pointer); err != nil {
		return resp.NewError(consts.CodeBadRequest, "请求体不是合法的 JSON")
	}
	return nil
}

func writeTooLarge(r *ghttp.Request) {
	resp.Write(r, http.StatusRequestEntityTooLarge, consts.CodePayloadTooLarge, "文件超过 5MB，请改用预签名上传", nil)
}
