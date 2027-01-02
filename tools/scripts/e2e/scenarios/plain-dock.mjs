import { assertEqual } from '../lib/wait.mjs'

const PAGE = '/src/__tests__/__fixtures__/chat/dock-page.tsx'
const behind = '#ff00ff'
const TINTS = [
  { mode: 'light', behind, plain: '#fcfcfa', surface: '#cfe0ec', raised: '#e6eff6' },
  { mode: 'dark', behind, plain: '#1c1c1a', surface: '#253a4d', raised: '#253a4d' },
]
const TEXT_CONTRAST = 4.5
const EDGE_CONTRAST = 3
const SIDE_CONTRAST = 1.15

const DOCKED = {
  'the message box': '[role="textbox"]',
  'the tray above': '[data-testid="agent-top-tray"] [data-testid="agent-todo-tray"]',
  'the tray below': '[data-testid="agent-bottom-tray"] li',
  'the switch': '[role="tablist"]',
}
const SURFACES = {
  'one line': DOCKED,
  'several lines': DOCKED,
  'a list': { ...DOCKED, 'the list': '[role="listbox"]' },
  'a file': { ...DOCKED, 'the file': 'button[aria-label="Remove notes.txt"]' },
  'a note': {
    ...DOCKED,
    'the note': '[data-testid="agent-session-note"]',
    'the error': '[role="alert"]',
  },
  offline: { ...DOCKED, 'the notice': '[data-testid="agent-offline-notice"]' },
  'queue paused': { ...DOCKED, 'the notice': '[data-testid="agent-queue-held"]' },
  refused: { ...DOCKED, 'the notice': '[data-testid="agent-send-failure"]' },
  signpost: { 'the signpost': '[role="status"]' },
  'a request': { 'the request': '[data-testid="agent-choice-stack"] :has(> button)' },
  'a terminal that waits': { 'the notice': '[data-testid="agent-terminal-wait"] p' },
  document: { 'the bar of the document': 'button[aria-label="Add to this message"]' },
  'new thread': {
    'the bar': '[data-testid="agent-selection-picker"]',
    'the switch': '[role="tablist"]',
    'the offline note': 'output',
  },
  'new thread list': { 'the list': '[role="listbox"]' },
  terminal: { 'the switch': '[role="tablist"]' },
}
const AGENT = '[data-testid="agent-selection-picker"]'
const UNTOUCHED = {
  'one line': {
    behind: { 'the agent': AGENT, 'the space': 'text:Harbour' },
    raised: { 'a card of the transcript': '[role="note"]' },
  },
  terminal: { behind: { 'the agent': AGENT, 'the space': 'text:Harbour' } },
  'new thread': { behind: { 'the page': '[role="textbox"]' } },
}
const WORDS = {
  'one line': {
    'the placeholder': '[data-slate-placeholder]',
    'a quiet word': '[data-testid="agent-queued-tray"] li > span',
  },
  offline: { 'the hint': '[data-testid="agent-failed-hint"]' },
  signpost: { 'the words': '[role="status"] span' },
  'a terminal that waits': { 'the words': '[data-testid="agent-terminal-wait"] p' },
}
const CHOSEN = '[data-slot="segmented-control-indicator"]'
const EDGES = {
  offline: '[data-testid="agent-top-tray"]',
  'queue paused': '[data-testid="agent-top-tray"]',
  refused: '[data-testid="agent-top-tray"]',
  signpost: '[role="status"]',
  'new thread': 'output',
  'a terminal that waits': '[data-testid="agent-terminal-wait"]',
}

const load = (page) => {
  import(page).then((loaded) => {
    window.dockPage = loaded
  })
  return true
}

const dress = ({ mode, surface, raised, behind }) => {
  const root = document.documentElement
  Object.defineProperty(navigator, 'userAgent', { value: 'iPhone', configurable: true })
  root.dataset.platform = 'ios'
  root.classList.toggle('dark', mode === 'dark')
  root.style.setProperty('--surface', surface)
  root.style.setProperty('--raised', raised)
  root.style.setProperty('--pane-background', `${surface}cc`)
  root.style.setProperty('--behind', behind)
  return true
}

const show = (name) => {
  window.dockPage.showShape(name)
  document.getElementById('dock-page').style.background = 'var(--behind)'
  return true
}

const painted = (selectors) => {
  const page = document.getElementById('dock-page')
  const ctx = new OffscreenCanvas(1, 1).getContext('2d', { willReadFrequently: true })
  const hex = () =>
    `#${[...ctx.getImageData(0, 0, 1, 1).data.slice(0, 3)].map((c) => c.toString(16).padStart(2, '0')).join('')}`
  const lay = (color) => {
    ctx.fillStyle = color
    ctx.fillRect(0, 0, 1, 1)
  }
  const find = (selector) =>
    selector.startsWith('text:')
      ? [...page.querySelectorAll('span')].find((e) => e.textContent === selector.slice(5))
      : page.querySelector(selector)
  const over = (node, color) => {
    const chain = []
    for (let at = node; at && at !== page.parentElement; at = at.parentElement) chain.unshift(at)
    for (const at of chain) lay(getComputedStyle(at).backgroundColor)
    if (color) lay(getComputedStyle(node)[color])
    return hex()
  }
  return Object.fromEntries(
    Object.entries(selectors).map(([name, selector]) => {
      const node = find(selector)
      if (!node) return [name, null]
      return [
        name,
        { ground: over(node), text: over(node, 'color'), edge: over(node, 'borderTopColor') },
      ]
    }),
  )
}

function luminance(hex) {
  const [r, g, b] = [1, 3, 5].map((at) => {
    const c = Number.parseInt(hex.slice(at, at + 2), 16) / 255
    return c <= 0.03928 ? c / 12.92 : ((c + 0.055) / 1.055) ** 2.4
  })
  return 0.2126 * r + 0.7152 * g + 0.0722 * b
}

function contrast(one, other) {
  const [low, high] = [luminance(one), luminance(other)].sort((a, b) => a - b)
  return (high + 0.05) / (low + 0.05)
}

function atLeast(found, wanted, what) {
  if (found < wanted) throw new Error(`${what}: contrast ${found.toFixed(2)}, want ${wanted}`)
}

function checkEach(found, check) {
  return Object.entries(found).flatMap(([surface, colors]) => {
    try {
      check(colors)
      return []
    } catch (error) {
      return [`${surface}: ${error.message}`]
    }
  })
}

function read(d, name, selectors) {
  return d.until(
    `${name} to be drawn whole`,
    (wanted) => {
      const found = window.paintedOf(wanted)
      return Object.values(found).every(Boolean) ? found : null
    },
    selectors,
  )
}

async function checkShape(d, name, tint) {
  await d.eval(dress, tint)
  await d.eval(show, name)
  const look = async (selectors, check) => checkEach(await read(d, name, selectors), check)
  const groundIs =
    (wanted) =>
    ({ ground }) =>
      assertEqual(ground, wanted, 'its ground')
  const untouched = Object.entries(UNTOUCHED[name] ?? {})
  const wrong = [
    await look(SURFACES[name], groundIs(tint.plain)),
    ...(await Promise.all(untouched.map(([kept, at]) => look(at, groundIs(tint[kept]))))),
    await look(WORDS[name] ?? {}, ({ text, ground }) =>
      atLeast(contrast(text, ground), TEXT_CONTRAST, 'its words'),
    ),
    await look(EDGES[name] ? { 'the notice': EDGES[name] } : {}, ({ edge, ground }) =>
      atLeast(contrast(edge, ground), EDGE_CONTRAST, 'its edge'),
    ),
    await look(SURFACES[name]['the switch'] ? { 'the chosen side': CHOSEN } : {}, ({ ground }) =>
      atLeast(contrast(ground, tint.plain), SIDE_CONTRAST, 'its mark'),
    ),
  ]
  return wrong.flat().map((words) => `${tint.mode}, ${name}, ${words}`)
}

export async function checkDock(d) {
  await d.eval(load, PAGE)
  await d.eval(new Function(`window.paintedOf = ${painted}; return true`))
  await d.until('the page of the dock', () => !!window.dockPage)
  const wrong = []
  for (const tint of TINTS) {
    for (const name of Object.keys(SURFACES)) wrong.push(...(await checkShape(d, name, tint)))
  }
  return wrong
}

export default {
  name: 'plain-dock',
  async run({ d }) {
    assertEqual((await checkDock(d)).join('\n'), '', 'what stands at the message box is plain')
  },
}
