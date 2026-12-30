import '@/index.css'
import '@/styles/shell/shell-crossfade.css'
import '@/lib/transport/polyfill'
import { enableMapSet } from 'immer'
import { connectDaemonEvents } from '@/lib/events/connect'
import { ensureStartupAppearanceApplied } from '@/features/settings/lib/appearance/appearance-bootstrap'
import { initializeIconThemes } from '@/extensions/icon-theme-initializer'
import { bindCore } from '@/entries/bind-core'
import { installRemoteLoopbackNotice } from '@/features/hosts/lib/remote-loopback-notice'
import { installGlobalReporting } from '@/lib/errors/report'
import { startStream } from '@/core/stream/stream'
import { followSpaces } from '@/core/entities/entity/follow-spaces'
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
import { followShellSheets } from '../shell/follow-shell-sheets'
import { followLongPress } from '../surface/follow-long-press'
import { followSurroundings } from '../surface/follow-surroundings'
import { followVisibleHeight } from '../surface/follow-visible-height'
import { forwardToastsToShell } from '../shell/forward-toasts-to-shell'
import { paintPaneSurface } from './paint-pane-surface'
import { sharedTheme } from './shared-theme'

export function bootPane(typeId: string): BootedPane {
  const channel = shellChannel()
  const container = document.getElementById('root')
  if (!channel || !container) throw new Error(`the ${typeId} pane runs inside the Crowbar shell`)

  ensureStartupAppearanceApplied()
  paintPaneSurface(document.body, typeId)
  enableMapSet()
  bindCore()
  installRemoteLoopbackNotice()
  installGlobalReporting()
  startStream()
  followSpaces()
  connectDaemonEvents()
  initializeIconThemes()

  const client = new PaneClient(channel, typeId)
  followTheme(sharedTheme(client))
  followBreakpoints(client)
  followChatZoom(client)
  followShellAppearance(client)
  followShellSettings(client)
  followShellHosts(client)
  followShellSheets(client)
  followSurroundings(client)
  followLongPress(client)
  followVisibleHeight(client)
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
