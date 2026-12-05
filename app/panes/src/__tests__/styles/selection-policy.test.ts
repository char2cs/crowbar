import { readFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { afterEach, beforeAll, describe, expect, it } from 'vitest'

const selectionCss = readFileSync(
  join(dirname(fileURLToPath(import.meta.url)), '../../styles/selection.css'),
  'utf8',
)

function selectable(el: Element) {
  return getComputedStyle(el).getPropertyValue('user-select')
}

function mount(html: string) {
  document.body.innerHTML = html
  return (id: string) => document.getElementById(id)!
}

describe('selection policy', () => {
  beforeAll(() => {
    const style = document.createElement('style')
    style.textContent = selectionCss
    document.head.append(style)
  })

  afterEach(() => {
    document.body.innerHTML = ''
  })

  it('makes UI chrome non-selectable by default', () => {
    const el = mount(`
      <div id="composer"><button id="send"><span id="label">Send</span></button></div>
      <article id="tool-row"><span id="verb">Ran</span></article>
    `)
    for (const id of ['composer', 'send', 'label', 'tool-row', 'verb']) {
      expect(selectable(el(id))).toBe('none')
    }
  })

  it('makes everything under data-selectable selectable', () => {
    const el = mount(`
      <div id="message" data-selectable><p id="p"><code id="code">x</code></p></div>
      <div id="chrome">Run</div>
    `)
    for (const id of ['message', 'p', 'code']) expect(selectable(el(id))).toBe('text')
    expect(selectable(el('chrome'))).toBe('none')
  })

  it('keeps form fields and editable regions selectable', () => {
    const el = mount(`
      <div id="shell"><input id="input" /><textarea id="area"></textarea></div>
      <div id="editor" contenteditable="true"><p id="line"><b id="bold">hi</b></p></div>
      <div id="island" contenteditable="false">locked</div>
    `)
    for (const id of ['input', 'area', 'editor', 'line', 'bold']) {
      expect(selectable(el(id))).toBe('text')
    }
    expect(selectable(el('shell'))).toBe('none')
    expect(selectable(el('island'))).toBe('none')
  })
})
