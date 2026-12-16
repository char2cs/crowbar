import { describe, expect, it } from 'vitest'
import {
  findOpenBuffer,
  ownerOf,
  specWorkspaceId,
} from '@/features/panes/stores/slices/find-open-buffer'
import { newBuffer } from '@/features/panes/stores/slices/new-buffer'
import { workspaceRef } from '@/lib/api/documents'
import type { DocumentRef } from '@/lib/api/documents'
import type { OpenEditorTabSpec } from '@/features/panes/types/open-editor-tab-spec'

const doc = workspaceRef('w1', '/a.ts')
const hostDoc: DocumentRef = { authority: 'host', path: '/etc/hosts' }
const markdown: OpenEditorTabSpec = { type: 'markdownPreview', source: doc, name: 'p', content: '' }
const html: OpenEditorTabSpec = { type: 'htmlPreview', source: doc, name: 'p', content: '' }
const editor: OpenEditorTabSpec = { type: 'editor', doc, name: 'a.ts' }
const review: OpenEditorTabSpec = { type: 'branchReview', wsId: 'w1', name: 'r' }
const terminal: OpenEditorTabSpec = { type: 'terminal', sessionId: 's1', workspaceId: 'w1' }
const newTab: OpenEditorTabSpec = { type: 'newTabPage', workspaceId: 'w1' }

const open = [editor, markdown, review, terminal, newTab].map((spec, i) =>
  newBuffer(spec, `b${i}`, 'w1', 0),
)

describe('findOpenBuffer', () => {
  it.each([
    ['the editor on the same document', editor, 'b0'],
    ['the markdown preview of the same document', markdown, 'b1'],
    ['the branch review of the same workspace', review, 'b2'],
    ['the terminal with the same session', terminal, 'b3'],
    ['the new tab page held by the pane', newTab, 'b4'],
  ])('finds %s', (_, spec, id) => {
    expect(findOpenBuffer(open, spec, ['b4'])?.id).toBe(id)
  })

  it.each([
    ['an html preview when only a markdown preview is open', html, ['b4']],
    ['a new tab page the pane does not hold', newTab, []],
    ['a terminal without a session', { type: 'terminal', workspaceId: 'w1' } as const, ['b4']],
    ['a browser', { type: 'browser', workspaceId: 'w1' } as const, ['b4']],
  ])('does not find %s', (_, spec, paneTabs) => {
    expect(findOpenBuffer(open, spec, paneTabs)).toBeUndefined()
  })
})

describe('specWorkspaceId', () => {
  it.each([
    [editor, 'w1'],
    [markdown, 'w1'],
    [review, 'w1'],
    [terminal, 'w1'],
    [{ type: 'editor', doc: hostDoc, name: 'hosts' } as const, ''],
  ])('owns %j by %s', (spec, owner) => {
    expect(specWorkspaceId(spec)).toBe(owner)
  })

  it('has no owner for a host document', () => {
    expect(ownerOf(hostDoc)).toBe('')
  })
})
