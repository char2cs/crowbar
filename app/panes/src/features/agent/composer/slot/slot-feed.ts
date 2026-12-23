import { create } from 'zustand'
import type { PaneClient } from '@/sdk/pane/pane-client'
import type { SlotAttachmentType } from '@/sdk/slot/slot-attachment-type'
import type { SlotBlockRenderer } from '@/sdk/slot/feed/slot-block-renderer'
import type { SlotComposerAction } from '@/sdk/slot/slot-composer-action'
import type { SlotComposerAttach } from '@/sdk/slot/slot-composer-attach'

type SlotSource = Pick<
  PaneClient,
  | 'composerActionItems'
  | 'onComposerActions'
  | 'attachmentTypeItems'
  | 'onAttachmentTypes'
  | 'blockRendererItems'
  | 'onBlockRenderers'
  | 'onComposerAttach'
  | 'slotAction'
  | 'runCommand'
>

interface SlotFeed {
  actions: SlotComposerAction[]
  attachmentTypes: SlotAttachmentType[]
  blockRenderers: SlotBlockRenderer[]
  run: (action: SlotComposerAction) => void
  openAttachment: (type: SlotAttachmentType, blobKey: string) => void
  onAttach: (listener: (attach: SlotComposerAttach) => void) => () => void
  runCommand?: (command: string) => void
}

function idle(): SlotFeed {
  return {
    actions: [],
    attachmentTypes: [],
    blockRenderers: [],
    run: () => undefined,
    openAttachment: () => undefined,
    onAttach: () => () => undefined,
    runCommand: undefined,
  }
}

export const useSlotFeed = create<SlotFeed>()(idle)

export function followSlotFeed(client: SlotSource): () => void {
  useSlotFeed.setState({
    actions: client.composerActionItems(),
    attachmentTypes: client.attachmentTypeItems(),
    blockRenderers: client.blockRendererItems(),
    run: (action) => client.slotAction(action.extensionId, action.id, action.params),
    openAttachment: (type, blob) =>
      client.slotAction(type.extensionId, type.open, { type: type.id, blob }),
    onAttach: (listener) => client.onComposerAttach(listener),
    runCommand: (command) => client.runCommand(command),
  })
  const stops = [
    client.onComposerActions((actions) => useSlotFeed.setState({ actions })),
    client.onAttachmentTypes((attachmentTypes) => useSlotFeed.setState({ attachmentTypes })),
    client.onBlockRenderers((blockRenderers) => useSlotFeed.setState({ blockRenderers })),
  ]
  return () => {
    stops.forEach((stop) => stop())
    useSlotFeed.setState(idle())
  }
}
