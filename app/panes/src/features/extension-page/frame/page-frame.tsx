import { useEffect, useLayoutEffect, useRef, useState, type RefObject } from 'react'
import { PageSession, type PageHandlers, type PageOwner } from './page-session'
import { pageUrl } from './page-url'
import { readThemeTokens } from './theme-tokens'
import { Button } from '@/components/ui/button/button'
import { useThemeVersion } from '@/features/editor/palette/use-theme-version'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { SHELL_KEYS } from '@/features/settings/lib/shell/shell-settings'
import { SETTINGS_FRAME_VERSION } from '@/sdk/sdk-limits'
import type { PaneParams } from '@/sdk/pane/pane-params'

export interface PageFrameProps extends Omit<PageHandlers, 'shown' | 'registered'> {
  owner: PageOwner
  entry: string
  paneId: string
  title: string
  params: PaneParams
  state: unknown
  active: boolean
}

export function PageFrame(props: PageFrameProps) {
  const [reload, setReload] = useState(0)
  const { owner, entry } = props
  const { hostId, extensionId, typeId, spaceId, threadId } = owner
  const src = pageUrl({ hostId, extensionId, typeId, entry })
  const key = JSON.stringify([src, spaceId, threadId, reload])
  return <LivePage key={key} {...props} src={src} onReload={() => setReload((n) => n + 1)} />
}

function sharedSettings(): Record<string, unknown> {
  const settings = useSettingsStore.getState().settings as unknown as Record<string, unknown>
  return Object.fromEntries(SHELL_KEYS.map((key) => [key, settings[key]]))
}

function usePageSession(props: PageFrameProps) {
  const frame = useRef<HTMLIFrameElement>(null)
  const session = useRef<PageSession | null>(null)
  const [registered, setRegistered] = useState(false)
  const current = useRef(props)
  const kept = useRef(props.state)

  useLayoutEffect(() => {
    current.current = props
    kept.current = props.state
  })

  useLayoutEffect(() => {
    const element = frame.current
    const post = (text: string) => element?.contentWindow?.postMessage(text, '*')
    const opened = new PageSession(current.current.owner, post, {
      shown: () => {
        const { paneId, params } = current.current
        return { paneId, params, state: kept.current }
      },
      registered: () => setRegistered(true),
      keepState: (state) => {
        kept.current = state
        current.current.keepState(state)
      },
      keepTitle: (title) => current.current.keepTitle(title),
      command: (command) => current.current.command(command),
      followUp: (then) => current.current.followUp(then),
    })
    const hear = (event: MessageEvent) => {
      if (event.source && event.source === element?.contentWindow) opened.receive(event.data)
    }
    window.addEventListener('message', hear)
    session.current = opened
    return () => {
      window.removeEventListener('message', hear)
      opened.lifecycle('destroy')
      opened.stop()
    }
  }, [])

  return { frame, session, registered }
}

function useShellFrames(
  session: RefObject<PageSession | null>,
  registered: boolean,
  { active, params }: Pick<PageFrameProps, 'active' | 'params'>,
) {
  const themeVersion = useThemeVersion()
  const theme = useSettingsStore((s) => s.settings.theme)
  const settings = useSettingsStore((s) => s.settings)

  useEffect(() => {
    if (registered) session.current?.send({ kind: 'theme', tokens: readThemeTokens() })
  }, [session, registered, themeVersion, theme])

  useEffect(() => {
    if (!registered) return
    const values = sharedSettings()
    session.current?.send({ kind: 'settings', version: SETTINGS_FRAME_VERSION, values })
  }, [session, registered, settings])

  useEffect(() => {
    if (registered) session.current?.lifecycle(active ? 'activate' : 'deactivate')
  }, [session, registered, active, params])
}

function LivePage({ src, onReload, ...props }: PageFrameProps & { src: string; onReload(): void }) {
  const { frame, session, registered } = usePageSession(props)
  const [strayed, setStrayed] = useState(false)
  const loads = useRef(0)
  useShellFrames(session, registered, props)

  const loaded = () => {
    loads.current += 1
    if (loads.current === 1) return
    session.current?.stop()
    setStrayed(true)
  }

  if (strayed) {
    return (
      <div className="flex h-full flex-col items-center justify-center gap-3">
        <p className="text-muted-foreground">This page left its extension.</p>
        <Button variant="outline" size="sm" onClick={onReload}>
          Reload
        </Button>
      </div>
    )
  }
  return (
    <iframe
      ref={frame}
      src={src}
      title={props.title}
      sandbox="allow-scripts"
      allow="clipboard-write"
      className="size-full border-0"
      onLoad={loaded}
    />
  )
}
