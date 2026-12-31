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
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'
import { sweepDraftFiles } from '@/entries/chat-pane/sweep-draft-files'
import {
  changeDraftFiles,
  forgetDraftFilesUnless,
  storedDraftFiles,
} from '@/features/agent/composer/draft/persist/draft-file'

const THERE = ['draft-s1...new', 'draft-s1..c1.new', 'draft-own', 'c1']
const GONE = ['draft-s9...new', 'draft-s1.f9..new', 'draft-s1..c9.new', 'c9']
const EVERY = [...THERE, ...GONE]

async function left(): Promise<string[]> {
  const held = await Promise.all(EVERY.map(storedDraftFiles))
  return EVERY.filter((_id, at) => held[at] !== undefined)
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
      sweepDraftFiles()
      putEntities('space', [projectOn('s1', 'host-1')], 'host-1')
      putEntities('chat', [chatEntity({ id: 'c1' })], 'host-1')
      read.forEach((hostId) => markProjectsSynced(hostId))
      expect(await left()).toEqual(EVERY)

      markProjectsSynced(last)

      await vi.waitFor(async () => expect(await left()).toEqual(THERE))
    },
  )
})
