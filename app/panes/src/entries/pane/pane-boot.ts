import '../../index.css'
import '@/styles/shell/shell-crossfade.css'
import '@/lib/transport/polyfill'
import { enableMapSet } from 'immer'
import { connectDaemonEvents } from '@/lib/events/connect'
import { ensureStartupAppearanceApplied } from '@/features/settings/lib/appearance/appearance-bootstrap'
import { initializeIconThemes } from '@/extensions/icon-themes/icon-theme-initializer'
import { installHostHooks } from '@/features/hosts/lib/transport/install-host-hooks'
import { installRemoteLoopbackNotice } from '@/features/hosts/lib/failure/remote-loopback-notice'
import { installGlobalReporting } from '@/lib/errors/report'
import { startStream } from '@/core/stream/stream'
import { followSpaces } from '@/core/stream/scope/follow-spaces'
import { followWorkspaceScopes } from '@/lib/workspace/scope/follow-workspace-scopes'
import { shellChannel } from '@/sdk/shell/shell-channel'
import { PaneClient } from '@/sdk/pane/pane-client'
import { followTheme } from '@/sdk/theme/theme'
import { followBreakpoints } from '@/sdk/layout/window-breakpoints'
import { installPreviewOpener } from '@/features/editor/documents/open/open-preview'
import type { BootedPane } from './booted-pane'
import { followChatZoom } from '../chat-pane/follow-chat-zoom'
import { followFileDrops } from '../shell/follow-file-drops'
import { followShellAgents } from '../shell/follow-shell-agents'
import { followShellAppearance } from '../shell/follow-shell-appearance'
import { followShellHosts } from '../shell/follow-shell-hosts'
import { followShellSettings } from '../shell/follow-shell-settings'
import { forwardToastsToShell } from '../shell/forward-toasts-to-shell'
import { paintPaneSurface } from './paint-pane-surface'

export function bootPane(typeId: string): BootedPane {
  const channel = shellChannel()
  const container = document.getElementById('root')
  if (!channel || !container) throw new Error(`the ${typeId} pane runs inside the Crowbar shell`)

  ensureStartupAppearanceApplied()
  paintPaneSurface(document.body, typeId)
  enableMapSet()
  installHostHooks()
  installRemoteLoopbackNotice()
  installGlobalReporting()
  followWorkspaceScopes()
  startStream()
  followSpaces()
  connectDaemonEvents()
  initializeIconThemes()

  const client = new PaneClient(channel, typeId)
  followTheme(client)
  followBreakpoints(client)
  followChatZoom(client)
  followShellAppearance(client)
  followShellSettings(client)
  followShellHosts(client)
  followShellAgents(client)
  forwardToastsToShell(client)
  followFileDrops(client)
  installPreviewOpener(async (doc) =>
    client.open('core.editor', {}, { file: doc.path, mode: 'preview' }),
  )
  document.addEventListener('contextmenu', suppressStockMenu)
  return { client, container }
}

const EDITABLE = 'input, textarea, [contenteditable]:not([contenteditable="false"])'

function suppressStockMenu(event: MouseEvent): void {
  if (event.defaultPrevented || !(event.target instanceof Element)) return
  const hit = document.elementFromPoint(event.clientX, event.clientY)
  if (event.target.closest(EDITABLE) || hit?.closest(EDITABLE)) return
  const selection = window.getSelection()
  const selectedHere =
    selection !== null &&
    !selection.isCollapsed &&
    selection.getRangeAt(0).intersectsNode(event.target)
  if (selectedHere) return
  event.preventDefault()
}
