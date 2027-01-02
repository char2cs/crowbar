import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { readFileSync } from 'node:fs'
import { forgetTyped } from '@/features/terminal/lib/input/phone-typing'
import { mountXterm } from '@/features/terminal/lib/xterm/mount-xterm'
import { iosKeyboard, shellLine } from '@/__tests__/__fixtures__/terminal/ios-keyboard'
import { setDevice } from '@/__tests__/__fixtures__/shell/set-device'

type Keyboard = ReturnType<typeof iosKeyboard>

const xtermStyles = readFileSync('node_modules/@xterm/xterm/css/xterm.css', 'utf8')

const releases: Array<() => void> = []

function mount() {
  const container = document.createElement('div')
  document.body.appendChild(container)
  const control = { isHeld: vi.fn(() => false), release: vi.fn() }
  const sent: string[] = []
  const mounted = mountXterm(
    container,
    {},
    {
      write: (data) => sent.push(data),
      control,
      links: { getRoot: () => '/repo', openFile: vi.fn(), onUrl: vi.fn() },
    },
  )
  releases.push(mounted.dispose)
  const textarea = mounted.terminal.textarea
  if (!textarea) throw new Error('xterm opened without its textarea')
  mounted.terminal.onData((data) => sent.push(data))
  textarea.focus()
  return {
    ...mounted,
    textarea,
    control,
    keyboard: iosKeyboard(textarea),
    sent: () => sent.join(''),
  }
}

beforeEach(() => {
  setDevice('phone')
  document.head.innerHTML = `<style>${xtermStyles}</style>`
})

afterEach(() => {
  releases.splice(0).forEach((release) => release())
  document.head.innerHTML = ''
  document.body.innerHTML = ''
  vi.restoreAllMocks()
})

describe('typing on the keyboard of an iPhone', () => {
  it.each<[string, (keyboard: Keyboard) => void, string]>([
    ['letters and spaces', (k) => k.type('ls -la'), 'ls -la'],
    [
      'a word the keyboard corrects',
      (k) => {
        k.type('teh')
        k.replace('teh', 'the')
        k.press(' ')
      },
      'the ',
    ],
    [
      'dictation that rewrites what it heard',
      (k) => {
        k.insert('wreck a')
        k.insert(' nice beach')
        k.replace('wreck a nice beach', 'recognise speech')
      },
      'recognise speech',
    ],
    [
      'a correction of a word before the last one',
      (k) => {
        k.insert('git stats now')
        k.replace('stats', 'status')
      },
      'git status now',
    ],
    [
      'swiped words with their spaces',
      (k) => {
        k.insert('hello')
        k.insert(' world')
        k.replace('world', 'word')
      },
      'hello word',
    ],
    [
      'delete held down',
      (k) => {
        k.insert('make build')
        k.erase(5)
      },
      'make ',
    ],
    [
      'a whole word deleted',
      (k) => {
        k.type('git commit')
        k.eraseWord()
      },
      'git ',
    ],
    ['a Japanese word', (k) => k.compose(['k', 'か', 'かん', 'かんじ', '漢字']), '漢字'],
    [
      'two compositions in a row',
      (k) => {
        k.compose(['に', 'にほん', '日本'])
        k.compose(['ご', '語'])
      },
      '日本語',
    ],
    [
      'a composition that takes back a word',
      (k) => {
        k.insert('かんじ')
        k.compose(['かんじ', '感じ'], 'かんじ')
      },
      '感じ',
    ],
    [
      'an emoji deleted as one',
      (k) => {
        k.insert('ok 👨‍👩‍👧')
        k.erase(1)
      },
      'ok ',
    ],
    [
      'an accent picked over the letter',
      (k) => {
        k.type('cafe')
        k.replace('e', 'é')
      },
      'café',
    ],
  ])('the shell has %s', (_case, typing, line) => {
    const { keyboard, sent } = mount()
    typing(keyboard)
    expect(shellLine(sent())).toBe(line)
  })

  it.each<[string, (keyboard: Keyboard) => void, string]>([
    ['delete on a line the shell filled itself', (k) => k.erase(3), '\x7f\x7f\x7f'],
    ['a word of such a line deleted', (k) => k.eraseWord(), '\x1b\x7f'],
    ['a new line spoken', (k) => k.lineBreak(), '\r'],
    ['several pasted lines', (k) => k.paste('a\nb\r\nc'), 'a\rb\rc'],
    ['Return', (k) => k.press('Enter'), '\r'],
    ['Shift and Return', (k) => k.press('Enter', { shiftKey: true }), '\x1b[13;2u'],
    ['Escape', (k) => k.press('Escape'), '\x1b'],
    ['Tab', (k) => k.press('Tab'), '\t'],
    ['an arrow', (k) => k.press('ArrowUp'), '\x1b[A'],
    ['Control and C', (k) => k.press('c', { ctrlKey: true, keyCode: 67 }), '\x03'],
    ['Option and B', (k) => k.press('b', { altKey: true, keyCode: 66, code: 'KeyB' }), '\x1bb'],
  ])('sends %s as before', (_case, typing, bytes) => {
    const { keyboard, sent } = mount()
    typing(keyboard)
    expect(sent()).toBe(bytes)
  })

  it('brackets a paste where the program asked for it', async () => {
    const { keyboard, sent, terminal } = mount()
    await new Promise<void>((done) => terminal.write('\x1b[?2004h', done))
    keyboard.paste('a\nb')
    expect(sent()).toBe('\x1b[200~a\rb\x1b[201~')
  })

  it.each([
    ['Enter', 'Enter'],
    ['an arrow', 'ArrowUp'],
    ['Tab', 'Tab'],
  ])('takes nothing back from before %s', (_case, key) => {
    const { keyboard, sent } = mount()
    keyboard.insert('make')
    keyboard.press(key)
    const before = sent().length
    keyboard.insert('teh')
    keyboard.replace('teh', 'the')
    expect(shellLine(sent().slice(before))).toBe('the')
  })

  it('does not erase the shell’s text after a long press selected some', () => {
    const { keyboard, sent, textarea } = mount()
    textarea.value = 'selected words'
    textarea.select()
    keyboard.type('a')
    expect(sent()).toBe('a')
  })

  it.each<[string, (keyboard: Keyboard) => void, string]>([
    ['a space in the middle and at the end', (k) => k.type('git status '), 'git status '],
    ['two spaces', (k) => k.type('a  b'), 'a  b'],
    ['letters with marks', (k) => k.type('é ñ'), 'é ñ'],
    ['an emoji of several signs', (k) => k.insert('👨‍👩‍👧 '), '👨‍👩‍👧 '],
    ['a no-break space that was typed', (k) => k.type('a\u00a0b'), 'a\u00a0b'],
    ['a no-break space that was pasted', (k) => k.paste('a\u00a0b\u00a0'), 'a\u00a0b\u00a0'],
  ])('sends %s as entered, with nothing taken back', (_case, typing, text) => {
    const { keyboard, sent } = mount()
    typing(keyboard)
    expect(sent()).toBe(text)
  })

  it.each([
    ['a letter', (k: Keyboard) => k.press('c'), '\x03'],
    ['a swiped letter', (k: Keyboard) => k.insert('d'), '\x04'],
    ['a sign with no chord', (k: Keyboard) => k.press('1'), '1'],
  ])('holds ctrl for %s and then lets go', (_case, typing, bytes) => {
    const { keyboard, sent, control } = mount()
    control.isHeld.mockReturnValueOnce(true)
    typing(keyboard)
    keyboard.press('c')
    expect(sent()).toBe(`${bytes}c`)
    expect(control.release).toHaveBeenCalledOnce()
  })

  it('lets go of ctrl after Return', () => {
    const { keyboard, control } = mount()
    control.isHeld.mockReturnValue(true)
    keyboard.press('Enter')
    expect(control.release).toHaveBeenCalled()
  })

  it('takes nothing back from before a key of the key row', () => {
    const { keyboard, sent, textarea } = mount()
    keyboard.insert('make')
    forgetTyped(textarea)
    keyboard.insert('teh')
    keyboard.replace('teh', 'the')
    expect(shellLine(sent())).toBe('makethe')
  })

  it('keeps the textarea large enough for an input method to edit', () => {
    const { textarea } = mount()
    expect([textarea.style.minWidth, textarea.style.minHeight]).toEqual(['1px', '1px'])
  })

  it('shows the marked text at the terminal and sends it only once it is chosen', () => {
    const { textarea, sent, terminal } = mount()
    const preview = () => terminal.element?.querySelector('.composition-view')
    textarea.dispatchEvent(new CompositionEvent('compositionstart', { bubbles: true }))
    textarea.dispatchEvent(
      new CompositionEvent('compositionupdate', { data: 'にほん', bubbles: true }),
    )

    expect(preview()?.textContent).toBe('にほん')
    expect(sent()).toBe('')

    textarea.value += '日本'
    textarea.dispatchEvent(new CompositionEvent('compositionend', { bubbles: true }))

    expect(preview()?.textContent).toBe('')
    expect(sent()).toBe('日本')
  })

  it('pastes what is dropped on the keyboard', () => {
    const { textarea, sent } = mount()
    textarea.dispatchEvent(
      new InputEvent('beforeinput', {
        inputType: 'insertFromDrop',
        data: 'one\ntwo',
        bubbles: true,
        cancelable: true,
      }),
    )
    expect(sent()).toBe('one\rtwo')
  })

  it('leaves the textarea as it was once disposed', () => {
    const { keyboard, sent, dispose } = mount()
    dispose()
    keyboard.insert('late')
    expect(sent()).toBe('')
  })
})
