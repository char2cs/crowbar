import { useEffect, useState, type ReactNode } from 'react'
import { Badge } from '@/components/ui/badge/badge'
import { Button } from '@/components/ui/button/button'
import { getDescriptorReports } from '@/features/agent/api/provider/agent-providers-api'
import {
  isBlockedCustom,
  type DescriptorReport,
} from '@/features/agent/api/provider/descriptor-report'
import type { RemovalTarget } from '@/features/settings/types/removal-target'

const LOADING = 'loading'
const FAILED = 'failed'
const READY = 'ready'
const ERROR = 'error'

type Load =
  | { state: typeof LOADING }
  | { state: typeof FAILED }
  | { state: typeof READY; reports: DescriptorReport[] }

type Finding = DescriptorReport['findings'][number]

function useDescriptorLoad(): Load {
  const [load, setLoad] = useState<Load>({ state: LOADING })
  useEffect(() => {
    const controller = new AbortController()
    const settle = (next: Load) => controller.signal.aborted || setLoad(next)
    void getDescriptorReports().then(
      (reports) => settle({ state: READY, reports }),
      () => settle({ state: FAILED }),
    )
    return () => controller.abort()
  }, [])
  return load
}

type Remove = (target: RemovalTarget) => void

function LoadStatus({ load, onRemove }: { load: Load; onRemove: Remove }) {
  if (load.state === LOADING) {
    return <p className="ui-font ui-text-sm text-muted-foreground">Checking descriptors…</p>
  }
  if (load.state === FAILED) {
    return (
      <p className="ui-font ui-text-sm text-muted-foreground">
        Crowbar could not check the descriptors — it could not reach the daemon.
      </p>
    )
  }
  return <ReportRows reports={load.reports} onRemove={onRemove} />
}

function ReportRows({ reports, onRemove }: { reports: DescriptorReport[]; onRemove: Remove }) {
  return reports.map((report) => (
    <DescriptorReportRow key={report.id} report={report} onRemove={onRemove} />
  ))
}

function ChecksSection({ children }: { children: ReactNode }) {
  return (
    <div data-testid="descriptor-status" className="space-y-2 px-1 pt-3">
      <h4 className="ui-font ui-text-sm font-medium text-foreground">Descriptor checks</h4>
      {children}
    </div>
  )
}

export function DescriptorStatus({ onRemove }: { onRemove: Remove }) {
  const load = useDescriptorLoad()
  return (
    <ChecksSection>
      <LoadStatus load={load} onRemove={onRemove} />
    </ChecksSection>
  )
}

export function DescriptorChecks(props: { reports: DescriptorReport[]; onRemove: Remove }) {
  return (
    <ChecksSection>
      <ReportRows {...props} />
    </ChecksSection>
  )
}

function ReportBadge({
  report,
  errors,
  warnings,
}: {
  report: DescriptorReport
  errors: number
  warnings: number
}) {
  if (report.fellBack) return <Badge variant="warning">Override refused — using shipped</Badge>
  if (errors > 0) return <Badge variant="error">Blocked</Badge>
  if (warnings === 0) return <Badge variant="success">OK</Badge>
  return (
    <Badge variant="warning">
      {warnings} {warnings === 1 ? 'warning' : 'warnings'}
    </Badge>
  )
}

function FindingRow({ finding }: { finding: Finding }) {
  const severityClass =
    finding.severity === ERROR ? 'text-destructive-foreground dark:text-destructive' : ''
  return (
    <li className="ui-font ui-text-xs text-muted-foreground">
      <span className={severityClass}>{finding.severity}</span> <code>{finding.rule}</code> at{' '}
      <code>{finding.path || '(document)'}</code>
      {finding.line > 0 && ` line ${finding.line}`}: {finding.message}
      {finding.hint && <span className="block pl-3">Fix: {finding.hint}</span>}
    </li>
  )
}

function FindingList({ findings }: { findings: Finding[] }) {
  return (
    <ul className="space-y-1 pl-3">
      {findings.map((f) => (
        <FindingRow key={`${f.rule}:${f.path}:${f.line}`} finding={f} />
      ))}
    </ul>
  )
}

function DescriptorReportRow({ report, onRemove }: { report: DescriptorReport; onRemove: Remove }) {
  const errors = report.findings.filter((f) => f.severity === ERROR).length
  const warnings = report.findings.length - errors
  return (
    <div data-testid={`descriptor-${report.id}`} className="space-y-1">
      <div className="flex items-center gap-2">
        <span className="ui-font ui-text-sm text-foreground">{report.id}</span>
        <span className="ui-font ui-text-xs truncate text-muted-foreground">
          {report.source ?? 'shipped'}
        </span>
        <ReportBadge report={report} errors={errors} warnings={warnings} />
        {isBlockedCustom(report) && (
          <Button
            size="xs"
            variant="outline"
            aria-label={`Remove ${report.id}`}
            onClick={() => onRemove({ id: report.id, name: report.id })}
          >
            Remove
          </Button>
        )}
      </div>
      {report.findings.length > 0 && <FindingList findings={report.findings} />}
    </div>
  )
}
