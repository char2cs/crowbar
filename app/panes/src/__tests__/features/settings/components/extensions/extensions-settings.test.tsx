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
  ])('gives %s its page with its setting rows', (_, patch) => {
    const settings = [
      {
        key: 'git.x',
        section: 'S',
        title: 'Dense',
        description: '',
        type: 'boolean',
        value: true,
        changed: true,
      },
    ]
    const { send } = showExtensions(extensionRow({ ...patch, settings }))

    press('Git details')

    expect(screen.getByRole('switch', { name: 'Dense' })).toBeChecked()
    fireEvent.click(screen.getByRole('switch', { name: 'Dense' }))
    expect(send).toHaveBeenCalledWith({
      type: 'setExtensionSetting',
      extension: 'git',
      key: 'git.x',
      space: undefined,
      value: false,
    })
  })

  it('keeps a page whose extension is turned off', () => {
    const { replace } = showExtensions(onRow())
    press('Git details')

    replace(extensionRow())

    expect(screen.getByText('Run git')).toBeInTheDocument()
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
})
