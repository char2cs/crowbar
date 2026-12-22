import type { PaneFrame } from '../pane/pane-frame.js'
import { SDK_MAJOR } from '../sdk-limits.js'
import { shellChannel } from './shell-channel.js'

export function postShellFrame(frame: PaneFrame): boolean {
  const channel = shellChannel()
  if (!channel) return false
  channel.post(JSON.stringify({ sdk: SDK_MAJOR, ...frame }))
  return true
}
