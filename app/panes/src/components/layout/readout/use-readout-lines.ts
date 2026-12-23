import { useMemo } from 'react'
import { getBuildInfo } from '@/lib/build/build-info'
import type { BuildChannel } from '@/lib/build/build-channel'
import type { BuildInfo } from '@/lib/build/build-info'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { useFrameStats, type FrameStats } from '@/lib/perf/frame-stats'
import { useConnectionStore } from '@/lib/ws/connection/connection-store'
import { useTerminalBufferCount } from '@/features/workspace/stores/hooks/use-buffer-store'
import {
  useOpenWorkspaceCount,
  useWorkingChatCount,
} from '@/features/workspace/stores/hooks/use-open-workspace-counts'
import type { NativeReadout } from '@/features/window/native-chrome/native-readout'
import { formatReadout, netStateOf } from '@/components/layout/readout/face/build-readout-lines'
import type { ReadoutLines } from '@/components/layout/readout/face/readout-lines'
import type { NetState } from '@/components/layout/connection/net-state'

function previewInfo(channel: BuildChannel): BuildInfo {
  const timestamp = new Date().toISOString()
  if (channel === 'nightly') return { channel, timestamp }
  if (channel === 'beta') return { channel, version: '0.0.0-beta.1', timestamp }
  if (channel === 'release') return { channel, version: '0.0.0' }
  return { channel: 'dev', timestamp }
}

export function useResolvedBuildInfo(): BuildInfo | null {
  const override = useSettingsStore((s) => s.settings.buildBadgeOverride)
  if (override === 'off') return null
  if (!override || override === 'auto') return getBuildInfo()
  return previewInfo(override)
}

export function useReadoutLines(
  info: BuildInfo | null,
  frame: FrameStats,
): { lines: ReadoutLines; net: NetState } | null {
  const status = useConnectionStore((s) => s.status)
  const degraded = useConnectionStore((s) => s.degraded)
  const reconnects = useConnectionStore((s) => s.reconnects)
  const pty = useTerminalBufferCount()
  const ag = useWorkingChatCount()
  const ws = useOpenWorkspaceCount()
  if (!info) return null
  const net = netStateOf({ status, degraded })
  return { net, lines: formatReadout({ info, net, reconnects, frame, counts: { pty, ag, ws } }) }
}

export function useNativeReadout(): Pick<NativeReadout, 'lines' | 'net'> | null {
  const info = useResolvedBuildInfo()
  const visible = useSettingsStore((s) => s.settings.buildReadout)
  const frame = useFrameStats({ enabled: visible })
  const parts = useReadoutLines(info, frame)
  const key = visible && parts ? JSON.stringify(parts) : ''
  return useMemo(() => (key ? (JSON.parse(key) as NonNullable<typeof parts>) : null), [key])
}
