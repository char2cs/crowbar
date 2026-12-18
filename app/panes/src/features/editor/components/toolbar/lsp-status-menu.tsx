import { useEffect, useRef, useState, type RefObject } from 'react'
import { Lightning as Zap, LightningSlash as ZapOff } from '@phosphor-icons/react'
import { LspClient } from '@/features/editor/lsp/client/lsp-client'
import type { LspServerStatus } from '@/features/editor/lsp/client/lsp-server-status'
import { getLanguageIdFromPath } from '@/features/editor/lib/grammar/language-id'
import { documentText } from '@/features/editor/documents/model/document-text'
import { workspaceRef } from '@/lib/api/document/documents'
import { Button } from '@/components/ui/button/button'
import { buttonVariants } from '@/components/ui/button/button-variants'
import { Dropdown } from '@/components/ui/dropdown/dropdown'
import { cn } from '@/lib/styling/class-names'
import { report } from '@/lib/errors/report'

const BUTTON_TYPE = 'button'
const RUNNING = 'running'
const GHOST = 'ghost'
const actionButtonClass = cn(buttonVariants({ variant: GHOST }), 'rounded text-muted-foreground')

function describe(status: LspServerStatus | null): { title: string; detail?: string } {
  const server = status?.command ? `${status.command}` : 'Language server'
  switch (status?.state) {
    case RUNNING:
      return { title: `${server} running` }
    case 'stopped':
      return { title: `${server} not running`, detail: 'It starts when a file opens.' }
    case 'notInstalled':
      return {
        title: `${server} not installed`,
        detail: `Install ${server} on your PATH to get completions, hover and diagnostics.`,
      }
    case 'unsupported':
      return { title: 'No language server for this file type' }
    default:
      return { title: 'Language server status unavailable' }
  }
}

function watchOpened(workspaceId: string, path: string, onOpened: () => void): () => void {
  return LspClient.getInstance().onDocumentOpened((openedWsId, openedPath) => {
    if (openedWsId === workspaceId && openedPath === path) onOpened()
  })
}

function followStatus(
  workspaceId: string,
  path: string,
  setStatus: (status: LspServerStatus | null) => void,
): () => void {
  let cancelled = false
  LspClient.getInstance()
    .status(workspaceId, path)
    .then((next) => {
      if (!cancelled) setStatus(next)
    })
    .catch(() => {
      if (!cancelled) setStatus(null)
    })
  return () => {
    cancelled = true
  }
}

interface ActionSinks {
  setBusy: (busy: boolean) => void
  setStatus: (status: LspServerStatus | null) => void
  refresh: () => void
}

async function runAction(
  action: () => Promise<LspServerStatus | null | void>,
  sinks: ActionSinks,
): Promise<void> {
  sinks.setBusy(true)
  try {
    const next = await action()
    if (next) sinks.setStatus(next)
    sinks.refresh()
  } catch (error) {
    report(error, { action: 'Language server action failed' })
  } finally {
    sinks.setBusy(false)
  }
}

async function reopenDocument(workspaceId: string, path: string): Promise<void> {
  const content = documentText(workspaceRef(workspaceId, path)) ?? ''
  const languageId = getLanguageIdFromPath(path) ?? 'plaintext'
  await LspClient.getInstance().reopen(workspaceId, path, content, languageId)
}

function useLspStatus({
  workspaceId,
  path,
  isOpen,
}: {
  workspaceId: string
  path: string
  isOpen: boolean
}) {
  const [status, setStatus] = useState<LspServerStatus | null>(null)
  const [busy, setBusy] = useState(false)
  const [revision, setRevision] = useState(0)
  const refresh = () => setRevision((r) => r + 1)
  const sinks = { setBusy, setStatus, refresh }

  useEffect(
    () => watchOpened(workspaceId, path, () => setRevision((r) => r + 1)),
    [workspaceId, path],
  )
  useEffect(() => followStatus(workspaceId, path, setStatus), [workspaceId, path, isOpen, revision])

  const restart = () => runAction(() => LspClient.getInstance().restart(workspaceId, path), sinks)
  const start = () => runAction(() => reopenDocument(workspaceId, path), sinks)
  return { status, busy, restart, start }
}

interface ServerActionButtonProps {
  onClick: () => void
  busy: boolean
  idleLabel: string
  busyLabel: string
}

function ServerActionButton({ onClick, busy, idleLabel, busyLabel }: ServerActionButtonProps) {
  return (
    <Button
      type={BUTTON_TYPE}
      onClick={onClick}
      disabled={busy}
      variant="default"
      compact
      className="rounded-md px-2 ui-text-xs text-muted-foreground"
    >
      {busy ? busyLabel : idleLabel}
    </Button>
  )
}

interface StatusPanelProps {
  status: LspServerStatus | null
  busy: boolean
  onRestart: () => void
  onStart: () => void
}

function StatusPanel({ status, busy, onRestart, onStart }: StatusPanelProps) {
  const { title, detail } = describe(status)
  return (
    <div className="space-y-2 px-1">
      <div className="flex items-center justify-between gap-2">
        <span className="truncate text-foreground ui-text-xs">{title}</span>
        {status?.state === RUNNING && (
          <ServerActionButton
            onClick={onRestart}
            busy={busy}
            idleLabel="Restart"
            busyLabel="Restarting…"
          />
        )}
        {status?.state === 'stopped' && (
          <ServerActionButton
            onClick={onStart}
            busy={busy}
            idleLabel="Start"
            busyLabel="Starting…"
          />
        )}
      </div>
      {detail && <div className="ui-text-xs text-muted-foreground">{detail}</div>}
    </div>
  )
}

function StatusButton({
  isOpen,
  running,
  title,
  onToggle,
  buttonRef,
}: {
  isOpen: boolean
  running: boolean
  title: string
  onToggle: () => void
  buttonRef: RefObject<HTMLButtonElement | null>
}) {
  return (
    <Button
      ref={buttonRef}
      type={BUTTON_TYPE}
      onClick={onToggle}
      variant={GHOST}
      compact
      className={cn(
        actionButtonClass,
        running ? 'text-green-400' : 'text-muted-foreground opacity-50',
        isOpen && 'bg-muted text-foreground',
      )}
      aria-label="Language server status"
      tooltip={title}
      tooltipSide="bottom"
    >
      <span className="flex size-full items-center justify-center">
        {running ? <Zap /> : <ZapOff />}
      </span>
    </Button>
  )
}

export function LspStatusMenu({ workspaceId, path }: { workspaceId: string; path: string }) {
  const [isOpen, setIsOpen] = useState(false)
  const buttonRef = useRef<HTMLButtonElement>(null)
  const { status, busy, restart, start } = useLspStatus({ workspaceId, path, isOpen })

  return (
    <div className="relative flex items-center self-center">
      <StatusButton
        isOpen={isOpen}
        running={status?.state === RUNNING}
        title={describe(status).title}
        onToggle={() => setIsOpen((open) => !open)}
        buttonRef={buttonRef}
      />
      <Dropdown
        isOpen={isOpen}
        anchorRef={buttonRef}
        anchorSide="bottom"
        anchorAlign="end"
        onClose={() => setIsOpen(false)}
        className="w-[260px] overflow-hidden rounded-lg p-2"
      >
        <StatusPanel
          status={status}
          busy={busy}
          onRestart={() => void restart()}
          onStart={() => void start()}
        />
      </Dropdown>
    </div>
  )
}
