import { describe, expect, it } from 'vitest'
import { declaredDialog } from '@/features/extension-page/dialog/dialog-request'
import { git } from '@/__tests__/__fixtures__/entities/git-extension'

const target = {
  hostId: 'local',
  spaceId: 's1',
  row: { rowId: 't', folderId: 'f' },
  threadId: 't',
  working: false,
  holds: true,
  failed: 'Couldn’t',
}

const asked = { modal: 'discard', onClose: '' }

const declaring = (...params: string[]) => ({
  ...git,
  name: '',
  modals: [{ ...git.modals[0]!, params }],
})

describe('declaredDialog', () => {
  it.each([
    [['folder'], {}, { folder: 'f' }],
    [['folder'], { threadId: undefined }, { folder: 'f' }],
    [['folder', 'thread', 'space'], {}, { folder: 'f', thread: 't', space: 's1' }],
    [['folder'], { row: { rowId: 't' } }, {}],
    [['working'], { working: true }, { working: 'true' }],
    [['working'], {}, {}],
  ])('gives the params %j what the row has', (params, over, expected) => {
    const dialog = declaredDialog(declaring(...params), asked, { ...target, ...over })

    expect(dialog.params).toEqual(expected)
  })

  it('names a nameless extension by its id and keeps no empty on-close', () => {
    expect(declaredDialog(declaring(), asked, target)).toMatchObject({
      extensionName: 'git',
      onClose: null,
    })
  })

  it.each([
    ['no extension', undefined, 'the modal "discard" is not declared'],
    ['an unknown param', declaring('branch'), 'the modal parameter "branch" is not known'],
  ])('refuses %s', (_, extension, reason) => {
    expect(() => declaredDialog(extension, asked, target)).toThrow(reason)
  })
})
