import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { BlockRendererFrame } from '@/features/agent/composer/slot/block-renderer-frame'

describe('BlockRendererFrame', () => {
  it('draws the bundle entry of the extension in a sandboxed frame', () => {
    render(
      <BlockRendererFrame
        renderer={{ extensionId: 'draw', lang: 'sketch', entry: 'ui/block.html' }}
      />,
    )
    const frame = document.querySelector('iframe')!
    expect(new URL(frame.src).pathname).toBe('/panes/ext/draw/ui/block.html')
    expect(frame.getAttribute('sandbox')).toBe('allow-scripts')
  })
})
