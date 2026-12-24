import { fireEvent, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import {
  extensionRow,
  onRow,
  press,
  showExtensions,
} from '@/__tests__/__fixtures__/settings/shown-extensions'
import type { NativeExtensionsSettings } from '@/features/window/native-chrome/screen/settings/native-extensions-settings'
import { expectLiteralText } from '@/__tests__/__fixtures__/settings/literal-text'

type Setting = NativeExtensionsSettings['extensions'][number]['settings'][number]

const setting = (patch: Partial<Setting>): Setting => ({
  key: 'git.x',
  section: 'Git View',
  title: 'Compact',
  description: 'Denser',
  type: 'boolean',
  value: false,
  changed: false,
  ...patch,
})

function openPage(patch: Partial<Setting>) {
  const shown = showExtensions(onRow({ settings: [setting(patch)] }))
  press('Git details')
  return shown
}

const wrote = (value: unknown) => ({
  type: 'setExtensionSetting',
  extension: 'git',
  key: 'git.x',
  value,
})

describe('ExtensionDetail', () => {
  it.each([
    ['Approve Run git', 'approveGrant', 'process:git'],
    ['Revoke Give agents its tools', 'revokeGrant', 'mcp'],
  ])('sends %s from the permissions', (button, type, capability) => {
    const { send } = showExtensions(onRow())
    press('Git details')

    press(button)

    expect(send).toHaveBeenCalledWith({ type, extension: 'git', capability })
  })

  it.each([['Run git'], ['Needs approval'], ['Approved']])(
    'decides no permission on a tap on the text %s',
    (text) => {
      const { send } = showExtensions(onRow())
      press('Git details')

      fireEvent.click(screen.getByText(text))

      expect(send).not.toHaveBeenCalled()
    },
  )

  it('says an extension without settings has none', () => {
    showExtensions(onRow())
    press('Git details')

    expect(screen.getByText('No settings of its own')).toBeInTheDocument()
  })

  it('draws the extension’s own settings under their section, and writes a switch', () => {
    const { send } = openPage({})
    expect(screen.getByText('Git View')).toBeInTheDocument()

    fireEvent.click(screen.getByRole('switch', { name: 'Compact' }))

    expect(send).toHaveBeenCalledWith(wrote(true))
  })

  it.each([
    ['string', 'main', 'trunk', 'trunk'],
    ['number', 4, '8', 8],
  ])('writes a %s once it is left or entered', (type, value, typed, written) => {
    const { send } = openPage({ type, value })
    const field = screen.getByLabelText('Compact')
    fireEvent.change(field, { target: { value: typed } })
    expect(send).not.toHaveBeenCalled()

    fireEvent.keyDown(field, { key: 'Enter' })

    expect(send).toHaveBeenCalledWith(wrote(written))
  })

  it('writes nothing for a number field left empty or unchanged', () => {
    const { send } = openPage({ type: 'number', value: 4 })
    const field = screen.getByLabelText('Compact')

    fireEvent.blur(field)
    fireEvent.change(field, { target: { value: '' } })
    fireEvent.blur(field)

    expect(send).not.toHaveBeenCalled()
  })

  it('resets a changed setting to its default', () => {
    const { send } = openPage({ value: true, changed: true })

    press('Reset Compact')

    expect(send).toHaveBeenCalledWith(wrote(undefined))
  })

  it('has no Review button while nothing waits to be reviewed', () => {
    showExtensions(extensionRow({ enabled: true }))
    press('Git details')

    expect(screen.queryByRole('button', { name: 'Review' })).toBeNull()
  })
})

it('takes an extension’s text setting literally', () => {
  openPage({ type: 'string', title: 'Branch prefix', value: '' })
  expectLiteralText(screen.getByRole('textbox', { name: 'Branch prefix' }))
})
