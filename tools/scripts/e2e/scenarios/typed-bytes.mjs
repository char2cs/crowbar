import { readFileSync } from 'node:fs'
import { resumeThread } from '../lib/fixture.mjs'
import { typedFile } from '../lib/stub-provider.mjs'
import { newThread } from '../lib/ui.mjs'
import { assertEqual, until } from '../lib/wait.mjs'

const FAMILY = '\u{1F468}\u200D\u{1F469}\u200D\u{1F467}'
const DEVICES = {
  phone: 'Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X)',
  computer: '',
}

const become = (agent) => {
  delete navigator.userAgent
  if (agent) Object.defineProperty(navigator, 'userAgent', { configurable: true, get: () => agent })
}

const openTerminal = () => {
  const isReached = (one) => {
    const { left, top, width, height } = one.getBoundingClientRect()
    return one.contains(document.elementFromPoint(left + width / 2, top + height / 2))
  }
  const screen = [...document.querySelectorAll('.xterm')].find(isReached)
  const field = screen?.querySelector('textarea')
  field?.focus()
  if (field) return screen.textContent.includes('ready') && document.activeElement === field
  const tabs = [...document.querySelectorAll('[role="tab"][aria-label="Terminal"]')]
  tabs.find(isReached)?.click()
  return false
}

const pasteText = (text) => {
  const clipboardData = new DataTransfer()
  clipboardData.setData('text/plain', text)
  const paste = new ClipboardEvent('paste', { clipboardData, bubbles: true })
  document.activeElement.dispatchEvent(paste)
}

const insert = (text) => (d) => d.type(text)
const erase = (d) => d.strike('Backspace')
const paste = (text) => (d) => d.eval(pasteText, text)

const typed = (text) => [...text].map(insert)

const LINES = [
  { name: 'spaces', steps: [...typed('git status ')], line: 'git status ' },
  { name: 'two spaces', steps: [...typed('a  b')], line: 'a  b' },
  { name: 'letters with marks', steps: [...typed('é ñ')], line: 'é ñ' },
  {
    name: 'an emoji of several signs',
    steps: [insert(FAMILY), ...typed(' x')],
    line: `${FAMILY} x`,
  },
  { name: 'a letter with a mark erased', steps: [...typed('né'), erase, insert('o')], line: 'no' },
  { name: 'a wide letter erased', steps: [insert('n語'), erase, insert('o')], line: 'no' },
  {
    name: 'a no-break space erased',
    steps: [...typed('a\u00A0'), erase, ...typed(' b')],
    line: 'a b',
  },
  { name: 'a no-break space pasted', steps: [paste('a\u00A0b\u00A0')], line: 'a\u00A0b\u00A0' },
]

async function checkLine({ d, home }, { device, name, steps, line }) {
  const bytes = () => readFileSync(typedFile(home))
  const before = bytes().length
  for (const step of steps) await step(d)
  await d.strike('Enter')
  const sent = await until(`${name} to arrive`, () => {
    const arrived = bytes().subarray(before)
    return arrived.includes('\n') ? arrived : null
  })
  assertEqual(
    sent.toString('hex'),
    Buffer.from(`${line}\n`).toString('hex'),
    `${name}, typed on the ${device}, is ${JSON.stringify(sent.toString())}`,
  )
}

export default {
  name: 'typed-bytes',
  async run(context) {
    const { d, daemon, space } = context
    for (const [device, agent] of Object.entries(DEVICES)) {
      await d.eval(become, agent)
      const thread = await newThread(d, await space(`typed-${device}`))
      await resumeThread(daemon, thread)
      await d.until('the terminal to be typed into', openTerminal)
      for (const line of LINES) await checkLine(context, { device, ...line })
    }
  },
}
