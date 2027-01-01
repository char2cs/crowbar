import { events } from '@crowbar/pane-sdk'

const COMPUTER_BACK_EVENT = 'computer.back'

export function followComputer(back: () => void): () => void {
  return events.on(COMPUTER_BACK_EVENT, back)
}
