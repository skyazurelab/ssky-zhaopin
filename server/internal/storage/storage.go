// Package storage 抽象文件对象的存储驱动。
//
// 本期只实现 local，oss 驱动留待对象存储接入；接口固定为 Put/Open/Delete/URL/Sign，
// 业务层不得直接操作文件系统。
package storage

import (
	"context"
	"io"
	"time"
)

// Driver 是文件存储驱动。
type Driver interface {
	// Put 写入对象。size 必须与实际字节数一致。
	Put(ctx context.Context, key string, r io.Reader, size int64, mime string) error
	// Open 打开对象读取流。
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	// Delete 删除对象；对象不存在时视为成功。
	Delete(ctx context.Context, key string) error
	// URL 返回对象的可访问地址。
	URL(key string) string
	// Sign 签发直传地址。expires 为有效期，headers 为客户端必须原样携带的请求头。
	Sign(ctx context.Context, key string, expires time.Duration, headers map[string]string) (url, method string, signedHeaders map[string]string, err error)
}
