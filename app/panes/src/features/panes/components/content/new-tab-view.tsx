import type { ReactNode } from 'react'
import { FilePlusIcon, GlobeIcon, TerminalWindowIcon } from '@phosphor-icons/react'
import { Button } from '@/components/ui/button/button'
import { CrowbarWordmark } from '@/components/ui/decoration/crowbar-wordmark'
import { usePaneNewTabActions } from '@/features/tabs/hooks/tab/use-pane-new-tab-actions'
import { IS_MOBILE } from '@/lib/bridge/platform'

const VARIANTS = {
  desktop: {
    action: 'justify-start text-muted-foreground',
    size: 'sm',
    logo: 'pointer-events-none h-auto w-[clamp(96px,14cqmin,148px)] text-muted-foreground',
    logoWidth: undefined,
  },
  phone: {
    action: 'min-h-11 justify-start text-muted-foreground',
    size: 'xl',
    logo: 'pointer-events-none h-auto text-muted-foreground',
    logoWidth: 154,
  },
} as const

type Variant = (typeof VARIANTS)[keyof typeof VARIANTS]

function ActionButton({
  variant,
  onClick,
  children,
}: {
  variant: Variant
  onClick: () => void
  children: ReactNode
}) {
  return (
    <Button variant="ghost" size={variant.size} className={variant.action} onClick={onClick}>
      {children}
    </Button>
  )
}

function DesktopActions({
  variant,
  onNewBrowser,
  onNewFile,
}: {
  variant: Variant
  onNewBrowser: () => void
  onNewFile: () => void
}) {
  return (
    <>
      <ActionButton variant={variant} onClick={onNewBrowser}>
        <GlobeIcon />
        New Browser
      </ActionButton>
      <ActionButton variant={variant} onClick={onNewFile}>
        <FilePlusIcon />
        New File
      </ActionButton>
    </>
  )
}

function Actions({
  variant,
  onNewTerminal,
  onNewBrowser,
  onNewFile,
}: {
  variant: Variant
  onNewTerminal: () => void
  onNewBrowser: () => void
  onNewFile: () => void
}) {
  return (
    <div className="flex flex-col items-stretch gap-0.5 in-data-[variant=phone]:gap-1">
      <ActionButton variant={variant} onClick={onNewTerminal}>
        <TerminalWindowIcon />
        New Terminal
      </ActionButton>
      {!IS_MOBILE && (
        <DesktopActions variant={variant} onNewBrowser={onNewBrowser} onNewFile={onNewFile} />
      )}
    </div>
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
  const actions = usePaneNewTabActions(wsId, paneId, replaceTabId)
  const v = VARIANTS[IS_MOBILE ? 'phone' : 'desktop']
  return (
    <div
      tabIndex={-1}
      data-variant={IS_MOBILE ? 'phone' : undefined}
      className="relative flex h-full w-full flex-col items-center justify-center gap-6 overflow-hidden outline-none data-[variant=phone]:gap-8"
    >
      <CrowbarWordmark aria-hidden="true" width={v.logoWidth} className={v.logo} />
      {wsId && (
        <Actions
          variant={v}
          onNewTerminal={actions.onNewTerminal}
          onNewBrowser={actions.onNewBrowser}
          onNewFile={actions.onNewFile}
        />
      )}
    </div>
  )
}
