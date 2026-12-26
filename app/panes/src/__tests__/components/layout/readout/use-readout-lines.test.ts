import { beforeEach, describe, expect, it } from 'vitest'
import { renderHook } from '@testing-library/react'
import {
  useNativeReadout,
  useReadoutLines,
  useResolvedBuildInfo,
} from '@/components/layout/readout/use-readout-lines'
import { getBuildInfo, type BuildInfo } from '@/lib/build/build-info'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { useConnectionStore } from '@/lib/ws/connection/connection-store'

const FRAME = { fps: 60, maxDt: 16, drops: 0 }
const INFO: BuildInfo = { channel: 'release', version: '1.2.3' }

function setSettings(patch: Partial<ReturnType<typeof useSettingsStore.getState>['settings']>) {
  useSettingsStore.setState((state) => ({ settings: { ...state.settings, ...patch } }))
}

beforeEach(() => {
  setSettings({ buildBadgeOverride: 'auto', buildReadout: true })
})

describe('useResolvedBuildInfo', () => {
  it('hides the badge when the override is off', () => {
    setSettings({ buildBadgeOverride: 'off' })

    const { result } = renderHook(() => useResolvedBuildInfo())

    expect(result.current).toBeNull()
  })

  it('shows the real build when the override is auto', () => {
    const { result } = renderHook(() => useResolvedBuildInfo())

    expect(result.current).toEqual(getBuildInfo())
  })

  it.each([
    ['nightly', undefined],
    ['beta', '0.0.0-beta.1'],
    ['release', '0.0.0'],
    ['dev', undefined],
  ] as const)('previews the %s channel', (channel, version) => {
    setSettings({ buildBadgeOverride: channel })

    const { result } = renderHook(() => useResolvedBuildInfo())

    expect(result.current?.channel).toBe(channel)
    expect(result.current?.version).toBe(version)
  })
})

describe('useReadoutLines', () => {
  it('has nothing to read without a build', () => {
    const { result } = renderHook(() => useReadoutLines(null, FRAME))

    expect(result.current).toBeNull()
  })

  it('reads the build and the connection into two lines', () => {
    useConnectionStore.setState({ status: 'connected', degraded: false, reconnects: 2 })

    const { result } = renderHook(() => useReadoutLines(INFO, FRAME))

    expect(result.current?.net).toBe('ok')
    expect(result.current?.lines.build).toBe('1.2.3')
    expect(result.current?.lines.reconnects).toBe('rc2')
  })
})

describe('useNativeReadout', () => {
  it('draws nothing while the readout is hidden', () => {
    setSettings({ buildReadout: false })

    const { result } = renderHook(() => useNativeReadout())

    expect(result.current).toBeNull()
  })

  it('keeps its identity while the readout does not change', () => {
    const { result, rerender } = renderHook(() => useNativeReadout())
    const first = result.current

    rerender()

    expect(result.current).toBe(first)
  })
})
