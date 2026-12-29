import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { domAgentBody } from '@/features/browser/lib/dom/dom-agent'
import type { DomOp } from '@/features/browser/lib/dom/dom-op'
import type { PointerOp } from '@/features/browser/lib/dom/pointer-op'
import type { PickResult } from '@/features/browser/lib/dom/pick-result'
import { required } from '@/__tests__/__fixtures__/required'

const AsyncFunction = Object.getPrototypeOf(async () => {}).constructor as new (
  body: string,
) => () => Promise<unknown>

function run<T = unknown>(op: DomOp | PointerOp, args: Record<string, unknown> = {}): Promise<T> {
  return new AsyncFunction(domAgentBody(op, args))() as Promise<T>
}

function refOf(snapshot: unknown, needle: string): string {
  const line = String(snapshot)
    .split('\n')
    .find((l) => l.includes(needle))
  const ref = line?.match(/\[(e\d+)\]/)?.[1]
  if (!ref) throw new Error(`no ref for ${needle} in:\n${String(snapshot)}`)
  return ref
}

describe('dom agent', () => {
  beforeEach(() => {
    document.body.innerHTML = ''
    document.title = 'Test page'
  })

  describe('snapshot', () => {
    it('lists roles, names, values and links, with refs on what can be acted on', async () => {
      document.body.innerHTML = `
      <h1>Welcome</h1>
      <a href="https://example.com/next">Next page</a>
      <label for="q">Search</label><input id="q" type="text" value="cats">
      <input type="checkbox" aria-label="Agree" checked>
      <input type="password" aria-label="Secret" value="hunter2">
      <button disabled>Save</button>
      <p>Some visible text</p>`
      const out = String(await run('snapshot'))
      expect(out).toContain('Page: Test page')
      expect(out).toContain('- heading "Welcome" level=1')
      expect(out).toMatch(/- link "Next page" \[e\d+\] href="https:\/\/example.com\/next"/)
      expect(out).toMatch(/- textbox "Search" \[e\d+\] value="cats"/)
      expect(out).toMatch(/- checkbox "Agree" \[e\d+\] checked/)
      expect(out).toMatch(/- button "Save" \[e\d+\] disabled/)
      expect(out).toContain('- text: "Some visible text"')
      expect(out).not.toContain('hunter2')
    })

    it('leaves hidden content out', async () => {
      document.body.innerHTML = `
      <button style="display:none">Ghost</button>
      <div aria-hidden="true"><button>Aria ghost</button></div>
      <script>var x = 1</script><button>Real</button>`
      const out = String(await run('snapshot'))
      expect(out).toContain('Real')
      expect(out).not.toContain('Ghost')
      expect(out).not.toContain('var x')
    })

    it('keeps an element on the same ref across snapshots', async () => {
      document.body.innerHTML = '<button>One</button><button>Two</button>'
      const first = await run('snapshot')
      document.body.insertAdjacentHTML('afterbegin', '<button>Zero</button>')
      const second = await run('snapshot')
      expect(refOf(second, '"Two"')).toBe(refOf(first, '"Two"'))
    })

    it('is bounded and says so', async () => {
      document.body.innerHTML = Array.from({ length: 400 }, (_, i) => `<p>row ${i}</p>`).join('')
      const out = String(await run('snapshot', { maxChars: 1000 }))
      expect(out.length).toBeLessThan(1400)
      expect(out).toMatch(/\.\.\. \[truncated: \d+ more lines not shown\]/)
    })
  })

  describe('actions', () => {
    let userIsHere = false
    beforeEach(() => {
      userIsHere = false
      vi.spyOn(document, 'hasFocus').mockImplementation(() => userIsHere)
    })
    afterEach(() => vi.restoreAllMocks())

    it.each([
      ['clicks', 'click', {}],
      ['types', 'type', { text: 'x' }],
    ] as const)(
      'leaves the caret where the user types in the same page when it %s elsewhere',
      async (_case, op, args) => {
        document.body.innerHTML = `
        <input id="mine" value="half a line">
        <form><input aria-label="Other"><input id="next"></form>`
        const mine = document.getElementById('mine') as HTMLInputElement
        const submitted = vi.fn((event: Event) => event.preventDefault())
        document.querySelector('form')?.addEventListener('submit', submitted)
        mine.focus()
        mine.setSelectionRange(2, 6)
        userIsHere = true
        const left = vi.fn()
        const pressed = vi.fn()
        mine.addEventListener('blur', left)
        mine.addEventListener('keydown', pressed)
        await run(op, { ref: refOf(await run('snapshot'), '"Other"'), ...args })
        await run('press_key', { key: 'Enter' })
        await run('press_key', { key: 'Tab' })
        expect(submitted).toHaveBeenCalledOnce()
        expect(left).not.toHaveBeenCalled()
        expect(pressed).not.toHaveBeenCalled()
        expect([mine.selectionStart, mine.selectionEnd]).toEqual([2, 6])
      },
    )

    it('never presses a key in the field the user types in', async () => {
      document.body.innerHTML = '<form><input id="mine"></form>'
      const mine = document.getElementById('mine') as HTMLInputElement
      const pressed = vi.fn()
      mine.addEventListener('keydown', pressed)
      mine.focus()
      userIsHere = true
      await run('press_key', { key: 'Enter' })
      expect(pressed).not.toHaveBeenCalled()
    })

    it('clicks the element a ref names', async () => {
      document.body.innerHTML = '<button id="b">Go</button>'
      let clicks = 0
      document.getElementById('b')?.addEventListener('click', () => clicks++)
      const ref = refOf(await run('snapshot'), '"Go"')
      expect(await run('click', { ref })).toBe('clicked button "Go"')
      expect(clicks).toBe(1)
    })

    it('refuses a ref that left the page and asks for a new snapshot', async () => {
      document.body.innerHTML = '<button id="b">Go</button>'
      const ref = refOf(await run('snapshot'), '"Go"')
      document.body.innerHTML = ''
      await expect(run('click', { ref })).rejects.toThrow(/take a new snapshot/)
      await expect(run('click', { ref: 'e999' })).rejects.toThrow(/take a new snapshot/)
    })

    it('types into a field, fires input and change, and can submit its form', async () => {
      document.body.innerHTML = '<form><input id="q" aria-label="Query"></form>'
      const events: string[] = []
      const input = document.getElementById('q') as HTMLInputElement
      input.addEventListener('input', () => events.push(`input:${input.value}`))
      input.addEventListener('change', () => events.push('change'))
      let submitted = false
      document.querySelector('form')?.addEventListener('submit', (e) => {
        e.preventDefault()
        submitted = true
      })
      const ref = refOf(await run('snapshot'), '"Query"')

      await run('type', { ref, text: 'hello', submit: true })
      expect(input.value).toBe('hello')
      expect(events).toEqual(['input:hello', 'change'])
      expect(submitted).toBe(true)
    })

    it('selects an option by its text and sends checkboxes to click', async () => {
      document.body.innerHTML =
        '<select aria-label="Size"><option value="s">Small</option><option value="l">Large</option></select><input type="checkbox" aria-label="Opt">'
      const snap = await run('snapshot')
      await run('type', { ref: refOf(snap, '"Size"'), text: 'Large' })
      expect((document.querySelector('select') as HTMLSelectElement).value).toBe('l')
      await expect(run('type', { ref: refOf(snap, '"Opt"'), text: 'x' })).rejects.toThrow(
        /browser_click/,
      )
    })

    it('presses keys at the focused element', async () => {
      document.body.innerHTML = '<input id="a">'
      const input = document.getElementById('a') as HTMLInputElement
      input.focus()
      const keys: string[] = []
      input.addEventListener('keydown', (e) => keys.push(e.key))
      await run('press_key', { key: 'Escape' })
      expect(keys).toEqual(['Escape'])
    })

    it('scrolls an element into view or the page by direction', async () => {
      document.body.innerHTML = '<button>Far</button>'
      let scrolled = 0
      required(document.querySelector('button')).scrollIntoView = () => void scrolled++
      vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
      const ref = refOf(await run('snapshot'), '"Far"')
      expect(String(await run('scroll', { ref }))).toMatch(/^scrolled to/)
      expect(scrolled).toBe(1)
      expect(String(await run('scroll', { direction: 'bottom' }))).toMatch(/^scrolled to/)
    })
  })

  describe('wait', () => {
    it.each([
      ['selector', '#x'],
      ['text', 'hi there'],
    ])('resolves at once when the %s condition already holds', async (condition, value) => {
      document.body.innerHTML = '<p id="x">hi there</p>'
      await expect(run('wait', { condition, value })).resolves.toContain('already')
    })

    it('resolves when a mutation makes the selector appear', async () => {
      const waiting = run('wait', { condition: 'selector', value: '#late', timeoutMs: 5000 })
      queueMicrotask(() => document.body.insertAdjacentHTML('beforeend', '<i id="late"></i>'))
      await expect(waiting).resolves.toContain('satisfied')
    })

    it.each([
      ['fails at its deadline', { condition: 'text', value: 'never', timeoutMs: 1 }, /timed out/],
      ['rejects an unknown condition', { condition: 'vibes' }, /unknown wait condition/],
    ])('%s', async (_case, args, message) => {
      await expect(run('wait', args)).rejects.toThrow(message)
    })
  })

  it('rejects an unknown op', async () => {
    await expect(run('nope' as DomOp)).rejects.toThrow(/unknown browser op/)
  })
})

describe('pointer agent', () => {
  type Rect = [number, number, number, number]
  const rects = new WeakMap<Element, Rect>()
  function place(el: Element, rect: Rect): Element {
    rects.set(el, rect)
    return el
  }
  const $ = (selector: string) => document.querySelector(selector) as HTMLElement

  beforeEach(() => {
    document.body.innerHTML = ''
    document.title = 'Test page'
    vi.spyOn(Element.prototype, 'getBoundingClientRect').mockImplementation(function (
      this: Element,
    ) {
      const [x, y, w, h] = rects.get(this) ?? [0, 0, 0, 0]
      return { x, y, left: x, top: y, width: w, height: h, right: x + w, bottom: y + h } as DOMRect
    })
  })

  afterEach(async () => {
    await run('cancelPick')
    vi.restoreAllMocks()
  })

  type Point = [number, number]
  function mouse(type: string, target: EventTarget, [x, y]: Point, init: MouseEventInit = {}) {
    target.dispatchEvent(
      new MouseEvent(type, { bubbles: true, cancelable: true, clientX: x, clientY: y, ...init }),
    )
  }
  function click(target: Element, point: Point = [1, 1], init: MouseEventInit = {}) {
    mouse('mousedown', target, point, init)
    mouse('mouseup', target, point, init)
    mouse('click', target, point, init)
  }
  const overlay = () => document.querySelector('[data-crowbar-pick]')

  describe('pick: element', () => {
    it('captures the clicked element as a compact item without firing the page handlers', async () => {
      document.body.innerHTML = `
      <h1>Checkout</h1>
      <section class="summary"><h2>Order summary</h2><button id="pay">Pay now</button></section>`
      const pay = place($('#pay'), [640, 300, 80, 30]) as HTMLElement
      const onPage = vi.fn()
      document.addEventListener('click', onPage)
      document.addEventListener('mousedown', onPage)

      const pending = run<PickResult | null>('pick')
      await Promise.resolve()
      expect(overlay()).not.toBeNull()
      click(pay)
      const result = await pending

      expect(onPage.mock.calls.map((c) => c[0].type)).toEqual([])
      expect(overlay()).toBeNull()
      expect(result).toMatchObject({
        kind: 'element',
        title: 'Test page',
        more: 0,
        box: [640, 300, 80, 30],
        items: [
          {
            s: '#pay',
            tag: 'button',
            role: 'button',
            name: 'Pay now',
            text: 'Pay now',
            r: [640, 300, 80, 30],
            h: 'Order summary',
            i: 0,
          },
        ],
      })
      document.removeEventListener('click', onPage)
      document.removeEventListener('mousedown', onPage)
    })

    it('cancels on Escape and leaves nothing behind', async () => {
      document.body.innerHTML = '<button>One</button>'
      const pending = run<PickResult | null>('pick')
      await Promise.resolve()
      window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
      expect(await pending).toBeNull()
      expect(overlay()).toBeNull()

      const onPage = vi.fn()
      document.addEventListener('click', onPage)
      click($('button'))
      expect(onPage).toHaveBeenCalled()
      document.removeEventListener('click', onPage)
    })

    it('ends with null when the page is torn down mid-pick', async () => {
      const pending = run<PickResult | null>('pick')
      await Promise.resolve()
      window.dispatchEvent(new Event('pagehide'))
      expect(await pending).toBeNull()
      expect(overlay()).toBeNull()
    })

    it('cancelPick resolves the pending pick and reports whether one was active', async () => {
      const pending = run<PickResult | null>('pick')
      await Promise.resolve()
      expect(await run('cancelPick')).toBe(true)
      expect(await pending).toBeNull()
      expect(await run('cancelPick')).toBe(false)
    })
  })

  describe('pick: multi', () => {
    it('collects with Shift+click, removes a repeat, and finishes on Enter', async () => {
      document.body.innerHTML = '<p id="a">A</p><p id="b">B</p><p id="c">C</p>'
      place($('#a'), [0, 0, 10, 10])
      place($('#b'), [20, 0, 10, 10])
      place($('#c'), [40, 0, 10, 10])
      const pending = run<PickResult | null>('pick')
      await Promise.resolve()
      click($('#a'), [1, 1], { shiftKey: true })
      click($('#b'), [21, 1], { shiftKey: true })
      click($('#c'), [41, 1], { shiftKey: true })
      click($('#b'), [21, 1], { shiftKey: true })
      window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
      const result = await pending

      expect(result?.kind).toBe('multi')
      expect(result?.items.map((i) => i.s)).toEqual(['#a', '#c'])
      expect(result?.box).toEqual([0, 0, 50, 10])
    })

    it('caps items at 10 and counts the rest in more', async () => {
      document.body.innerHTML = Array.from({ length: 13 }, (_, n) => `<i id="n${n}">${n}</i>`).join(
        '',
      )
      const pending = run<PickResult | null>('pick')
      await Promise.resolve()
      for (let n = 0; n < 13; n++) {
        click(place($(`#n${n}`), [n * 10, 0, 8, 8]) as HTMLElement, [n * 10, 1], { shiftKey: true })
      }
      window.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
      const result = await pending
      expect(result?.items).toHaveLength(10)
      expect(result?.more).toBe(3)
    })
  })

  describe('pick: region', () => {
    const table = () => {
      document.body.innerHTML = `
      <table id="t"><thead><tr><th>Item</th><th>Price</th></tr></thead>
      <tbody id="body">
        <tr><td>Pro plan</td><td>$29</td></tr>
        <tr><td>Seats</td><td>$2</td></tr>
        <tr><td>Total</td><td>$31</td></tr>
      </tbody></table><p id="outside">Footer</p>`
      place($('#t'), [0, 0, 200, 190])
      place($('thead'), [0, 0, 200, 100])
      place($('#body'), [0, 100, 200, 90])
      $('#body')
        .querySelectorAll('tr')
        .forEach((row, n) => {
          place(row, [0, 100 + n * 30, 200, 30])
          row.querySelectorAll('td').forEach((td, c) => place(td, [c * 100, 100 + n * 30, 100, 30]))
        })
      place($('#outside'), [0, 300, 200, 20])
    }

    async function drag(from: [number, number], to: [number, number]) {
      const pending = run<PickResult | null>('pick')
      await Promise.resolve()
      mouse('mousedown', document.body, from)
      mouse('mousemove', document.body, to)
      expect(overlay()?.children[2]).toHaveProperty('style.display', 'block')
      mouse('mouseup', document.body, to)
      return pending
    }

    it('keeps the outermost fully-enclosed element instead of every cell', async () => {
      table()
      const result = await drag([0, 98], [210, 195])
      expect(result?.kind).toBe('region')
      expect(result?.items.map((i) => i.tag)).toEqual(['tbody'])
      expect(result?.box).toEqual([0, 98, 210, 97])
    })

    it('applies the 60% rule: a mostly-covered row is in, a half-covered one is out', async () => {
      table()
      const mostly = await drag([0, 100], [200, 150])
      expect(mostly?.items.map((i) => i.text)).toEqual(['Pro plan$29', 'Seats$2'])
      const half = await drag([0, 100], [200, 145])
      expect(half?.items.map((i) => i.text)).toEqual(['Pro plan$29'])
    })

    it('collapses a crowd of siblings into their parent when it fills the box', async () => {
      document.body.innerHTML = `<ul id="list">${Array.from({ length: 14 }, (_, n) => `<li>Row ${n}</li>`).join('')}</ul>`
      place($('#list'), [0, 0, 100, 140])
      document.querySelectorAll('li').forEach((li, n) => place(li, [0, n * 10, 100, 10]))
      const result = await drag([0, 0], [100, 140])
      expect(result?.items.map((i) => i.tag)).toEqual(['ul'])
    })
  })

  describe('pick: text', () => {
    it('reports the selected text with its container', async () => {
      document.body.innerHTML = '<p id="p">Hello brave new world</p>'
      place($('#p'), [10, 10, 200, 20])
      const range = document.createRange()
      range.selectNodeContents($('#p'))
      const selection = window.getSelection()!
      selection.removeAllRanges()
      selection.addRange(range)

      const pending = run<PickResult | null>('pick')
      await Promise.resolve()
      mouse('mousedown', $('#p'), [12, 12], { altKey: true })
      mouse('mouseup', $('#p'), [80, 12], { altKey: true })
      const result = await pending

      expect(result).toMatchObject({ kind: 'text', quote: 'Hello brave new world' })
      expect(result?.items[0]).toMatchObject({ s: '#p', tag: 'p' })
    })
  })

  describe('selectors', () => {
    async function selectorOf(el: Element): Promise<string> {
      const pending = run<PickResult | null>('pick')
      await Promise.resolve()
      click(place(el, [1, 1, 5, 5]) as HTMLElement)
      return required(await pending).items[0].s
    }

    it('prefers id, then data-testid, then aria-label', async () => {
      document.body.innerHTML = `
      <div data-testid="card"><span>x</span></div>
      <button aria-label="Close dialog">x</button>`
      expect(await selectorOf($('[data-testid]'))).toBe('[data-testid="card"]')
      expect(await selectorOf($('button'))).toBe('button[aria-label="Close dialog"]')
    })

    it('builds a short unique class and nth-of-type chain, ignoring generated classes', async () => {
      document.body.innerHTML = `
      <main><section class="summary css-1a2b3c"><p>one</p><p>two</p></section>
      <section class="other"><p>three</p><p>four</p></section></main>`
      const target = document.querySelectorAll('p')[1]
      const selector = await selectorOf(target)
      expect(selector).toBe('section.summary:nth-of-type(1) > p:nth-of-type(2)')
      expect(document.querySelector(selector)).toBe(target)
    })

    it('stays within 120 characters and still finds the element', async () => {
      const deep = Array.from({ length: 30 }, () => '<div class="layer-wrapper-segment">').join('')
      document.body.innerHTML = `${deep}<b>deep</b>${'</div>'.repeat(30)}`
      const selector = await selectorOf($('b'))
      expect(selector.length).toBeLessThanOrEqual(120)
      expect(document.querySelector(selector)).toBe($('b'))
    })
  })

  describe('resolve', () => {
    const item = (over: Record<string, unknown>) => ({
      s: '',
      tag: 'button',
      text: '',
      h: '',
      i: 0,
      ...over,
    })

    it('finds an item by selector and hands out a ref the click op can use', async () => {
      document.body.innerHTML = '<button id="go">Go</button>'
      const onClick = vi.fn()
      $('#go').addEventListener('click', onClick)
      const out = await run<{ items: { found: boolean; ref: string; matchedBy: string }[] }>(
        'resolve',
        { items: [item({ s: '#go', text: 'Go' })], detail: 'refs' },
      )
      expect(out.items[0]).toMatchObject({ found: true, matchedBy: 'selector' })
      expect(out.items[0].ref).toMatch(/^e\d+$/)

      await run('click', { ref: out.items[0].ref })
      expect(onClick).toHaveBeenCalledTimes(1)
    })

    it('falls back to the fingerprint after the selector stops matching', async () => {
      document.body.innerHTML = '<h2>Plans</h2><div><button class="old">Upgrade</button></div>'
      const out = await run<{ items: { found: boolean; matchedBy: string }[] }>('resolve', {
        items: [item({ s: 'button.old.gone', text: 'Upgrade', h: 'Plans' })],
      })
      expect(out.items[0]).toMatchObject({ found: true, matchedBy: 'fingerprint' })
    })

    it('does not accept a selector hit whose text changed, and reports a miss', async () => {
      document.body.innerHTML = '<button id="go">Something else</button>'
      const out = await run<{ items: { found: boolean }[] }>('resolve', {
        items: [item({ s: '#go', text: 'Go' }), item({ s: '#nope', text: 'Absent' })],
      })
      expect(out.items).toEqual([{ found: false }, { found: false }])
    })

    it('returns text, styles and html on request, truncating long html', async () => {
      document.body.innerHTML = `<div id="big" style="color: red">${'x'.repeat(3000)}</div>`
      const args = { items: [item({ s: '#big', tag: 'div', text: 'x'.repeat(80) })] }
      const read = async (detail: string) =>
        (await run<{ items: Record<string, unknown>[] }>('resolve', { ...args, detail })).items[0]

      expect((await read('text')).text).toHaveLength(1000)
      expect((await read('styles')).styles).toMatchObject({ color: 'rgb(255, 0, 0)' })
      const html = await read('html')
      expect(String(html.html)).toHaveLength(2000)
      expect(html.truncated).toBe(true)
    })
  })
})
