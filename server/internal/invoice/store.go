package invoice

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"time"

	"recruit/server/internal/storage"
)

// Store 把开票文件写入对象存储。key 带随机后缀，URL 作为不可猜测的访问地址。
type Store struct {
	driver storage.Driver
}

// NewStore 使用 UPLOAD_ROOT 指定的本地目录（与文件域一致）。
func NewStore() *Store {
	return &Store{driver: storage.NewLocal(os.Getenv("UPLOAD_ROOT"))}
}

// NewStoreWithDriver 允许测试或对象存储驱动注入。
func NewStoreWithDriver(driver storage.Driver) *Store {
	if driver == nil {
		return NewStore()
	}
	return &Store{driver: driver}
}

// Save 写入 PDF 并返回可直接访问的 URL。
func (s *Store) Save(ctx context.Context, invoiceID int64, data []byte) (string, error) {
	key, err := objectKey(invoiceID)
	if err != nil {
		return "", err
	}
	if err = s.driver.Put(ctx, key, bytes.NewReader(data), int64(len(data)), "application/pdf"); err != nil {
		return "", fmt.Errorf("store invoice file: %w", err)
	}
	return s.driver.URL(key), nil
}

func objectKey(invoiceID int64) (string, error) {
	var random [8]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", fmt.Errorf("generate invoice file key: %w", err)
	}
	return fmt.Sprintf("invoices/%s/%d-%s.pdf",
		time.Now().UTC().Format("200601"), invoiceID, hex.EncodeToString(random[:])), nil
}
