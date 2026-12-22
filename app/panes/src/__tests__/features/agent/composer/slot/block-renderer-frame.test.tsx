import { fireEvent, render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { BlockRendererFrame } from '@/features/agent/composer/slot/block-renderer-frame'

const RENDERER = { extensionId: 'draw', lang: 'sketch', entry: 'ui/block.html' }

function sourceOf(frame: HTMLIFrameElement) {
  const { hash } = new URL(frame.src)
  expect(hash.startsWith('#source=')).toBe(true)
  return decodeURIComponent(hash.slice('#source='.length))
}

describe('BlockRendererFrame', () => {
  it('draws the bundle entry of the extension in a sandboxed frame', () => {
    render(<BlockRendererFrame renderer={RENDERER} source="raw" />)
    const frame = document.querySelector('iframe')!
    expect(new URL(frame.src).pathname).toBe('/panes/ext/draw/ui/block.html')
    expect(frame.getAttribute('sandbox')).toBe('allow-scripts')
  })

  it.each([
    ['line breaks', 'a\nb\r\n\tc'],
    ['a hash and a query', '# title ?q=1&r=2#end'],
    ['quotes and markup', `"double" 'single' <b>\\</b>`],
    ['percent escapes', '100% %2F %2e..'],
  ])('carries the exact text with %s in the fragment only', (_name, text) => {
    render(<BlockRendererFrame renderer={RENDERER} source={text} />)
    const frame = document.querySelector('iframe')!
    expect(sourceOf(frame)).toBe(text)
    expect(new URL(frame.src).search).toBe('')
  })

  it('keeps the frame and changes only the fragment while the text grows', () => {
    const view = render(<BlockRendererFrame renderer={RENDERER} source="one" />)
    const frame = document.querySelector('iframe')!
    const [entry] = frame.src.split('#')
    fireEvent.load(frame)
    view.rerender(<BlockRendererFrame renderer={RENDERER} source={'one\ntwo'} />)
    expect(document.querySelector('iframe')).toBe(frame)
    expect(frame.src.split('#')[0]).toBe(entry)
    expect(sourceOf(frame)).toBe('one\ntwo')
  })

  it('holds text that changes before the first load and then shows the newest', () => {
    const view = render(<BlockRendererFrame renderer={RENDERER} source="one" />)
    const frame = document.querySelector('iframe')!
    for (const text of ['one two', 'one two three']) {
      view.rerender(<BlockRendererFrame renderer={RENDERER} source={text} />)
    }
    expect(sourceOf(frame)).toBe('one')
    fireEvent.load(frame)
    expect(document.querySelector('iframe')).toBe(frame)
    expect(sourceOf(frame)).toBe('one two three')
  })

  it('makes a new frame for another renderer and holds its text again', () => {
    const view = render(<BlockRendererFrame renderer={RENDERER} source="one" />)
    const first = document.querySelector('iframe')!
    fireEvent.load(first)
    const other = { ...RENDERER, extensionId: 'plot' }
    view.rerender(<BlockRendererFrame renderer={other} source="two" />)
    const second = document.querySelector('iframe')!
    view.rerender(<BlockRendererFrame renderer={other} source="three" />)
    expect(second).not.toBe(first)
    expect(sourceOf(second)).toBe('two')
  })

  it('draws text that ends in half a character', () => {
    render(<BlockRendererFrame renderer={RENDERER} source={'a\uD83D'} />)
    expect(sourceOf(document.querySelector('iframe')!)).toBe('a\uFFFD')
  })
})
