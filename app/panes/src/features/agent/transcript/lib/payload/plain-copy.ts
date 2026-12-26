import type { ClipboardEvent } from 'react'

const ANCHOR = /\uFEFF/g

export function copyWithoutAnchors(event: ClipboardEvent<HTMLElement>) {
  const selection = window.getSelection()
  const text = selection?.toString() ?? ''
  const nothingAnchored = !selection || selection.rangeCount === 0 || !text.includes('\uFEFF')
  if (nothingAnchored) return
  const html = document.createElement('div')
  html.append(selection.getRangeAt(0).cloneContents())
  event.clipboardData.setData('text/plain', text.replace(ANCHOR, ''))
  event.clipboardData.setData('text/html', html.innerHTML.replace(ANCHOR, ''))
  event.preventDefault()
}
