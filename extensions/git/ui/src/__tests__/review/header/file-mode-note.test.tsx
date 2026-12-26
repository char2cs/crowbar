import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { FileModeNote } from '@/review/header/file-mode-note'

describe('FileModeNote', () => {
  it('keeps the whole sentence within reach when the header cuts it', () => {
    render(<FileModeNote prevMode="100644" mode="100755" />)

    const words = 'Mode changed from regular file (100644) to executable file (100755)'
    expect(screen.getByText(words).getAttribute('title')).toBe(words)
  })

  it('draws nothing for a file that kept its mode', () => {
    const { container } = render(<FileModeNote prevMode="100644" mode="100644" />)

    expect(container.textContent).toBe('')
  })
})
