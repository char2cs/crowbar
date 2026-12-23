import { beforeEach, describe, expect, it, vi } from 'vitest'
import type { PromptStash } from '@/features/agent/composer/draft/stash/prompt-stash'
import { StashRegistry } from '@/features/agent/composer/draft/stash/stash-registry'
import {
  addPromptStash,
  createPromptStash,
  loadPromptStashes,
  matchesPromptStashShortcut,
  promptStashesSnapshot,
  savePromptStashes,
  stashPrompt,
  subscribePromptStashes,
} from '@/features/agent/composer/draft/stash/prompt-stash-persistence'

const KEY = 'crowbar:agent-prompt-stashes:v1:w1:c1'
const NOW = new Date('2026-01-02T03:04:05.000Z')

const stash = (id: string, markdown = `draft ${id}`): PromptStash => ({
  id,
  markdown,
  createdAt: NOW.toISOString(),
})

const refuse = () => {
  throw new Error('quota')
}

const REFUSING_STORAGE = {
  length: 0,
  key: () => null,
  getItem: () => null,
  removeItem: () => {},
  setItem: refuse,
}

const fillOtherStashes = () => {
  for (const index of [0, 1, 2, 3, 4]) {
    localStorage.setItem(`crowbar:agent-prompt-stashes:v1:w1:other${index}`, 'x'.repeat(250_000))
  }
}

let registry = new StashRegistry()

beforeEach(() => {
  localStorage.clear()
  registry = new StashRegistry()
})

describe('createPromptStash', () => {
  it('trims the draft and stamps it', () => {
    expect(createPromptStash('  hello  ', { id: 'a', now: NOW })).toEqual({
      id: 'a',
      markdown: 'hello',
      createdAt: NOW.toISOString(),
    })
  })

  it.each([
    ['an empty draft', ' \n '],
    ['a draft over 64 KB', 'x'.repeat(64 * 1024 + 1)],
  ])('keeps nothing of %s', (_, markdown) => {
    expect(createPromptStash(markdown)).toBeNull()
  })

  it.each([
    [
      'a still-uploading image',
      '![shot](blob:http://x/1)',
      '> Image “shot” was still uploading when this draft was stashed. Attach it again before sending.',
    ],
    [
      'a still-uploading file',
      '[notes.pdf](blob:http://x/2)',
      '> File “notes.pdf” was still uploading when this draft was stashed. Attach it again before sending.',
    ],
    [
      'an unnamed upload',
      '[](<blob:http://x/3>)',
      '> File “unnamed” was still uploading when this draft was stashed. Attach it again before sending.',
    ],
    [
      'a malformed attachment reference',
      '[a.png](chats/c1/oops)',
      '> Attachment “a.png” had an invalid Crowbar reference when this draft was stashed. Attach it again before sending.',
    ],
  ])('replaces %s with a notice', (_, markdown, notice) => {
    expect(createPromptStash(markdown)?.markdown).toBe(notice)
  })

  it.each([
    ['a stored attachment', '![a](chats/c1/attachments/x-a.png)'],
    ['an uploaded attachment', '![a](threads/c1/attachments/x-a.png)'],
    ['an ordinary link', '[docs](https://example.com)'],
  ])('keeps %s as it is', (_, markdown) => {
    expect(createPromptStash(markdown)?.markdown).toBe(markdown)
  })
})

describe('addPromptStash', () => {
  it('puts the newest first and replaces a stash with the same id', () => {
    const items = addPromptStash([stash('a'), stash('b')], stash('b', 'newer'))

    expect(items.map((item) => [item.id, item.markdown])).toEqual([
      ['b', 'newer'],
      ['a', 'draft a'],
    ])
  })

  it('keeps the newest twenty', () => {
    const many = Array.from({ length: 20 }, (_, index) => stash(`s${index}`))

    const items = addPromptStash(many, stash('new'))

    expect(items).toHaveLength(20)
    expect(items[0].id).toBe('new')
    expect(items.map((item) => item.id)).not.toContain('s19')
  })
})

describe('stashPrompt and loadPromptStashes', () => {
  it('stores a draft for one chat and reads it back, newest first', () => {
    expect(stashPrompt(registry, 'w1', 'c1', 'first')).toBe(true)
    expect(stashPrompt(registry, 'w1', 'c1', 'second')).toBe(true)

    expect(loadPromptStashes('w1', 'c1').map((item) => item.markdown)).toEqual(['second', 'first'])
    expect(loadPromptStashes('w1', 'c2')).toEqual([])
  })

  it('refuses a draft that is empty', () => {
    expect(stashPrompt(registry, 'w1', 'c1', '  ')).toBe(false)
    expect(localStorage.getItem(KEY)).toBeNull()
  })

  it.each([
    ['not json', 'oops'],
    ['another version', JSON.stringify({ version: 2, items: [] })],
    ['no list', JSON.stringify({ version: 1 })],
    ['a bad item', JSON.stringify({ version: 1, items: [{ id: 'a' }] })],
    ['a blank draft', JSON.stringify({ version: 1, items: [stash('a', '   ')] })],
    [
      'an item with a bad date',
      JSON.stringify({ version: 1, items: [{ ...stash('a'), createdAt: 'x' }] }),
    ],
    [
      'too many items',
      JSON.stringify({ version: 1, items: Array.from({ length: 21 }, (_, i) => stash(`s${i}`)) }),
    ],
    [
      'a value over the size limit',
      JSON.stringify({ version: 1, items: [stash('a')], pad: 'x'.repeat(300_000) }),
    ],
  ])('discards stored data that is %s', (_, raw) => {
    localStorage.setItem(KEY, raw)

    expect(loadPromptStashes('w1', 'c1')).toEqual([])
    expect(localStorage.getItem(KEY)).toBeNull()
  })
})

describe('savePromptStashes', () => {
  it('round-trips rich markdown in a key scoped by encoded workspace and chat', () => {
    const item = createPromptStash(
      'Review this:\n\n![screen](chats/c1/attachments/screen.png)\n\n```ts\nconst ok = true\n```',
      { id: 'rich', now: NOW },
    )!

    expect(savePromptStashes(registry, 'workspace/one', 'chat:one', [item])).toBe(true)
    expect(localStorage.key(0)).toContain('workspace%2Fone:chat%3Aone')
    expect(loadPromptStashes('workspace/one', 'chat:one')).toEqual([item])
  })

  it('keeps workspace and chat stashes isolated', () => {
    savePromptStashes(registry, 'w1', 'c1', [stash('a')])

    expect(loadPromptStashes('w1', 'c1')).toHaveLength(1)
    expect(loadPromptStashes('w1', 'c2')).toEqual([])
    expect(loadPromptStashes('w2', 'c1')).toEqual([])
  })

  it('removes the entry when the list is emptied', () => {
    savePromptStashes(registry, 'w1', 'c1', [stash('a')])

    expect(savePromptStashes(registry, 'w1', 'c1', [])).toBe(true)

    expect(localStorage.getItem(KEY)).toBeNull()
  })

  it.each([
    ['an invalid item', [{ ...stash('a'), id: '' }]],
    ['more than twenty items', Array.from({ length: 21 }, (_, index) => stash(`s${index}`))],
  ])('refuses %s and writes nothing', (_, items) => {
    expect(savePromptStashes(registry, 'w1', 'c1', items)).toBe(false)
    expect(localStorage.getItem(KEY)).toBeNull()
  })

  it('refuses a value over the per-chat storage budget', () => {
    const big = Array.from({ length: 5 }, (_, index) => stash(`s${index}`, 'x'.repeat(60 * 1024)))

    expect(savePromptStashes(registry, 'w1', 'c1', big)).toBe(false)
  })

  it('refuses a write that would push all stashes past the total budget', () => {
    fillOtherStashes()

    expect(savePromptStashes(registry, 'w1', 'c1', [stash('a')])).toBe(false)
  })

  it('reports a storage that refuses writes', () => {
    vi.stubGlobal('localStorage', REFUSING_STORAGE)

    expect(savePromptStashes(registry, 'w1', 'c1', [stash('a')])).toBe(false)
    vi.unstubAllGlobals()
  })
})

describe('stash subscriptions', () => {
  it('notifies subscribers on a save until they unsubscribe', () => {
    const listener = vi.fn()
    const unsubscribe = subscribePromptStashes(registry, listener)

    savePromptStashes(registry, 'w1', 'c1', [stash('a')])
    unsubscribe()
    savePromptStashes(registry, 'w1', 'c1', [stash('b')])

    expect(listener).toHaveBeenCalledTimes(1)
  })

  it('does not notify on a refused save', () => {
    const listener = vi.fn()
    const unsubscribe = subscribePromptStashes(registry, listener)

    savePromptStashes(registry, 'w1', 'c1', [{ ...stash('a'), id: '' }])
    unsubscribe()

    expect(listener).not.toHaveBeenCalled()
  })

  it('serves the same snapshot until the stored value changes', () => {
    savePromptStashes(registry, 'w1', 'c1', [stash('a')])
    const first = promptStashesSnapshot(registry, 'w1', 'c1')

    expect(promptStashesSnapshot(registry, 'w1', 'c1')).toBe(first)
    savePromptStashes(registry, 'w1', 'c1', [stash('b')])
    expect(promptStashesSnapshot(registry, 'w1', 'c1')).not.toBe(first)
    expect(promptStashesSnapshot(registry, 'w1', 'c1').map((item) => item.id)).toEqual(['b'])
  })
})

describe('matchesPromptStashShortcut', () => {
  const event = (patch: object) => ({
    key: 's',
    metaKey: false,
    ctrlKey: false,
    shiftKey: false,
    altKey: false,
    repeat: false,
    ...patch,
  })

  it.each([
    ['command-s on a Mac', event({ metaKey: true }), true, true],
    ['control-s on a Mac', event({ ctrlKey: true }), true, false],
    ['control-s elsewhere', event({ ctrlKey: true }), false, true],
    ['command-s elsewhere', event({ metaKey: true }), false, false],
    ['capital S', event({ ctrlKey: true, key: 'S' }), false, true],
    ['with shift', event({ ctrlKey: true, shiftKey: true }), false, false],
    ['with alt', event({ ctrlKey: true, altKey: true }), false, false],
    ['held down', event({ ctrlKey: true, repeat: true }), false, false],
    ['another key', event({ ctrlKey: true, key: 'x' }), false, false],
  ])('%s', (_, keyEvent, macOS, expected) => {
    expect(matchesPromptStashShortcut(keyEvent, macOS)).toBe(expected)
  })
})
