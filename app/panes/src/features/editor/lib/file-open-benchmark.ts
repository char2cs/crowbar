import { logger } from './logger'
import { frontendTrace } from '@/lib/diagnostic/frontend-trace'

interface FileOpenBenchmarkSession {
  path: string
  startedAt: number
  marks: Array<{
    label: string
    at: number
    detail?: string
  }>
}

interface FileOpenBenchmarkMeta {
  lineCount?: number
  contentLength?: number
  fileType?: string
  largeContentMode?: boolean
}

const DEV_ENABLED = import.meta.env.DEV
const BUILD_ENABLED = import.meta.env.VITE_FILE_OPEN_BENCHMARK === '1'
const MS_PER_SECOND = 1000
const ROUND_HUNDREDTHS = 100
const UNKNOWN = 'unknown'
const ERROR_THRESHOLD_MS = 800
const WARN_THRESHOLD_MS = 250
const STORAGE_KEY = 'crowbar:file-open-benchmark'

function now(): number {
  return performance.now()
}

function isEnabled(): boolean {
  if (DEV_ENABLED || BUILD_ENABLED) return true

  try {
    return localStorage.getItem(STORAGE_KEY) === '1'
  } catch {
    return false
  }
}

function formatDuration(duration: number): string {
  return `${duration.toFixed(1)}ms`
}

function shortPath(path: string): string {
  const normalized = path.replace(/[\\/]+$/, '')
  const parts = normalized.split(/[\\/]/)
  return parts[parts.length - 1] || path
}

function getFileType(path: string): string {
  const fileName = shortPath(path)
  const extension = fileName.includes('.') ? fileName.split('.').pop() : ''
  return extension?.toLowerCase() || 'none'
}

function pushMark(session: FileOpenBenchmarkSession, label: string, detail?: string): void {
  session.marks.push({
    label,
    at: now(),
    detail,
  })
}

interface Phase {
  label: string
  duration: number
  detail?: string
}

function phasesOf(session: FileOpenBenchmarkSession): Phase[] {
  const boundaries = [session.startedAt, ...session.marks.map((mark) => mark.at)]
  return session.marks.map((mark, index) => ({
    label: mark.label,
    duration: mark.at - (boundaries[index] ?? session.startedAt),
    detail: mark.detail,
  }))
}

function describePhase(phase: Phase): string {
  const detail = phase.detail ? ` (${phase.detail})` : ''
  return `${phase.label}=${formatDuration(phase.duration)}${detail}`
}

function summarize(session: FileOpenBenchmarkSession) {
  const phases = phasesOf(session)
  const lastAt = session.marks.at(-1)?.at ?? session.startedAt
  const total = lastAt - session.startedAt
  const described = phases.map(describePhase).join(' | ')
  return {
    phases,
    total,
    text: `${shortPath(session.path)} ${described} | total=${formatDuration(total)}`,
  }
}

function getBenchmarkLevel(total: number): 'info' | 'warn' | 'error' {
  if (total >= ERROR_THRESHOLD_MS) return 'error'
  if (total >= WARN_THRESHOLD_MS) return 'warn'
  return 'info'
}

function roundTo(value: number, factor: number): number {
  return Math.round(value * factor) / factor
}

function tracePhase(phase: Phase) {
  return {
    label: phase.label,
    durationMs: roundTo(phase.duration, ROUND_HUNDREDTHS),
    detail: phase.detail ?? null,
  }
}

function reportFinished(
  path: string,
  summary: ReturnType<typeof summarize>,
  meta: FileOpenBenchmarkMeta,
): void {
  const seconds = summary.total / MS_PER_SECOND
  const fileType = meta.fileType ?? getFileType(path)
  logger.info('FileOpenBenchmark', summary.text)
  logger.metric(
    `crowbar:file-open file=${shortPath(path)} type=${fileType} lines=${meta.lineCount ?? UNKNOWN} seconds=${seconds.toFixed(3)} chars=${meta.contentLength ?? UNKNOWN} large=${meta.largeContentMode ?? UNKNOWN}`,
  )
  frontendTrace(getBenchmarkLevel(summary.total), 'bench:file-open', shortPath(path), {
    totalMs: roundTo(summary.total, ROUND_HUNDREDTHS),
    seconds: roundTo(seconds, MS_PER_SECOND),
    lineCount: meta.lineCount ?? null,
    contentLength: meta.contentLength ?? null,
    fileType,
    largeContentMode: meta.largeContentMode ?? null,
    phases: summary.phases.map(tracePhase),
  })
}

class FileOpenBenchmark {
  private readonly sessions = new Map<string, FileOpenBenchmarkSession>()

  ensureStarted(path: string, detail?: string): void {
    if (!isEnabled()) return

    if (this.sessions.has(path)) return

    this.sessions.set(path, {
      path,
      startedAt: now(),
      marks: detail ? [{ label: 'start', at: now(), detail }] : [],
    })
  }

  start(path: string, detail?: string): void {
    if (!isEnabled()) return

    this.sessions.delete(path)
    this.ensureStarted(path, detail)
  }

  mark(path: string, label: string, detail?: string): void {
    if (!isEnabled()) return

    const session = this.sessions.get(path)
    if (!session) return

    pushMark(session, label, detail)
  }

  finish(path: string, label = 'done', detail?: string, meta: FileOpenBenchmarkMeta = {}): void {
    if (!isEnabled()) return

    const session = this.sessions.get(path)
    if (!session) return

    pushMark(session, label, detail)
    reportFinished(path, summarize(session), meta)
    this.sessions.delete(path)
  }

  cancel(path: string, reason = 'cancelled'): void {
    if (!isEnabled()) return

    const session = this.sessions.get(path)
    if (!session) return

    pushMark(session, reason)
    logger.debug('FileOpenBenchmark', `${path} -> ${summarize(session).text}`)
    this.sessions.delete(path)
  }

  has(path: string): boolean {
    return this.sessions.has(path)
  }
}

function createFileOpenBenchmark(): FileOpenBenchmark {
  return new FileOpenBenchmark()
}

export const fileOpenBenchmark = createFileOpenBenchmark()
