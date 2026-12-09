export function downloadCsv(filename: string, rows: Record<string, unknown>[], headers?: Record<string, string>): void {
  if (!rows.length) return
  const keys = Object.keys(headers ?? rows[0])
  const title = keys.map((key) => headers?.[key] ?? key)
  const escape = (value: unknown) => {
    const text = value === null || value === undefined ? '' : String(value)
    return `"${text.replace(/"/g, '""')}"`
  }
  const lines = [title.map(escape).join(','), ...rows.map((row) => keys.map((key) => escape(row[key])).join(','))]
  const blob = new Blob([`\ufeff${lines.join('\r\n')}`], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = filename
  anchor.click()
  URL.revokeObjectURL(url)
}
