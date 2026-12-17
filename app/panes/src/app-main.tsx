import '@/lib/transport/polyfill'
import { enableMapSet } from 'immer'
import { createRouter, createHashHistory } from '@tanstack/react-router'
import { routeTree } from './routeTree.gen'
import { startApp } from '@/app-root'
import { disposeOnHotReload } from '@/lib/hot-reload'
import { connectDaemonEvents } from '@/lib/events/connect'
import { initializeSettingsStore } from '@/features/settings/store'
import { startSettingsStorageSync } from '@/features/settings/lib/settings-storage-sync'
import { initializeIconThemes } from '@/extensions/icon-themes/icon-theme-initializer'
import { installPerfObserver } from '@/lib/perf/instrumentation'
import { observeInteractions } from '@/lib/perf/observe-interactions'
import { enableReactScan } from '@/lib/perf/enable-react-scan'
import { prefetchEditorChunks } from '@/features/panes/components/prefetch-editor-chunks'
import { startHostStatus } from '@/features/hosts/lib/host-status'
import { installGlobalReporting } from '@/lib/errors/report'
import { startStream } from '@/core/stream/stream'
import { followChatLifecycle } from '@/features/agent/stores/chat-lifecycle'
import { followWorkspaceScopes } from '@/lib/follow-workspace-scopes'
import '@/core/entities/entity-store'
import { installRemoteLoopbackNotice } from '@/lib/workspace-link'
import { noticeRemoteLoopback } from '@/features/hosts/lib/remote-loopback-notice'
import { installAppEditor } from '@/features/editor/host/app-editor'

installAppEditor()

installPerfObserver()

installRemoteLoopbackNotice(noticeRemoteLoopback)

disposeOnHotReload(import.meta.hot, installGlobalReporting())

disposeOnHotReload(import.meta.hot, startStream())
disposeOnHotReload(import.meta.hot, followChatLifecycle())
disposeOnHotReload(import.meta.hot, followWorkspaceScopes())

enableMapSet()

disposeOnHotReload(import.meta.hot, startHostStatus())
disposeOnHotReload(import.meta.hot, connectDaemonEvents())

initializeIconThemes()

void initializeSettingsStore()

disposeOnHotReload(import.meta.hot, startSettingsStorageSync())

prefetchEditorChunks()
enableReactScan()
observeInteractions()

void startApp(createRouter({ routeTree, history: createHashHistory() }))
