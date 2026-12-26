import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { extensionRow, showExtensions } from '@/__tests__/__fixtures__/settings/shown-extensions'

describe('ExtensionLines', () => {
  it('lists identity, state, a waiting update and a failure', () => {
    showExtensions(extensionRow({ updateWaiting: true, failure: 'no disk' }))

    for (const text of ['Git', '1.0.0 · Ada', 'Off', 'Update waiting for review']) {
      expect(screen.getByText(text)).toBeInTheDocument()
    }
    expect(screen.getByRole('alert')).toHaveTextContent('no disk')
  })
})
