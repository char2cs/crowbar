import { screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import {
  extensionRow,
  onRow,
  press,
  showExtensions,
  waitingUpdate,
} from '@/__tests__/__fixtures__/settings/shown-extensions'

describe('ExtensionReview', () => {
  const review = () => {
    const shown = showExtensions(extensionRow({ needsReview: true }))
    expect(screen.queryByRole('switch')).not.toBeInTheDocument()
    press('Review Git')
    return shown
  }

  it.each([
    ['Turn on', [[{ type: 'setExtensionEnabled', id: 'git', enabled: true }]]],
    ['Not now', []],
  ])('stands in place of a switch, and %s sends what it says', (button, sent) => {
    const { send } = review()

    for (const text of [
      'On dockerlab',
      'A Review tab',
      'run git: Git wants to run git.',
      'status: Shows status',
    ]) {
      expect(screen.getByText(text)).toBeInTheDocument()
    }
    press(button)
    expect(send.mock.calls).toEqual(sent)
    expect(screen.queryByRole('group', { name: 'Review' })).not.toBeInTheDocument()
    expect(screen.getByRole('button', { name: 'Review Git' })).toBeInTheDocument()
  })

  it('reviews a waiting update beside the switch, and Update accepts it', () => {
    const { send } = showExtensions(onRow({ updateWaiting: true, update: waitingUpdate }))
    expect(screen.getByRole('switch', { name: 'Turn Git on' })).toBeChecked()

    press('Review Git')

    for (const text of ['Update Git to 2.0.0?', '2.0.0 · Ada', 'A Prune command', 'rm -rf build']) {
      expect(screen.getByText(text)).toBeInTheDocument()
    }
    press('Update')
    expect(send).toHaveBeenCalledWith({ type: 'acceptUpdate', id: 'git' })
  })
})
