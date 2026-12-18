import { StrictMode } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { ErrorBoundary } from '@/components/error-boundary'
import { createConsoleController } from '@/features/console/lib/controller/controller'
import type { ConsoleController } from '@/features/console/lib/controller/console-controller'
import { useConsoleStore } from '@/features/console/stores/console-store'
import { openTransport } from '@/features/hosts/lib/transport/open-transport'
import type { LifecycleMessage } from '@/sdk/pane/lifecycle-message'
import type { PaneClient } from '@/sdk/pane/pane-client'
import { ConsolePane } from './console-pane'
import { FontStyleInjector } from '@/features/settings/components/font/font-style-injector'

const BROWSER_TIMERS = {
  set: (fn: () => void, ms: number) => setTimeout(fn, ms),
  clear: (handle: unknown) => clearTimeout(handle as ReturnType<typeof setTimeout>),
}

export class ConsolePaneMount {
  private root: Root | null = null
  private controller: ConsoleController | null = null

  constructor(
    private readonly container: HTMLElement,
    private readonly client: PaneClient,
  ) {}

  start(): void {
    this.client.onLifecycle(({ event }: LifecycleMessage) => {
      if (event === 'mount') this.mount()
      if (event === 'park' || event === 'destroy') this.unmount()
    })
  }

  private mount(): void {
    useConsoleStore.getState().setOpen(true)
    this.controller ??= createConsoleController({
      store: useConsoleStore,
      open: openTransport,
      timers: BROWSER_TIMERS,
    })
    this.root ??= createRoot(this.container)
    this.root.render(
      <StrictMode>
        <FontStyleInjector />
        <ErrorBoundary>
          <ConsolePane />
        </ErrorBoundary>
      </StrictMode>,
    )
  }

  private unmount(): void {
    this.controller?.dispose()
    this.controller = null
    useConsoleStore.getState().setOpen(false)
    this.root?.unmount()
    this.root = null
  }
}
