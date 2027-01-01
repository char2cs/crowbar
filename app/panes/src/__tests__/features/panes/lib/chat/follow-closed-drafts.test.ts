import { afterEach, beforeEach, describe, expect, it } from 'vitest'
import { waitFor } from '@testing-library/react'
import { resetWindowPaneStoreForTests } from '@/__tests__/__fixtures__/panes/window-pane-store'
import { attemptDraft } from '@/features/agent/composer/draft/persist/draft-attempt'
import {
  changeDraftFiles,
  storedDraftFiles,
} from '@/features/agent/composer/draft/persist/draft-file'
import { readDraft, writeDraft } from '@/features/agent/composer/draft/persist/draft-persistence'
import { pickForDraft } from '@/features/agent/composer/draft/persist/draft-pick'
import { setFooterValue } from '@/features/agent/composer/new-thread-footer/feed/footer-values'
import { useDraftSendingStore } from '@/features/agent/lib/chat/draft-chat'
import { followClosedDrafts } from '@/features/panes/lib/chat/follow-closed-drafts'
import { windowPaneStore } from '@/features/panes/stores/window-pane-store'

const PLAIN = 'draft-0b7e'
const PLACED = 'draft-s1...new'
const files = [new File(['x'], 'a.txt')]
const actions = () => windowPaneStore.getState().paneActions
const storedKeys = () =>
  Array.from({ length: localStorage.length }, (_, at) => localStorage.key(at) ?? '')
const heldFor = (id: string) => storedKeys().filter((key) => key.includes(id))

async function compose(id: string): Promise<string> {
  actions().openChat(id, { projectId: 's1' })
  writeDraft(id, 'typed')
  pickForDraft(id, { model: 'sonnet' })
  setFooterValue(id, 'git', 'mode', 'branch')
  attemptDraft(id, 'typed')
  await changeDraftFiles(id, () => files)
  const { panes } = windowPaneStore.getState()
  return Object.values(panes).find((pane) => pane.chatId === id)?.id ?? ''
}

let stop: () => void
beforeEach(() => {
  localStorage.clear()
  resetWindowPaneStoreForTests()
  useDraftSendingStore.setState({}, true)
  stop = followClosedDrafts()
})
afterEach(() => stop())

describe('followClosedDrafts', () => {
  it('forgets all a draft held once it is closed unsent, as it can never be opened again', async () => {
    const paneId = await compose(PLAIN)
    actions().openChat('c1', { projectId: 's1' })
    expect(heldFor(PLAIN)).not.toEqual([])

    actions().closePane(paneId)

    await waitFor(() => expect(storedDraftFiles(PLAIN)).resolves.toBeUndefined())
    expect(heldFor(PLAIN)).toEqual([])
  })

  it.each([
    { why: 'a draft of a place is opened there again', id: PLACED, sending: false },
    { why: 'a draft on its way may come back', id: PLAIN, sending: true },
  ])('keeps it when $why', async ({ id, sending }) => {
    const paneId = await compose(id)
    useDraftSendingStore.setState({ [id]: sending })

    actions().closePane(paneId)

    expect(readDraft(id)).toBe('typed')
    await expect(storedDraftFiles(id)).resolves.toEqual(files)
  })
})
