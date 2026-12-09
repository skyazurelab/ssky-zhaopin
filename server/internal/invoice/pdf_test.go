package invoice

import (
	"bytes"
	"strings"
	"testing"
)

func sampleDocument() Document {
	return Document{
		InvoiceNo:   "26330100000123456789",
		Title:       "杭州示例科技有限公司",
		TaxNo:       "91330100MA2XXXXXXX",
		Email:       "finance@example.com",
		Type:        "vat_normal",
		CompanyName: "杭州示例科技有限公司",
		AmountCent:  129900,
		OrderIDs:    []int64{11, 12},
		IssuedAt:    "2026-12-08 02:00:00",
		Remark:      "季度套餐续费",
	}
}

func TestRenderProducesPDF(t *testing.T) {
	data, err := Render(sampleDocument())
	if err != nil {
		t.Fatalf("render: %v", err)
	}
	if !bytes.HasPrefix(data, []byte("%PDF-1.4")) {
		t.Fatalf("pdf header = %q", data[:8])
	}
	if !bytes.HasSuffix(data, []byte("%%EOF\n")) {
		t.Fatalf("pdf should end with EOF marker")
	}
	text := string(data)
	for _, want := range []string{
		"/BaseFont /STSong-Light",
		"/Encoding /UniGB-UCS2-H",
		"/Type /Page",
		"startxref",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("pdf missing %q", want)
		}
	}
	// 「发票」的 UTF-16BE 编码，确认中文进入内容流。
	if !strings.Contains(text, "53D17968") {
		t.Fatalf("pdf content should contain UTF-16BE text")
	}
	// 「¥1,299.00」用 ¥ 与数字拼接，编码应覆盖金额。
	if !strings.Contains(text, "00A5") {
		t.Fatalf("pdf content should contain amount currency sign")
	}
}

func TestRenderHandlesEmptyDocument(t *testing.T) {
	data, err := Render(Document{})
	if err != nil {
		t.Fatalf("render empty: %v", err)
	}
	if len(data) < 500 {
		t.Fatalf("pdf too small: %d bytes", len(data))
	}
	// 空字段以占位符「—」（U+2014）呈现。
	if !bytes.Contains(data, []byte("2014")) {
		t.Fatalf("empty document should render dash placeholder")
	}
}

func TestWrapKeepsParagraphs(t *testing.T) {
	lines := wrap("第一行\n第二行", 40, 10)
	if len(lines) != 2 || lines[0] != "第一行" || lines[1] != "第二行" {
		t.Fatalf("wrap = %#v", lines)
	}
}
