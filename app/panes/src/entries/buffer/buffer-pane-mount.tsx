import { StrictMode, type ReactNode } from 'react'
import { createRoot, type Root } from 'react-dom/client'
import { MotionConfig } from 'framer-motion'
import { ErrorBoundary } from '@/components/error-boundary'
import { TooltipProvider } from '@/components/ui/tooltip/tooltip-provider'
import { PrimitiveDialogProvider } from '@/components/ui/primitive-dialog/primitive-dialog-provider'
import { ROOT_PANE_ID } from '@/features/panes/constants/pane'
import { makePane } from '@/features/panes/lib/view/view-state'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'
import type { LifecycleMessage } from '@/sdk/pane/lifecycle-message'
import type { PaneClient } from '@/sdk/pane/pane-client'
import { bufferSession } from './buffer-session'
import { FontStyleInjector } from '@/features/settings/components/font/font-style-injector'

export class BufferPaneMount {
  private root: Root | null = null

  constructor(
    private readonly container: HTMLElement,
    private readonly client: PaneClient,
    private readonly host: ReactNode,
  ) {}

  start(): void {
    this.client.onLifecycle((message) => this.handle(message))
  }

  private handle({ event, params, state }: LifecycleMessage): void {
    const readOnlyReason = params.readOnlyReason ?? null
    if (event === 'mount') this.mount(params.threadId, state, readOnlyReason)
    if (event === 'activate') bufferSession.setState({ active: true, readOnlyReason })
    if (event === 'deactivate') bufferSession.setState({ active: false, readOnlyReason })
    if (event === 'park' || event === 'destroy') this.unmount()
  }

  private mount(chatId: string | undefined, saved: unknown, readOnlyReason: string | null): void {
    if (!chatId) throw new Error('the pane was opened without a threadId')
    const { panes } = windowPaneStore.getState()
    windowPaneStore.setState({ panes: { ...panes, [ROOT_PANE_ID]: makePane(ROOT_PANE_ID, null) } })
    bufferSession.setState({ chatId, saved, active: false, readOnlyReason })
    this.root ??= createRoot(this.container)
    this.root.render(
      <StrictMode>
        <FontStyleInjector />
        <MotionConfig reducedMotion="user">
          <TooltipProvider>
            <PrimitiveDialogProvider>
              <ErrorBoundary>{this.host}</ErrorBoundary>
            </PrimitiveDialogProvider>
          </TooltipProvider>
        </MotionConfig>
      </StrictMode>,
    )
  }

  private unmount(): void {
    this.root?.unmount()
    this.root = null
    bufferSession.setState({ chatId: null, saved: null, active: false, readOnlyReason: null })
  }
}
