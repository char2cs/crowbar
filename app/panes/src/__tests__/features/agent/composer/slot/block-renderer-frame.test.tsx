import { render } from '@testing-library/react'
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
    view.rerender(<BlockRendererFrame renderer={RENDERER} source={'one\ntwo'} />)
    expect(document.querySelector('iframe')).toBe(frame)
    expect(frame.src.split('#')[0]).toBe(entry)
    expect(sourceOf(frame)).toBe('one\ntwo')
  })

  it('draws text that ends in half a character', () => {
    render(<BlockRendererFrame renderer={RENDERER} source={'a\uD83D'} />)
    expect(sourceOf(document.querySelector('iframe')!)).toBe('a\uFFFD')
  })
})
