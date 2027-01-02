import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { messageDaemon } from '@/__tests__/__fixtures__/chat/message/message-daemon'
import { messagePage } from '@/__tests__/__fixtures__/chat/message/message-page'

beforeEach(() => localStorage.clear())
afterEach(() => vi.restoreAllMocks())

const KEYS = 'crowbar:send:'
const keys = () =>
  Array.from({ length: localStorage.length }, (_, at) => localStorage.key(at) ?? '').filter((key) =>
    key.startsWith(KEYS),
  )

async function opened(daemon = messageDaemon()) {
  const page = await messagePage(daemon)
  await page.open()
  return { daemon, page }
}

describe('a take-back whose answer was lost', () => {
  it('gives the text back of a message that had left the queue', async () => {
    const { daemon, page } = await opened()
    await page.send('hello')
    daemon.run(daemon.idOf('hello'))
    await page.readFeed()
    daemon.next('answer', 'request')
    await page.escape()
    expect(page.box()).toBe('')

    await page.readFeed()

    expect(page.box()).toBe('hello')
    expect(keys()).toEqual([])
  })

  it.each([
    { name: 'Edit again', again: 'edit' as const, box: 'hello' },
    { name: 'Remove after it', again: 'remove' as const, box: '' },
  ])('leaves the text in the box as often as it was asked for: $name', async ({ again, box }) => {
    const { daemon, page } = await opened()
    await page.send('hello')
    await page.readFeed()
    daemon.next('answer', 'request')
    await page.edit('hello')

    await page[again]('hello')
    await page.readFeed()
    await page.relink()

    expect(page.box()).toBe(box)
    expect(keys()).toEqual([])
  })

  it('leaves no mark when it never reached the daemon', async () => {
    const { daemon, page } = await opened()
    await page.send('hello')
    await page.readFeed()
    daemon.next('request', 'request')
    await page.edit('hello')
    await page.relink()

    daemon.takeBackElsewhere(daemon.idOf('hello'))
    await page.readFeed()
    await page.relink()

    expect(page.box()).toBe('')
    expect(keys()).toEqual([])
  })

  it('gives the text to one of two pages', async () => {
    const { daemon, page } = await opened()
    await page.send('hello')
    await page.readFeed()
    daemon.next('answer', 'request')
    await page.edit('hello')
    const other = await messagePage(daemon)

    await Promise.all([other.open(), page.relink()])

    expect(page.box()).toBe('hello')
  })
})

describe('what two pages of one thread keep', () => {
  it('outlives both, whatever the other one sends', async () => {
    const { daemon, page } = await opened()
    const other = await messagePage(daemon)
    await other.open()
    daemon.next('request', 'request', 'request', 'request')
    await page.send('from the first')
    await other.send('from the second')

    const later = await messagePage(daemon)
    daemon.next('request')
    await later.open()

    expect(later.unsure()).toEqual(['from the first', 'from the second'])
  })
})

describe('a message whose answer was lost', () => {
  it('closes though its row lies before what the page has loaded', async () => {
    const { daemon, page } = await opened()
    daemon.next('answer', 'request')
    await page.send('continue')
    expect(page.unsure()).toEqual(['continue'])

    await page.relink()

    expect(page.unsure()).toEqual([])
    expect(page.box()).toBe('')
  })

  it('is another message when the same words are typed again', async () => {
    const { daemon, page } = await opened()
    daemon.next('answer', 'request')
    await page.send('continue')

    await page.send('continue')

    expect(new Set(daemon.sent).size).toBe(2)
  })

  it('comes back to the box when the daemon never heard of it', async () => {
    const { daemon, page } = await opened()
    daemon.next('request', 'request')
    await page.send('hello')
    expect(page.unsure()).toEqual(['hello'])

    await page.relink()

    expect(page.box()).toBe('hello')
    expect(page.unsure()).toEqual([])
  })

  it('keeps its id when sending it again is refused', async () => {
    const { daemon, page } = await opened()
    daemon.next('answer', 'request')
    await page.send('hello')
    daemon.next({ status: 401 }, 'request')
    await page.sendAgain('hello')

    expect(page.isRefused()).toBe(true)
    expect(page.unsure()).toEqual(['hello'])
    await page.sendAgain('hello')

    expect(new Set(daemon.sent).size).toBe(1)
    expect(keys()).toEqual([])
  })

  it('says when this device could not keep it', async () => {
    const { daemon, page } = await opened()
    vi.spyOn(localStorage, 'setItem').mockImplementation(() => {
      throw new DOMException('full', 'QuotaExceededError')
    })
    daemon.next('request', 'request')
    await page.send('hello')
    expect(page.isUnsaved()).toBe(true)
  })
})

describe('an older daemon that knows no such question', () => {
  it('leaves a message open until its row comes, and ends nothing', async () => {
    const { daemon, page } = await opened(messageDaemon({ isOlder: true }))
    daemon.next('answer')
    await page.send('hello')
    expect(page.unsure()).toEqual(['hello'])
    daemon.run(daemon.idOf('hello'))

    await page.edit('hello')
    expect(page.box()).toBe('')
    expect(page.unsure()).toEqual(['hello'])

    await page.readFeed()
    expect(page.unsure()).toEqual([])
  })

  it('lets go of a message that is dismissed', async () => {
    const { daemon, page } = await opened(messageDaemon({ isOlder: true }))
    daemon.next('request')
    await page.send('hello')
    await page.remove('hello')
    expect(page.unsure()).toEqual([])
    expect(keys()).toEqual([])
  })
})

describe('a message that has not left yet', () => {
  it('goes out by itself, in order, once the computer of its thread is known', async () => {
    const { daemon, page } = await opened()
    page.forgetHost()
    await page.send('first')
    await page.send('second')
    expect(page.sending()).toEqual(['first', 'second'])
    expect(page.unsure()).toEqual([])
    expect(daemon.sent).toEqual([])

    await page.learnHost()

    expect(daemon.sent.map((sent) => sent.split('#')[0])).toEqual(['first', 'second'])
    expect(page.sending()).toEqual([])
    expect(keys()).toEqual([])
  })

  it('outlives its page and goes out once, under its one id', async () => {
    const { daemon, page } = await opened()
    page.linkDown()
    await page.send('first')
    const later = await messagePage(daemon)
    later.linkDown()
    await later.open()
    expect(later.sending()).toEqual(['first'])

    await later.linkUp()
    await page.linkUp()

    expect(new Set(daemon.sent).size).toBe(1)
    expect(later.unsure()).toEqual([])
  })

  it('can be taken back without asking anyone', async () => {
    const { daemon, page } = await opened()
    page.linkDown()
    await page.send('first')
    await page.escape()
    expect(page.box()).toBe('first')

    await page.linkUp()

    expect(daemon.sent).toEqual([])
    expect(keys()).toEqual([])
  })
})
