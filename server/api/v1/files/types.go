// Package files 定义文件域对外契约的请求与响应结构。
//
// 字段名、状态值均以 docs/api/openapi/files.yaml 为准。
package files

// FileObject 是文件元数据，对应 FileObject schema。
type FileObject struct {
	ID         int64  `json:"id"`
	URL        string `json:"url"`
	Name       string `json:"name"`
	Size       int64  `json:"size"`
	MIME       string `json:"mime"`
	Purpose    string `json:"purpose"`
	ScanStatus string `json:"scan_status"`
	Width      *int   `json:"width"`
	Height     *int   `json:"height"`
	CreatedAt  string `json:"created_at"`
}

// FilePage 是后台文件库分页。
type FilePage struct {
	List     []FileObject `json:"list"`
	Total    int          `json:"total"`
	Page     int          `json:"page"`
	PageSize int          `json:"page_size"`
}

// PresignRequest 是申请直传签名的请求。
type PresignRequest struct {
	Filename string `json:"filename"`
	Size     int64  `json:"size"`
	MIME     string `json:"mime"`
	Purpose  string `json:"purpose"`
}

// PresignResult 是直传签名结果。
type PresignResult struct {
	FileID    int64             `json:"file_id"`
	UploadURL string            `json:"upload_url"`
	Method    string            `json:"method"`
	Headers   map[string]string `json:"headers"`
	ExpiresAt string            `json:"expires_at"`
}
