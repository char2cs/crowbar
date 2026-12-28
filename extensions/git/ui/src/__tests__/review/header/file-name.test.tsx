import { render } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { FileName } from '@/review/header/file-name'

describe('FileName', () => {
  it.each([
    { name: 'a file', oldPath: undefined, shown: 'src/a.ts' },
    { name: 'a renamed file', oldPath: 'b.ts', shown: 'b.ts → src/a.ts' },
  ])('names $name in full, also when it is cut off', ({ oldPath, shown }) => {
    const { container } = render(<FileName path="src/a.ts" oldPath={oldPath} />)
    expect(container.textContent).toBe(shown)
    expect(container.firstElementChild?.getAttribute('title')).toBe(shown)
  })
})
