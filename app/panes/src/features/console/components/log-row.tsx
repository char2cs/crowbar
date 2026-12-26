import { memo } from 'react'
import { formatLogTime, jsonLines } from '@/features/console/lib/record/frames'
import type { FieldKind } from '@/features/console/lib/record/field-kind'
import type { LogLevel } from '@/features/console/lib/record/log-level'
import type { LogRecord } from '@/features/console/lib/record/log-record'
import { cn } from '@/lib/styling/class-names'

const TONE = {
  muted: 'text-muted-foreground',
  info: 'text-info',
  warning: 'text-warning',
  danger: 'text-destructive',
  code: 'text-code-foreground',
  success: 'text-success',
}

const LEVEL_CLASS: Record<LogLevel, string> = {
  debug: TONE.muted,
  info: TONE.info,
  warn: TONE.warning,
  error: TONE.danger,
}

const MESSAGE_CLASS: Record<LogLevel, string> = {
  debug: '',
  info: '',
  warn: TONE.warning,
  error: TONE.danger,
}

const FIELD_CLASS: Record<FieldKind, string> = {
  text: TONE.code,
  number: TONE.info,
  duration: TONE.info,
  bool: TONE.success,
  path: `${TONE.code} underline decoration-border underline-offset-2`,
  error: TONE.danger,
}

interface LogRowProps {
  id: number
  record: LogRecord
  expanded: boolean
  onToggle: (id: number) => void
}

export const LogRow = memo(function LogRow({ id, record, expanded, onToggle }: LogRowProps) {
  return (
    <div data-slot="log-row" data-level={record.level}>
      <button
        type="button"
        aria-expanded={expanded}
        onClick={() => onToggle(id)}
        className={cn(
          'text-code-foreground hover:bg-muted focus-visible:bg-muted grid w-full cursor-pointer grid-cols-[88px_44px_minmax(0,1fr)] gap-x-2.5 px-4 py-[3px] text-left font-mono text-xs leading-[18px] outline-none',
          expanded && 'bg-muted',
        )}
      >
        <span className="text-muted-foreground">{formatLogTime(record.iso)}</span>
        <span className={cn('font-semibold tracking-[0.04em]', LEVEL_CLASS[record.level])}>
          {record.level.toUpperCase()}
        </span>
        <span className="[overflow-wrap:anywhere]">
          <span className={MESSAGE_CLASS[record.level]}>{record.msg}</span>
          {record.fields.map((field) => (
            <span key={field.key} className="ml-2.5 inline-block">
              <span className="text-muted-foreground after:content-['=']">{field.key}</span>
              <span className={FIELD_CLASS[field.kind]}>{field.value}</span>
            </span>
          ))}
        </span>
      </button>
      {expanded && <JsonView record={record} />}
    </div>
  )
})

function JsonView({ record }: { record: LogRecord }) {
  const lines = jsonLines(record)
  return (
    <div
      data-slot="log-json"
      className="bg-muted text-muted-foreground py-1.5 pr-4 pl-[168px] font-mono text-xs leading-[18px]"
    >
      <div>{'{'}</div>
      {lines.map((line, i) => (
        <div key={line.key} className="pl-4">
          <span>&quot;{line.key}&quot;</span>
          <span>: </span>
          <span className={FIELD_CLASS[line.kind]}>{line.value}</span>
          {i < lines.length - 1 && <span>,</span>}
        </div>
      ))}
      <div>{'}'}</div>
    </div>
  )
}
