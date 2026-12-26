import { useEffect, useLayoutEffect, useRef, useState, type RefObject } from 'react'
import { PageSession } from './session/page-session'
import type { ModalHandlers } from './session/modal-handlers'
import type { PageHandlers } from './session/page-handlers'
import type { PageOwner } from './session/page-owner'
import { pageUrl } from './page-url'
import { readThemeTokens } from './theme-tokens'
import { Button } from '@/components/ui/button/button'
import { useThemeVersion } from '@/features/editor/palette/use-theme-version'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { SHELL_KEYS } from '@/features/settings/lib/shell/shell-settings'
import { SETTINGS_FRAME_VERSION } from '@/sdk/sdk-limits'
import type { PaneParams } from '@/sdk/pane/pane-params'

interface PageFrameProps extends Omit<PageHandlers, 'shown' | 'registered'> {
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
  const { hostId, extensionId, typeId, spaceId, folderId, threadId } = owner
  const src = pageUrl({ hostId, extensionId, typeId, entry })
  const key = JSON.stringify([src, spaceId, folderId, threadId, reload])
  return <LivePage key={key} {...props} src={src} onReload={() => setReload((n) => n + 1)} />
}

function sharedSettings(): Record<string, unknown> {
  const settings = useSettingsStore.getState().settings as unknown as Record<string, unknown>
  return Object.fromEntries(SHELL_KEYS.map((key) => [key, settings[key]]))
}

interface Latest {
  props: PageFrameProps
  kept: unknown
}

function modalOf(latest: RefObject<Latest>): ModalHandlers {
  const held = () => latest.current.props.modal
  return {
    close: (result) => held()?.close(result),
    workStarted: () => held()?.workStarted(),
    workFinished: () => held()?.workFinished(),
    title: (title) => held()?.title(title),
    fit: (height) => held()?.fit(height),
    handlesDismiss: (ask) => held()?.handlesDismiss(ask),
  }
}

function handlersOf(latest: RefObject<Latest>, registered: () => void): PageHandlers {
  const shown = () => {
    const { paneId, params } = latest.current.props
    return { paneId, params, state: latest.current.kept }
  }
  const keepState = (state: unknown) => {
    latest.current.kept = state
    latest.current.props.keepState(state)
  }
  return {
    shown,
    registered,
    keepState,
    keepTitle: (title) => latest.current.props.keepTitle(title),
    command: (command) => latest.current.props.command(command),
    open: (typeId, params) => latest.current.props.open(typeId, params),
    modal: latest.current.props.modal && modalOf(latest),
  }
}

function listenTo(element: HTMLIFrameElement | null, session: PageSession): () => void {
  const hear = (event: MessageEvent) => {
    if (event.source && event.source === element?.contentWindow) session.receive(event.data)
  }
  window.addEventListener('message', hear)
  return () => window.removeEventListener('message', hear)
}

function closingOf(session: PageSession, unlisten: () => void): () => void {
  return () => {
    unlisten()
    session.lifecycle('destroy')
    session.stop()
  }
}

function usePageSession(props: PageFrameProps) {
  const frame = useRef<HTMLIFrameElement>(null)
  const session = useRef<PageSession | null>(null)
  const [live, setLive] = useState<PageSession | null>(null)
  const latest = useRef<Latest>({ props, kept: props.state })

  useLayoutEffect(() => {
    latest.current = { props, kept: props.state }
  })

  useLayoutEffect(() => {
    const element = frame.current
    const post = (text: string) => element?.contentWindow?.postMessage(text, '*')
    const handlers = handlersOf(latest, () => setLive(opened))
    const opened = new PageSession(latest.current.props.owner, post, handlers)
    session.current = opened
    return closingOf(opened, listenTo(element, opened))
  }, [])

  return { frame, session, live }
}

function useShellFrames(
  live: PageSession | null,
  { active, params }: Pick<PageFrameProps, 'active' | 'params'>,
) {
  const themeVersion = useThemeVersion()
  const theme = useSettingsStore((s) => s.settings.theme)
  const settings = useSettingsStore((s) => s.settings)

  useEffect(() => {
    live?.send({ kind: 'theme', tokens: readThemeTokens() })
  }, [live, themeVersion, theme])

  useEffect(() => {
    live?.send({ kind: 'settings', version: SETTINGS_FRAME_VERSION, values: sharedSettings() })
  }, [live, settings])

  useEffect(() => {
    live?.lifecycle(active ? 'activate' : 'deactivate')
  }, [live, active, params])
}

function LivePage({ src, onReload, ...props }: PageFrameProps & { src: string; onReload(): void }) {
  const { frame, session, live } = usePageSession(props)
  const [strayed, setStrayed] = useState(false)
  const loads = useRef(0)
  useShellFrames(live, props)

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
