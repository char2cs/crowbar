const MS_PER_MINUTE = 60_000

const MINUTES_PER_HOUR = 60

const HOURS_PER_DAY = 24

const DAYS_PER_WEEK = 7

const UNKNOWN_DATE = 'unknown'

const dateFormatter = new Intl.DateTimeFormat('en-US')

export function formatRelativeDate(dateString: string | Date): string {
  const date = new Date(dateString)
  if (Number.isNaN(date.getTime())) {
    return typeof dateString === 'string' ? dateString : UNKNOWN_DATE
  }
  const minutes = Math.floor((Date.now() - date.getTime()) / MS_PER_MINUTE)
  const hours = Math.floor(minutes / MINUTES_PER_HOUR)
  const days = Math.floor(hours / HOURS_PER_DAY)
  if (minutes < 1) return 'just now'
  if (minutes < MINUTES_PER_HOUR) return `${minutes}m ago`
  if (hours < HOURS_PER_DAY) return `${hours}h ago`
  if (days === 1) return 'yesterday'
  if (days < DAYS_PER_WEEK) return `${days}d ago`
  return dateFormatter.format(date)
}
