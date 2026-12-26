import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { EditorSettings } from '@/features/settings/components/tabs/editor/editor-settings'

afterEach(cleanup)

describe('EditorSettings', () => {
  it.each(['Editor Font Family', 'Word Wrap', 'Auto Save', 'Markdown Font Size'])(
    'lists %s',
    (label) => {
      render(<EditorSettings />)
      expect(screen.getByText(label)).toBeInTheDocument()
    },
  )
})
