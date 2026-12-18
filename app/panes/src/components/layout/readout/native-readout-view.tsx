import { Fragment } from 'react'
import type { NativeReadout } from '@/features/window/native-chrome/types/control/native-readout'
import { HostEntryText } from '../connection/host-entry-text'
import { READOUT_SEPARATOR } from './face/readout-ink'
import { ReadoutFace } from './face/readout-face'
import { ReadoutText } from './readout-text'

export function NativeReadoutView({
  readout,
  className,
}: {
  readout: NativeReadout
  className?: string
}) {
  const hosts = readout.hosts.map((host) => (
    <Fragment key={host.name}>
      {READOUT_SEPARATOR}
      <HostEntryText name={host.name} net={host.net} />
    </Fragment>
  ))
  return (
    <ReadoutFace className={className}>
      <ReadoutText lines={readout.lines} net={readout.net} hosts={hosts} />
    </ReadoutFace>
  )
}
