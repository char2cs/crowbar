import { Fragment } from 'react'
import type { BuildInfo } from '@/lib/build/build-info'
import { useSettingsStore } from '@/features/settings/stores/settings-store'
import { cn } from '@/lib/styling/class-names'
import { hasNativeChrome } from '@/features/window/native-chrome/native-chrome-bridge'
import { useFrameStats, type FrameStats } from '@/lib/perf/frame-stats'
import { useHostDotState } from '@/features/hosts/hooks/use-host-status'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import {
  useResolvedBuildInfo,
  useReadoutLines,
} from '@/components/layout/readout/use-readout-lines'
import { hostNetStateOf } from '@/components/layout/readout/face/build-readout-lines'
import { HostEntryText } from './host-entry-text'
import { READOUT_SEPARATOR } from './face/readout-ink'
import { ReadoutFace } from './face/readout-face'
import { ReadoutText } from './readout-text'

function HostEntry({ hostId, name }: { hostId: string; name: string }) {
  return <HostEntryText name={name} net={hostNetStateOf(useHostDotState(hostId))} />
}

function HostEntries() {
  const hosts = useHostConfigStore((s) => s.hosts)
  return (
    <>
      {hosts.map((host) => (
        <Fragment key={host.id}>
          {READOUT_SEPARATOR}
          <HostEntry hostId={host.id} name={host.name} />
        </Fragment>
      ))}
    </>
  )
}

function Lines({ info, frame }: { info: BuildInfo; frame: FrameStats }) {
  const parts = useReadoutLines(info, frame)
  if (!parts) return null
  return <ReadoutText lines={parts.lines} net={parts.net} hosts={<HostEntries />} />
}

export function BuildReadout({ className }: { className?: string }) {
  const info = useResolvedBuildInfo()
  const visible = useSettingsStore((s) => s.settings.buildReadout)
  const phone = hasNativeChrome()
  const frame = useFrameStats({ enabled: visible && !phone })
  const hidden = !visible || !info || phone
  if (hidden) return null

  return (
    <ReadoutFace
      className={cn(
        'absolute top-0 min-h-full w-max max-w-[42ch] items-start justify-center',
        className,
      )}
    >
      <Lines info={info} frame={frame} />
    </ReadoutFace>
  )
}
