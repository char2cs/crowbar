import type { ReactNode } from 'react'
import { FilePlusIcon, TerminalWindowIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { CrowbarWordmark } from '@/components/ui/decoration/crowbar-wordmark'
import { usePaneNewTabActions } from '@/features/tabs/hooks/tab/use-pane-new-tab-actions'

function ActionButton({ onClick, children }: { onClick: () => void; children: ReactNode }) {
  return (
    <Button
      variant="ghost"
      size="sm"
      className="justify-start text-muted-foreground in-data-[platform=ios]:min-h-11"
      onClick={onClick}
    >
      {children}
    </Button>
  )
}

export function NewTabView({
  paneId,
  wsId,
  replaceTabId,
}: {
  paneId: string
  wsId: string | null
  replaceTabId?: string
}) {
  const { onNewTerminal, onNewFile } = usePaneNewTabActions(wsId, paneId, replaceTabId)
  return (
    <div
      tabIndex={-1}
      className="relative flex h-full w-full flex-col items-center justify-center gap-6 overflow-hidden outline-none"
    >
      <CrowbarWordmark
        aria-hidden="true"
        className="pointer-events-none h-auto w-[clamp(96px,14cqmin,148px)] text-muted-foreground"
      />
      {wsId && (
        <div className="flex flex-col items-stretch gap-0.5">
          <ActionButton onClick={onNewTerminal}>
            <TerminalWindowIcon />
            New Terminal
          </ActionButton>
          <ActionButton onClick={onNewFile}>
            <FilePlusIcon />
            New File
          </ActionButton>
        </div>
      )}
    </div>
  )
}
