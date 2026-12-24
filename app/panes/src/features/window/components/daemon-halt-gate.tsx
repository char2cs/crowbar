import type { ReactNode } from 'react'
import { Card } from '@/components/ui/card/card'
import { CardContent } from '@/components/ui/card/card-content'
import { CardHeader } from '@/components/ui/card/card-header'
import { CardTitle } from '@/components/ui/card/card-title'
import { useDaemonHaltStore } from '@/features/window/stores/notice/daemon-halt-store'

export function DaemonHaltGate({ children }: { children: ReactNode }) {
  const message = useDaemonHaltStore((state) => state.message)
  if (message === null) return <>{children}</>
  return (
    <div role="alert" className="relative flex min-h-screen items-center justify-center p-8">
      <div data-tauri-drag-region className="absolute inset-x-0 top-0 z-20 h-8" />
      <Card className="w-full max-w-md border-destructive/20 bg-destructive/10">
        <CardHeader className="pb-2">
          <CardTitle className="text-sm text-destructive">Crowbar could not start</CardTitle>
        </CardHeader>
        <CardContent className="space-y-3">
          <p
            className="font-mono text-[length:calc(11px*var(--app-ui-scale))] wrap-anywhere text-muted-foreground"
            data-selectable
          >
            {message}
          </p>
          <p className="text-xs text-muted-foreground">
            Quit Crowbar, fix the cause above, and open it again.
          </p>
        </CardContent>
      </Card>
    </div>
  )
}
