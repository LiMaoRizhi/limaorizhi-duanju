import dayjs from 'dayjs'

export function formatTime(value?: string | null, fmt = 'YYYY-MM-DD HH:mm'): string {
  if (!value) return '-'
  const d = dayjs(value)
  return d.isValid() ? d.format(fmt) : '-'
}

export function formatDate(value?: string | null): string {
  return formatTime(value, 'YYYY-MM-DD')
}

export function formatFileSize(bytes: number): string {
  if (bytes == null || isNaN(bytes)) return '-'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  if (bytes < 1024 * 1024 * 1024) return `${(bytes / 1024 / 1024).toFixed(1)} MB`
  return `${(bytes / 1024 / 1024 / 1024).toFixed(2)} GB`
}

export function formatDuration(seconds: number): string {
  if (seconds == null || isNaN(seconds)) return '-'
  const totalSec = Math.floor(seconds)
  if (totalSec < 60) return `${totalSec}秒`
  const m = Math.floor(totalSec / 60)
  const s = totalSec % 60
  if (m < 60) return `${m}分${s.toString().padStart(2, '0')}秒`
  const h = Math.floor(m / 60)
  return `${h}时${(m % 60).toString().padStart(2, '0')}分`
}

export function formatNumber(n: number): string {
  if (n === null || n === undefined) return '0'
  if (n < 10000) return n.toString()
  if (n < 100000000) return `${(n / 10000).toFixed(1)}万`
  return `${(n / 100000000).toFixed(2)}亿`
}

export function formatPrice(price?: string | number | null): string {
  if (price === null || price === undefined || price === '') return '0.00'
  const n = typeof price === 'string' ? parseFloat(price) : price
  if (isNaN(n)) return '0.00'
  return n.toFixed(2)
}
