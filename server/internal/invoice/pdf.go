// Package invoice 负责开票文件的生成与存储。
//
// 正式电子发票由税务服务商开具，本包生成的是一份系统开票凭证：
// 内容取自 `invoice_request` 与关联订单，A4 单页，中文使用 PDF 预定义
// CJK 字体 STSong-Light（UniGB-UCS2-H），不依赖嵌入字体或外部服务。
package invoice

import (
	"bytes"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"
)

const (
	pageWidth  = 595
	pageHeight = 842
	marginX    = 56

	titleSize = 20
	labelSize = 11
	valueSize = 11
)

// Document 是一份开票凭证所需的展示数据。
type Document struct {
	InvoiceNo   string
	Title       string
	TaxNo       string
	Email       string
	Type        string
	CompanyName string
	AmountCent  int64
	OrderIDs    []int64
	IssuedAt    string
	Remark      string
}

// Render 生成 A4 单页 PDF。字段为空时输出占位符「—」，不报错。
func Render(doc Document) ([]byte, error) {
	var content strings.Builder
	y := float64(pageHeight - 90)

	title := "电子发票（系统生成）"
	content.WriteString(textAt(pageWidth/2-float64(textWidth(title, titleSize))/2, y, titleSize, title))
	y -= 22
	subtitle := "开票凭证 · 正式税务发票以服务商开具文件为准"
	content.WriteString(textAt(pageWidth/2-float64(textWidth(subtitle, 9))/2, y, 9, subtitle))
	y -= 28
	content.WriteString(rule(marginX, y, pageWidth-marginX))
	y -= 30

	rows := [][2]string{
		{"发票号码", orDash(doc.InvoiceNo)},
		{"开票日期", orDash(doc.IssuedAt)},
		{"购买方名称", orDash(doc.CompanyName)},
		{"发票抬头", orDash(doc.Title)},
		{"纳税人识别号", orDash(doc.TaxNo)},
		{"发票类型", typeLabel(doc.Type)},
		{"价税合计", formatAmount(doc.AmountCent)},
		{"关联订单", orderLabel(doc.OrderIDs)},
		{"接收邮箱", orDash(doc.Email)},
	}
	for _, row := range rows {
		content.WriteString(textAt(marginX, y, labelSize, row[0]+"："))
		for index, line := range wrap(row[1], pageWidth-marginX*2-textWidth(row[0]+"：", labelSize), valueSize) {
			if index == 0 {
				content.WriteString(textAt(marginX+110, y, valueSize, line))
				continue
			}
			y -= 18
			content.WriteString(textAt(marginX+110, y, valueSize, line))
		}
		y -= 26
	}

	if strings.TrimSpace(doc.Remark) != "" {
		content.WriteString(textAt(marginX, y, labelSize, "备注："))
		y -= 18
		for _, line := range wrap(doc.Remark, pageWidth-marginX*2, valueSize) {
			content.WriteString(textAt(marginX, y, valueSize, line))
			y -= 18
		}
	}

	content.WriteString(rule(marginX, 120, pageWidth-marginX))
	content.WriteString(textAt(marginX, 100, 9, "本文件由招聘 SaaS 系统根据开票申请自动生成，可用于对账与报销审核。"))
	content.WriteString(textAt(marginX, 84, 9, "如需增值税专用发票，请联系平台财务或等待电子发票服务商开具正式文件。"))
	content.WriteString(textAt(marginX, 64, 9, "生成时间："+time.Now().UTC().Format("2006-01-02 15:04:05")+" UTC"))

	return assemble(content.String()), nil
}

// assemble 拼接 PDF 对象、交叉引用表与 trailer。
func assemble(content string) []byte {
	var buffer bytes.Buffer
	offsets := make([]int, 0, 8)
	buffer.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")

	writeObject := func(body string) {
		offsets = append(offsets, buffer.Len())
		buffer.WriteString(body)
	}

	writeObject("1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")
	writeObject("2 0 obj\n<< /Type /Pages /Kids [3 0 R] /Count 1 >>\nendobj\n")
	writeObject(fmt.Sprintf(
		"3 0 obj\n<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %d %d] /Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>\nendobj\n",
		pageWidth, pageHeight))
	stream := content
	writeObject(fmt.Sprintf("4 0 obj\n<< /Length %d >>\nstream\n%s\nendstream\nendobj\n", len(stream), stream))
	writeObject("5 0 obj\n<< /Type /Font /Subtype /Type0 /BaseFont /STSong-Light /Encoding /UniGB-UCS2-H /DescendantFonts [6 0 R] >>\nendobj\n")
	writeObject("6 0 obj\n<< /Type /Font /Subtype /CIDFontType0 /BaseFont /STSong-Light /CIDSystemInfo << /Registry (Adobe) /Ordering (GB1) /Supplement 4 >> /FontDescriptor 7 0 R /DW 1000 >>\nendobj\n")
	writeObject("7 0 obj\n<< /Type /FontDescriptor /FontName /STSong-Light /Flags 6 /FontBBox [-25 -254 1000 880] /ItalicAngle 0 /Ascent 880 /Descent -120 /CapHeight 880 /StemV 93 >>\nendobj\n")

	xref := buffer.Len()
	fmt.Fprintf(&buffer, "xref\n0 %d\n", len(offsets)+1)
	buffer.WriteString("0000000000 65535 f \n")
	for _, offset := range offsets {
		fmt.Fprintf(&buffer, "%010d 00000 n \n", offset)
	}
	fmt.Fprintf(&buffer, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets)+1, xref)
	return buffer.Bytes()
}

// textAt 生成一段绝对定位文本；中文按 UCS-2 大端十六进制编码，避免转义问题。
func textAt(x, y float64, size int, text string) string {
	if text == "" {
		return ""
	}
	return fmt.Sprintf("BT /F1 %d Tf 1 0 0 1 %.2f %.2f Tm <%s> Tj ET\n",
		size, x, float64(pageHeight)-y, ucs2Hex(text))
}

func rule(x1 int, y float64, x2 int) string {
	base := float64(pageHeight) - y
	return fmt.Sprintf("%.2f %.2f m %.2f %.2f l S\n", float64(x1), base, float64(x2), base)
}

// ucs2Hex 把文本编码为 UTF-16BE 十六进制串；非 BMP 字符用「?」代替。
func ucs2Hex(text string) string {
	units := utf16.Encode([]rune(text))
	var builder strings.Builder
	builder.Grow(len(units) * 4)
	for _, unit := range units {
		builder.WriteString(fmt.Sprintf("%04X", unit))
	}
	return builder.String()
}

// textWidth 估算显示宽度：全角字符按 1em，半角按 0.5em。
func textWidth(text string, size int) float64 {
	var width float64
	for _, char := range text {
		if char < 0x80 {
			width += float64(size) * 0.5
			continue
		}
		width += float64(size)
	}
	return width
}

// wrap 按可用宽度折行，保留原有换行。
func wrap(text string, limit float64, size int) []string {
	if limit <= 0 {
		return []string{text}
	}
	lines := make([]string, 0, 2)
	for _, paragraph := range strings.Split(text, "\n") {
		var line strings.Builder
		var width float64
		for _, char := range paragraph {
			charWidth := float64(size) * 0.5
			if char >= 0x80 {
				charWidth = float64(size)
			}
			if width+charWidth > limit && line.Len() > 0 {
				lines = append(lines, line.String())
				line.Reset()
				width = 0
			}
			line.WriteRune(char)
			width += charWidth
		}
		lines = append(lines, line.String())
	}
	if len(lines) == 0 {
		lines = append(lines, "")
	}
	return lines
}

func orDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "—"
	}
	return strings.TrimSpace(value)
}

func typeLabel(value string) string {
	switch strings.TrimSpace(value) {
	case "vat_normal":
		return "增值税普通发票"
	case "vat_special":
		return "增值税专用发票"
	}
	return orDash(value)
}

func formatAmount(cent int64) string {
	if cent < 0 {
		cent = 0
	}
	return "¥" + strconv.FormatFloat(math.Round(float64(cent))/100, 'f', 2, 64)
}

func orderLabel(ids []int64) string {
	if len(ids) == 0 {
		return "—"
	}
	parts := make([]string, 0, len(ids))
	for _, id := range ids {
		parts = append(parts, "订单#"+strconv.FormatInt(id, 10))
	}
	return strings.Join(parts, "、")
}
