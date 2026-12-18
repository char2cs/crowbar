import { useEffect, useRef } from 'react'
import { useConnectionStore } from '@/lib/ws/connection/connection-store'
import type { ConnectionStatus } from '@/lib/ws/connection/connection-status'
import type { Migrating } from '@/lib/ws/connection/migrating'
import { toast } from '@/features/window/stores/notice/toast-store'

const TOAST_KEY = 'connection-indicator'

const SHOW_DELAY_MS = 500

function migratingToast(migrating: Migrating) {
  const { step } = migrating
  return {
    type: 'info' as const,
    message: step ? 'Crowbar is upgrading its data' : migrating.message,
    description: step ? `Step ${step.index} of ${step.total}: ${step.name}` : undefined,
    key: TOAST_KEY,
    duration: 0,
  }
}

function announceReconnected() {
  toast.dismissByKey(TOAST_KEY)
  toast.show({
    message: 'Reconnected',
    description: 'Backend connection restored.',
    type: 'success',
    key: TOAST_KEY,
  })
}

function announceBackendUnavailable() {
  toast.show({
    message: 'Backend unavailable',
    description: 'Reconnecting…',
    type: 'warning',
    key: TOAST_KEY,
    duration: 0,
  })
}

type ShownFlag = { current: boolean }

function scheduleUnavailableToast(shown: ShownFlag): () => void {
  const timer = setTimeout(() => {
    shown.current = true
    announceBackendUnavailable()
  }, SHOW_DELAY_MS)
  return () => clearTimeout(timer)
}

function syncConnectionToast(
  status: ConnectionStatus,
  migrating: Migrating | null,
  shown: ShownFlag,
): (() => void) | undefined {
  if (status === 'migrating' && migrating) {
    shown.current = true
    toast.show(migratingToast(migrating))
    return
  }
  if (status !== 'disconnected') {
    if (shown.current) announceReconnected()
    shown.current = false
    return
  }
  return scheduleUnavailableToast(shown)
}

export function ConnectionIndicator() {
  const status = useConnectionStore((state) => state.status)
  const migrating = useConnectionStore((state) => state.migrating)
  const shownRef = useRef(false)

  useEffect(() => syncConnectionToast(status, migrating, shownRef), [status, migrating])

  return null
}
