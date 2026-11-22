package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"
)

// Local 是本地文件系统驱动。根目录按 UPLOAD_ROOT 配置，缺省 data/uploads。
type Local struct {
	root string
}

// NewLocal 创建 local 驱动。root 为空时读取 UPLOAD_ROOT，仍未配置则使用 data/uploads。
func NewLocal(root string) *Local {
	root = strings.TrimSpace(root)
	if root == "" {
		root = strings.TrimSpace(os.Getenv("UPLOAD_ROOT"))
	}
	if root == "" {
		root = filepath.Join("data", "uploads")
	}
	if absolute, err := filepath.Abs(root); err == nil {
		root = absolute
	}
	return &Local{root: filepath.Clean(root)}
}

// Put 以临时文件 + rename 的方式原子写入对象，避免读到半截文件。
func (l *Local) Put(ctx context.Context, key string, r io.Reader, size int64, mimeType string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if r == nil {
		return errors.New("storage: nil reader")
	}
	if size < 0 {
		return errors.New("storage: size must not be negative")
	}
	destination, err := l.resolve(key)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(destination), 0o755); err != nil {
		return fmt.Errorf("storage: create directory: %w", err)
	}

	temporary, err := os.CreateTemp(filepath.Dir(destination), ".upload-*")
	if err != nil {
		return fmt.Errorf("storage: create temp file: %w", err)
	}
	temporaryName := temporary.Name()
	committed := false
	defer func() {
		if !committed {
			_ = temporary.Close()
			_ = os.Remove(temporaryName)
		}
	}()

	written, err := io.Copy(temporary, io.LimitReader(r, size+1))
	if err != nil {
		return fmt.Errorf("storage: write object: %w", err)
	}
	if written != size {
		return fmt.Errorf("storage: size mismatch: got %d, want %d", written, size)
	}
	// mime 仅作驱动契约的一部分，local 不需要额外落盘。
	_ = mimeType
	if err = temporary.Sync(); err != nil {
		return fmt.Errorf("storage: sync object: %w", err)
	}
	if err = temporary.Chmod(0o644); err != nil {
		return fmt.Errorf("storage: chmod object: %w", err)
	}
	if err = temporary.Close(); err != nil {
		return fmt.Errorf("storage: close object: %w", err)
	}
	if err = os.Rename(temporaryName, destination); err != nil {
		return fmt.Errorf("storage: commit object: %w", err)
	}
	committed = true
	return nil
}

// Open 打开对象。
func (l *Local) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	target, err := l.resolve(key)
	if err != nil {
		return nil, err
	}
	return os.Open(target)
}

// Delete 删除对象；对象不存在时视为成功。
func (l *Local) Delete(ctx context.Context, key string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	target, err := l.resolve(key)
	if err != nil {
		return err
	}
	if err = os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// URL 返回内容读取地址。每个路径段单独转义，保留对象 key 的目录结构。
func (l *Local) URL(key string) string {
	return "/files/v1/content/" + escapeKey(key)
}

// Sign 签发 local 直传地址。服务层会把该地址替换为带 file_id 的
// /files/v1/local-uploads/{id}，这里的返回值仍保持接口语义完整。
func (l *Local) Sign(_ context.Context, key string, _ time.Duration, headers map[string]string) (string, string, map[string]string, error) {
	return "/files/v1/local-uploads/" + escapeKey(key), http.MethodPut, cloneHeaders(headers), nil
}

func (l *Local) resolve(key string) (string, error) {
	key = strings.TrimSpace(strings.TrimPrefix(key, "/"))
	if key == "" || strings.Contains(key, `\`) {
		return "", errors.New("storage: invalid object key")
	}
	for _, segment := range strings.Split(key, "/") {
		if segment == "" || segment == "." || segment == ".." {
			return "", errors.New("storage: invalid object key")
		}
	}
	target := filepath.Join(l.root, filepath.FromSlash(path.Clean(key)))
	relative, err := filepath.Rel(l.root, target)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", errors.New("storage: object key escapes root")
	}
	return target, nil
}

func escapeKey(key string) string {
	segments := strings.Split(strings.Trim(strings.TrimSpace(key), "/"), "/")
	for index, segment := range segments {
		segments[index] = url.PathEscape(segment)
	}
	return strings.Join(segments, "/")
}

func cloneHeaders(headers map[string]string) map[string]string {
	copied := make(map[string]string, len(headers))
	for key, value := range headers {
		copied[key] = value
	}
	return copied
}
