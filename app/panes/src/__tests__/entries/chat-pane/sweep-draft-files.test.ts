import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  pairRemoteHost,
  projectOn,
  resetHostWorld,
} from '@/__tests__/__fixtures__/entities/remote-host'
import {
  chatEntity,
  markProjectsSynced,
  putEntities,
} from '@/__tests__/__fixtures__/entities/sidebar-entities'
import { fakeChannel } from '@/__tests__/__fixtures__/shell/fake-channel'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import { sweepDraftFiles } from '@/entries/chat-pane/sweep-draft-files'
import { saveSend, savedSends } from '@/features/agent/stores/sending/unanswered/saved-sends'
import { PaneClient } from '@/sdk/pane/pane-client'
import {
  changeDraftFiles,
  forgetDraftFilesUnless,
  storedDraftFiles,
} from '@/features/agent/composer/draft/persist/draft-file'

const MOVED_OUT = 'draft-s1.f8..new'
const HELD = [MOVED_OUT, 'draft-open']
const THERE = ['draft-s1...new', 'draft-s1..c1.new', ...HELD, 'c1']
const GONE = ['draft-s9...new', 'draft-s1.f9..new', 'draft-s1..c9.new', 'draft-closed', 'c9']
const EVERY = [...THERE, ...GONE]

async function left(): Promise<string[]> {
  const held = await Promise.all(EVERY.map(storedDraftFiles))
  return EVERY.filter((_id, at) => held[at] !== undefined)
}

function shellHolding() {
  const channel = fakeChannel()
  sweepDraftFiles(new PaneClient(channel.channel, 'core.chat'))
  return () => channel.deliver({ sdk: 1, kind: 'chats.held', chats: HELD })
}

afterEach(async () => {
  await forgetDraftFilesUnless(() => false)
  resetHostWorld()
  vi.restoreAllMocks()
})

describe('sweepDraftFiles', () => {
  it.each([
    { device: 'computer' as const, read: ['host-1', 'host-2'], last: 'local' },
    { device: 'phone' as const, read: ['host-1'], last: 'host-2' },
  ])(
    'deletes the files of gone places and threads on a $device once $last was read too',
    async ({ device, read, last }) => {
      setDevice(device)
      for (const id of EVERY) await changeDraftFiles(id, () => [new File(['x'], 'a.txt')])
      pairRemoteHost('host-1')
      pairRemoteHost('host-2')
      const tellHeld = shellHolding()
      putEntities('space', [projectOn('s1', 'host-1')], 'host-1')
      putEntities('chat', [chatEntity({ id: 'c1' })], 'host-1')
      read.forEach((hostId) => markProjectsSynced(hostId))
      tellHeld()
      expect(await left()).toEqual(EVERY)

      markProjectsSynced(last)

      await vi.waitFor(async () => expect(await left()).toEqual(THERE))
    },
  )

  it('forgets the messages of threads deleted while no page was open', async () => {
    setDevice('phone')
    const message = { requestId: 'r1', wsId: 's1', text: 'hi', place: 1 }
    for (const chatId of ['c1', 'c9']) saveSend(chatId, message)
    pairRemoteHost('host-1')
    const tellHeld = shellHolding()
    putEntities('chat', [chatEntity({ id: 'c1' })], 'host-1')
    markProjectsSynced('host-1')

    tellHeld()

    expect([savedSends('c1').length, savedSends('c9').length]).toEqual([1, 0])
  })

  it('waits to hear which drafts the app still holds', async () => {
    setDevice('phone')
    await changeDraftFiles('draft-closed', () => [new File(['x'], 'a.txt')])
    pairRemoteHost('host-1')
    const tellHeld = shellHolding()
    markProjectsSynced('host-1')
    expect(await left()).toEqual(['draft-closed'])

    tellHeld()

    await vi.waitFor(async () => expect(await left()).toEqual([]))
  })
})
