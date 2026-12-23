import { fireEvent, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import {
  extensionRow,
  onRow,
  press,
  showExtensions,
  waitingUpdate,
} from '@/__tests__/__fixtures__/settings/shown-extensions'

describe('ExtensionsSettings', () => {
  it('turns one on from its switch', () => {
    const { send } = showExtensions(extensionRow())

    fireEvent.click(screen.getByRole('switch', { name: 'Turn Git on' }))

    expect(send).toHaveBeenCalledWith({ type: 'setExtensionEnabled', id: 'git', enabled: true })
  })

  it('opens the details, changing nothing, on a tap on row text', () => {
    const { send } = showExtensions(onRow())

    fireEvent.click(screen.getByText('1.0.0 · Ada'))

    expect(screen.getByText('Run git')).toBeInTheDocument()
    expect(send).not.toHaveBeenCalled()
  })

  it.each([
    ['an extension that is off', {}],
    ['one not yet reviewed', { needsReview: true }],
  ])('gives %s no page of its own and keeps its row', (_, patch) => {
    const { send } = showExtensions(extensionRow(patch))

    fireEvent.click(screen.getByText('1.0.0 · Ada'))

    expect(screen.queryByRole('button', { name: 'Git details' })).toBeNull()
    expect(screen.queryByText('Run git')).toBeNull()
    expect(screen.getByText('Git')).toBeInTheDocument()
    expect(send).not.toHaveBeenCalled()
  })

  it('leaves a page whose extension is turned off', () => {
    const { replace } = showExtensions(onRow())
    press('Git details')

    replace(extensionRow())

    expect(screen.queryByText('Run git')).toBeNull()
    expect(screen.getByRole('switch', { name: 'Turn Git on' })).not.toBeChecked()
  })

  it('leaves an update review when the update goes away', () => {
    const { replace } = showExtensions(extensionRow({ update: waitingUpdate }))
    press('Review Git')

    replace(extensionRow())

    expect(screen.queryByRole('group', { name: 'Review' })).toBeNull()
    expect(screen.queryByRole('button', { name: 'Turn on' })).toBeNull()
  })

  it('does not reopen a review by itself when another update arrives', () => {
    const { replace } = showExtensions(extensionRow({ update: waitingUpdate }))
    press('Review Git')
    replace(extensionRow())

    replace(extensionRow({ update: waitingUpdate }))

    expect(screen.queryByRole('group', { name: 'Review' })).toBeNull()
  })

  it('does not reopen a page by itself when its extension is turned on again', () => {
    const { replace } = showExtensions(onRow())
    press('Git details')
    replace(extensionRow())

    replace(onRow())

    expect(screen.queryByText('Run git')).toBeNull()
  })
})
