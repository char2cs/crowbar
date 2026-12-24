import { beforeEach, describe, expect, it, vi } from 'vitest'
import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expectLiteralText } from '@/__tests__/__fixtures__/settings/literal-text'

vi.mock('@/features/hosts/lib/pairing/pairing', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/hosts/lib/pairing/pairing')>()),
  redeemPairingCode: vi.fn(),
}))
vi.mock('@/lib/host/remote/remote-host-commands', () => ({
  probeRemoteFingerprint: vi.fn(),
  greetRemoteHost: vi.fn(async () => {}),
}))
vi.mock('@/features/hosts/lib/pairing/device-access', () => ({ localDaemonFingerprint: vi.fn() }))

import { redeemPairingCode } from '@/features/hosts/lib/pairing/pairing'
import { localDaemonFingerprint } from '@/features/hosts/lib/pairing/device-access'
import { probeRemoteFingerprint } from '@/lib/host/remote/remote-host-commands'
import { AddHostDialog } from '@/features/hosts/components/dialog/add-host-dialog'
import { useHostConfigStore } from '@/features/hosts/host-config-store'

function fillAddressStage(address = '1.2.3.4:3737') {
  fireEvent.change(screen.getByLabelText(/name/i), { target: { value: 'homelab' } })
  fireEvent.change(screen.getByLabelText(/address/i), { target: { value: address } })
  fireEvent.click(screen.getByRole('button', { name: /continue|next/i }))
}

const codeSlot = () => screen.findByRole('textbox', { name: 'Pairing code' })
const PLAIN_HINT = 'The 6-digit code shown on the host.'
const CORRECTION = 'A pairing code is exactly 6 digits.'
const WRONG_CODE = 'the host refused pairing (401 Unauthorized): pairing code is not valid'

const firstSlot = () => screen.getByRole('textbox', { name: 'Pairing code' })
const slot = (n: number) => screen.getByRole('textbox', { name: `Character ${n} of 6` })
const pairButton = () => screen.getByRole('button', { name: /^Pair(ing…)?$/ })
const slotValues = () =>
  screen.getAllByRole('textbox').map((input) => (input as HTMLInputElement).value)

function pasteText(user: ReturnType<typeof userEvent.setup>, text: string) {
  const data = new DataTransfer()
  data.setData('text/plain', text)
  return user.paste(data)
}

async function reachCodeStage() {
  vi.mocked(probeRemoteFingerprint).mockResolvedValueOnce('SHA256:aaaa')
  render(<AddHostDialog open onOpenChange={() => {}} />)
  fireEvent.change(screen.getByLabelText(/name/i), { target: { value: 'homelab' } })
  fireEvent.change(screen.getByLabelText(/address/i), { target: { value: '1.2.3.4:3737' } })
  fireEvent.click(screen.getByRole('button', { name: /continue/i }))
  fireEvent.click(await screen.findByRole('button', { name: /confirm fingerprint/i }))
  await waitFor(() => expect(firstSlot()).toHaveFocus())
}

const codeField = () => screen.findByRole('group', { name: 'Pairing code' })

beforeEach(() => {
  vi.mocked(probeRemoteFingerprint).mockReset()
  vi.mocked(redeemPairingCode).mockReset()
  vi.mocked(localDaemonFingerprint).mockReset().mockResolvedValue('')
  useHostConfigStore.setState({ hosts: [] })
})

const PAIRED_LAB = {
  id: 'h1',
  name: 'homelab',
  endpoint: 'lab.example.com:3737',
  pairedFingerprint: 'SHA256:aaaa',
  clientId: 'c1',
}

describe('AddHostDialog', () => {
  it('says what to run on the host before anything is typed', () => {
    render(<AddHostDialog open onOpenChange={() => {}} />)
    expect(
      screen.getByText(
        'On the host, open Settings → Devices and tap Add a device, or run crowbar pair: either shows the address, fingerprint and code you’ll need.',
      ),
    ).toBeVisible()
    const address = screen.getByPlaceholderText('homelab.example.com or 1.2.3.4')
    expect(address).toHaveAccessibleDescription('Uses port 3737 unless you add one, like :4000.')
    expectLiteralText(screen.getByPlaceholderText('homelab'))
  })

  it('stops the name at 64 characters instead of letting a longer one fail at the host', async () => {
    const user = userEvent.setup()
    render(<AddHostDialog open onOpenChange={() => {}} />)
    fireEvent.change(screen.getByLabelText(/name/i), { target: { value: 'n'.repeat(64) } })

    await user.type(screen.getByLabelText(/name/i), 'n'.repeat(6))

    expect(screen.getByLabelText(/name/i)).toHaveValue('n'.repeat(64))
  })

  it('stage 1: entering a name and address and confirming the fingerprint advances to the code stage', async () => {
    vi.mocked(probeRemoteFingerprint).mockResolvedValueOnce('SHA256:aaaa bbbb cccc dddd eeee ffff')
    render(<AddHostDialog open onOpenChange={() => {}} />)

    fillAddressStage()

    await waitFor(() =>
      expect(screen.getByText(/SHA256:aaaa bbbb cccc dddd eeee ffff/i)).toBeInTheDocument(),
    )
    fireEvent.click(screen.getByRole('button', { name: /confirm|looks right/i }))

    expect(await codeField()).toBeInTheDocument()
  })

  it('does NOT call redeemPairingCode until the fingerprint has been confirmed', async () => {
    vi.mocked(probeRemoteFingerprint).mockResolvedValueOnce('SHA256:aaaa')
    render(<AddHostDialog open onOpenChange={() => {}} />)
    fillAddressStage()
    await waitFor(() => expect(screen.getByText(/SHA256:aaaa/i)).toBeInTheDocument())
    expect(redeemPairingCode).not.toHaveBeenCalled()
  })

  it('stage 2: submitting a code calls redeemPairingCode with the confirmed fingerprint', async () => {
    vi.mocked(probeRemoteFingerprint).mockResolvedValueOnce('SHA256:aaaa')
    vi.mocked(redeemPairingCode).mockResolvedValueOnce(undefined)
    render(<AddHostDialog open onOpenChange={() => {}} />)
    fillAddressStage()
    await waitFor(() => expect(screen.getByText(/SHA256:aaaa/i)).toBeInTheDocument())
    fireEvent.click(screen.getByRole('button', { name: /confirm|looks right/i }))

    fireEvent.change(await codeSlot(), { target: { value: '123456' } })
    fireEvent.click(screen.getByRole('button', { name: /pair|connect/i }))

    await waitFor(() =>
      expect(redeemPairingCode).toHaveBeenCalledWith({
        hostId: expect.any(String),
        endpoint: '1.2.3.4:3737',
        confirmedFingerprint: 'SHA256:aaaa',
        code: '123456',
        name: 'homelab',
      }),
    )
  })

  it('retrying a rejected code reuses the confirmed fingerprint without re-probing', async () => {
    vi.mocked(probeRemoteFingerprint).mockResolvedValueOnce('SHA256:aaaa')
    vi.mocked(redeemPairingCode)
      .mockRejectedValueOnce(
        'the host refused pairing (401 Unauthorized): pairing code is not valid',
      )
      .mockResolvedValueOnce(undefined)
    render(<AddHostDialog open onOpenChange={() => {}} />)
    fillAddressStage()
    await waitFor(() => expect(screen.getByText(/SHA256:aaaa/i)).toBeInTheDocument())
    fireEvent.click(screen.getByRole('button', { name: /confirm|looks right/i }))

    fireEvent.change(await codeSlot(), { target: { value: '000000' } })
    fireEvent.click(screen.getByRole('button', { name: /pair|connect/i }))
    await waitFor(() => expect(redeemPairingCode).toHaveBeenCalledTimes(1))
    expect(await screen.findByRole('alert')).toHaveTextContent(/^That code didn’t work\./)

    fireEvent.change(await codeSlot(), { target: { value: '123456' } })
    fireEvent.click(screen.getByRole('button', { name: /pair|connect/i }))

    await waitFor(() => expect(redeemPairingCode).toHaveBeenCalledTimes(2))
    expect(redeemPairingCode).toHaveBeenLastCalledWith({
      hostId: expect.any(String),
      endpoint: '1.2.3.4:3737',
      confirmedFingerprint: 'SHA256:aaaa',
      code: '123456',
      name: 'homelab',
    })
    expect(probeRemoteFingerprint).toHaveBeenCalledTimes(1)
  })

  it('still says why a code failed after going Back to the fingerprint', async () => {
    vi.mocked(probeRemoteFingerprint).mockResolvedValueOnce('SHA256:aaaa')
    vi.mocked(redeemPairingCode).mockRejectedValueOnce(
      'the host refused pairing (401 Unauthorized): pairing code is not valid',
    )
    render(<AddHostDialog open onOpenChange={() => {}} />)
    fillAddressStage()
    fireEvent.click(await screen.findByRole('button', { name: /confirm fingerprint/i }))
    fireEvent.change(await codeSlot(), { target: { value: '000000' } })
    fireEvent.click(screen.getByRole('button', { name: 'Pair' }))
    await screen.findByRole('alert')

    fireEvent.click(screen.getByRole('button', { name: 'Back' }))

    expect(screen.getByRole('alert')).toHaveTextContent(/^That code didn’t work\./)
  })

  it('opens afresh after it was closed mid-attempt', async () => {
    vi.mocked(probeRemoteFingerprint).mockResolvedValueOnce('SHA256:aaaa')
    const { rerender } = render(<AddHostDialog open onOpenChange={() => {}} />)
    fillAddressStage()
    await waitFor(() => expect(screen.getByText(/SHA256:aaaa/i)).toBeInTheDocument())
    fireEvent.click(screen.getByRole('button', { name: /confirm|looks right/i }))
    expect(await codeField()).toBeInTheDocument()

    rerender(<AddHostDialog open={false} onOpenChange={() => {}} />)
    await waitFor(() => expect(screen.queryByRole('dialog')).toBeNull())
    rerender(<AddHostDialog open onOpenChange={() => {}} />)

    expect(await screen.findByLabelText(/name/i)).toHaveValue('')
    expect(screen.getByLabelText(/address/i)).toHaveValue('')
    expect(screen.queryByRole('group', { name: 'Pairing code' })).toBeNull()
    expect(screen.queryByText(/SHA256:aaaa/i)).toBeNull()
  })

  it('cannot be dismissed while the host is still answering', async () => {
    let answer!: (fingerprint: string) => void
    vi.mocked(probeRemoteFingerprint).mockReturnValueOnce(new Promise((r) => (answer = r)))
    const onOpenChange = vi.fn()
    render(<AddHostDialog open onOpenChange={onOpenChange} />)
    fillAddressStage()
    await screen.findByRole('button', { name: /connecting/i })

    fireEvent.click(screen.getByRole('button', { name: /close/i }))
    expect(onOpenChange).not.toHaveBeenCalled()

    answer('SHA256:aaaa')
    await screen.findByText(/SHA256:aaaa/i)
    fireEvent.click(screen.getByRole('button', { name: /close/i }))
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })

  it.each([
    [
      '1.2.3.4:3737',
      'cannot reach 1.2.3.4:3737: Connection refused (os error 61)',
      'Can’t reach 1.2.3.4:3737. Check the address and port, and that the host is running.',
    ],
    [
      'homelab.example.com',
      'cannot resolve homelab.example.com: failed to lookup address information: nodename nor servname provided, or not known (os error 8)',
      'Couldn’t find homelab.example.com. Check the spelling, or use its IP address.',
    ],
  ])(
    'a probe of %s that fails says what to check and does not advance',
    async (typed, raw, text) => {
      vi.mocked(probeRemoteFingerprint).mockRejectedValueOnce(raw)
      render(<AddHostDialog open onOpenChange={() => {}} />)
      fillAddressStage(typed)

      expect(await screen.findByRole('alert')).toHaveTextContent(text)
      expect(screen.queryByText(/os error|refused|lookup/i)).toBeNull()
      expect(screen.queryByRole('button', { name: /confirm|looks right/i })).not.toBeInTheDocument()
      expect(redeemPairingCode).not.toHaveBeenCalled()
    },
  )

  it('probes and pairs a name typed without a port at its canonical address', async () => {
    vi.mocked(probeRemoteFingerprint).mockResolvedValueOnce('SHA256:aaaa')
    vi.mocked(redeemPairingCode).mockResolvedValueOnce(undefined)
    render(<AddHostDialog open onOpenChange={() => {}} />)
    fillAddressStage('  HomeLab.Example.com ')
    fireEvent.click(await screen.findByRole('button', { name: /confirm fingerprint/i }))
    fireEvent.change(await codeSlot(), { target: { value: '123456' } })
    fireEvent.click(screen.getByRole('button', { name: 'Pair' }))

    await waitFor(() =>
      expect(redeemPairingCode).toHaveBeenCalledWith({
        hostId: expect.any(String),
        endpoint: 'homelab.example.com:3737',
        confirmedFingerprint: 'SHA256:aaaa',
        code: '123456',
        name: 'homelab',
      }),
    )
    expect(probeRemoteFingerprint).toHaveBeenCalledWith('homelab.example.com:3737')
  })

  it('says what an address needs, dialing nothing, when what was typed is not one', async () => {
    render(<AddHostDialog open onOpenChange={() => {}} />)
    fillAddressStage('me@homelab.example.com/v1')

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'Enter a host name or IP address, optionally with a port, like homelab.example.com:3737.',
    )
    expect(probeRemoteFingerprint).not.toHaveBeenCalled()
  })

  it('drops an address error once the address is corrected', async () => {
    render(<AddHostDialog open onOpenChange={() => {}} />)
    fillAddressStage('me@homelab.example.com/v1')
    expect(await screen.findByRole('alert')).toBeInTheDocument()

    fireEvent.change(screen.getByLabelText(/address/i), { target: { value: 'homelab:3737' } })

    expect(screen.queryByRole('alert')).toBeNull()
  })

  it('stops before the fingerprint when the address is already paired, and says what to do', async () => {
    useHostConfigStore.setState({ hosts: [PAIRED_LAB] })
    vi.mocked(probeRemoteFingerprint).mockResolvedValueOnce('SHA256:bbbb')
    render(<AddHostDialog open onOpenChange={() => {}} />)

    fillAddressStage('https://Lab.Example.com/')

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'This address is already paired as homelab. Remove it in Settings → Hosts to pair it again.',
    )
    expect(screen.queryByText('SHA256:bbbb')).toBeNull()
    expect(screen.getByLabelText(/address/i)).toBeEnabled()
    expect(redeemPairingCode).not.toHaveBeenCalled()
  })

  it('refuses this computer’s own daemon reached by address, pointing at Local', async () => {
    vi.mocked(localDaemonFingerprint).mockResolvedValue('SHA256:aaaa')
    vi.mocked(probeRemoteFingerprint).mockResolvedValueOnce('SHA256:aaaa')
    render(<AddHostDialog open onOpenChange={() => {}} />)

    fillAddressStage('192.168.1.20:3737')

    expect(await screen.findByRole('alert')).toHaveTextContent(
      'This is this computer, already shown as Local. There is nothing to pair.',
    )
    expect(screen.queryByText('SHA256:aaaa')).toBeNull()
    expect(redeemPairingCode).not.toHaveBeenCalled()
  })

  it('moves focus to the fingerprint, where Enter confirms nothing, then to the code field', async () => {
    vi.mocked(probeRemoteFingerprint).mockResolvedValueOnce('SHA256:aaaa')
    const user = userEvent.setup()
    render(<AddHostDialog open onOpenChange={() => {}} />)
    fillAddressStage()

    const fingerprint = await screen.findByRole('group', {
      name: 'Confirm this matches the fingerprint shown on that host: SHA256:aaaa',
    })
    await waitFor(() => expect(fingerprint).toHaveFocus())
    await user.keyboard('{Enter}{Enter}')
    expect(screen.queryByRole('group', { name: 'Pairing code' })).toBeNull()

    await user.click(screen.getByRole('button', { name: /confirm fingerprint/i }))
    await waitFor(async () => expect(await codeSlot()).toHaveFocus())
  })
})

describe('AddHostDialog while a code is tried', () => {
  it('leaves the user in the code field, which cannot be edited or sent twice meanwhile', async () => {
    let refuse!: (reason: string) => void
    vi.mocked(redeemPairingCode).mockReturnValueOnce(new Promise((_, reject) => (refuse = reject)))
    const user = userEvent.setup()
    await reachCodeStage()

    await user.keyboard('123456{Enter}')

    expect(pairButton()).toHaveAccessibleName('Pairing…')
    expect(pairButton()).toHaveAttribute('aria-busy', 'true')
    expect(slot(6)).toBeEnabled()
    expect(slot(6)).toHaveFocus()
    await user.keyboard('{Backspace}9{Enter}')
    expect(slotValues()).toEqual(['1', '2', '3', '4', '5', '6'])
    fireEvent.click(pairButton())
    expect(redeemPairingCode).toHaveBeenCalledTimes(1)

    refuse(WRONG_CODE)
    await screen.findByRole('alert')
    expect(slot(6)).toHaveFocus()
  })

  it('puts the user back in the code field when a code sent with the Pair button is refused', async () => {
    vi.mocked(redeemPairingCode).mockRejectedValueOnce(WRONG_CODE)
    const user = userEvent.setup()
    await reachCodeStage()
    await user.keyboard('000000')

    await user.click(pairButton())

    expect(await screen.findByRole('alert')).toHaveTextContent(/^That code didn’t work\./)
    await waitFor(() => expect(firstSlot()).toHaveFocus())
    await user.keyboard('123456')
    expect(slotValues()).toEqual(['1', '2', '3', '4', '5', '6'])
  })
})

describe('AddHostDialog after a code was refused', () => {
  it('takes the failure away as soon as the code changes', async () => {
    vi.mocked(redeemPairingCode).mockRejectedValueOnce(WRONG_CODE)
    await reachCodeStage()
    fireEvent.change(firstSlot(), { target: { value: '000000' } })
    fireEvent.click(pairButton())
    await screen.findByRole('alert')

    fireEvent.change(firstSlot(), { target: { value: '123456' } })

    expect(screen.queryByRole('alert')).toBeNull()
  })
})

describe('AddHostDialog hint while a code is typed', () => {
  it('keeps the plain hint while the code is merely incomplete', async () => {
    const user = userEvent.setup()
    await reachCodeStage()

    await user.keyboard('123')

    for (const input of screen.getAllByRole('textbox')) {
      expect(input).toHaveAccessibleDescription(PLAIN_HINT)
    }
    expect(screen.getByRole('status')).toBeEmptyDOMElement()
  })

  it('announces a refused paste, without changing what the slots are described by', async () => {
    const user = userEvent.setup()
    await reachCodeStage()

    await pasteText(user, 'code for host 2 is 482913')

    expect(slotValues()).toEqual(['', '', '', '', '', ''])
    expect(screen.getByRole('status')).toHaveTextContent(CORRECTION)
    for (const input of screen.getAllByRole('textbox')) {
      expect(input).toHaveAccessibleDescription(PLAIN_HINT)
    }

    await pasteText(user, '482913')
    expect(screen.getByRole('status')).toBeEmptyDOMElement()
  })

  it('says a code is exactly 6 digits when Pair is attempted before it is complete', async () => {
    const user = userEvent.setup()
    await reachCodeStage()

    await user.keyboard('12345{Enter}')

    expect(redeemPairingCode).not.toHaveBeenCalled()
    expect(screen.getByRole('status')).toHaveTextContent(CORRECTION)
    expect(pairButton()).toHaveAttribute('aria-disabled', 'true')
    expect(slot(6)).toHaveFocus()

    await user.keyboard('6')
    expect(screen.getByRole('status')).toBeEmptyDOMElement()
    expect(pairButton()).not.toHaveAttribute('aria-disabled')
  })
})

describe('AddHostDialog code entry', () => {
  it('a pasted code loses its spaces, and Pair waits for exactly six digits', async () => {
    const user = userEvent.setup()
    await reachCodeStage()
    const pair = screen.getByRole('button', { name: 'Pair' })
    expect(await codeSlot()).toHaveAccessibleDescription('The 6-digit code shown on the host.')

    await pasteText(user, ' 123 456\n')
    expect(slotValues()).toEqual(['1', '2', '3', '4', '5', '6'])
    expect(pair).not.toHaveAttribute('aria-disabled')

    await user.keyboard('{Backspace}')
    expect(slotValues()).toEqual(['1', '2', '3', '4', '5', ''])
    expect(pair).toHaveAttribute('aria-disabled', 'true')
    expect(
      screen.getAllByRole('textbox', {
        description: 'The 6-digit code shown on the host.',
      }),
    ).toHaveLength(6)
    expect(screen.getByRole('status')).toBeEmptyDOMElement()
  })

  it('redeems the typed digits on Enter, never on the sixth keystroke', async () => {
    vi.mocked(redeemPairingCode).mockResolvedValueOnce(undefined)
    const user = userEvent.setup()
    await reachCodeStage()
    const pair = screen.getByRole('button', { name: 'Pair' })
    expect(pair).toHaveAttribute('aria-disabled', 'true')

    await user.keyboard('12345{Enter}')
    expect(redeemPairingCode).not.toHaveBeenCalled()
    expect(pair).toHaveAttribute('aria-disabled', 'true')

    await user.keyboard('6')
    expect(slotValues()).toEqual(['1', '2', '3', '4', '5', '6'])
    expect(pair).not.toHaveAttribute('aria-disabled')
    expect(redeemPairingCode).not.toHaveBeenCalled()

    await user.keyboard('{Enter}')
    await waitFor(() =>
      expect(redeemPairingCode).toHaveBeenCalledWith({
        hostId: expect.any(String),
        endpoint: '1.2.3.4:3737',
        confirmedFingerprint: 'SHA256:aaaa',
        code: '123456',
        name: 'homelab',
      }),
    )
    expect(redeemPairingCode).toHaveBeenCalledTimes(1)
  })

  it('a pasted six-digit code fills every slot and waits for Pair', async () => {
    const user = userEvent.setup()
    await reachCodeStage()

    await pasteText(user, '654321')

    expect(slotValues()).toEqual(['6', '5', '4', '3', '2', '1'])
    expect(screen.getByRole('button', { name: 'Pair' })).not.toHaveAttribute('aria-disabled')
    expect(redeemPairingCode).not.toHaveBeenCalled()
  })

  it('refuses a paste of more than six digits instead of cutting it down to a code', async () => {
    const user = userEvent.setup()
    await reachCodeStage()
    const pair = screen.getByRole('button', { name: 'Pair' })

    await pasteText(user, 'code for host 2 is 482913')
    expect(slotValues()).toEqual(['', '', '', '', '', ''])
    expect(pair).toHaveAttribute('aria-disabled', 'true')
    expect(screen.getByRole('status')).toHaveTextContent('A pairing code is exactly 6 digits.')

    await pasteText(user, '48')
    expect(slotValues()).toEqual(['4', '8', '', '', '', ''])
    expect(pair).toHaveAttribute('aria-disabled', 'true')
  })

  it('takes the code out of the words pasted around it', async () => {
    const user = userEvent.setup()
    await reachCodeStage()

    await pasteText(user, 'Code: 482913')

    expect(slotValues()).toEqual(['4', '8', '2', '9', '1', '3'])
    expect(screen.getByRole('button', { name: 'Pair' })).not.toHaveAttribute('aria-disabled')
  })

  it('refuses a paste that runs past the last slot, then takes it into the emptied field', async () => {
    const user = userEvent.setup()
    await reachCodeStage()
    await user.keyboard('123456')
    const pair = screen.getByRole('button', { name: 'Pair' })

    await pasteText(user, '482913')
    expect(slotValues()).toEqual(['', '', '', '', '', ''])
    expect(pair).toHaveAttribute('aria-disabled', 'true')
    expect(screen.getByRole('status')).toHaveTextContent('A pairing code is exactly 6 digits.')
    expect(await codeSlot()).toHaveFocus()

    await pasteText(user, '482913')
    expect(slotValues()).toEqual(['4', '8', '2', '9', '1', '3'])
    expect(pair).not.toHaveAttribute('aria-disabled')
  })

  it('leaves an input method composing alone and takes its digits once committed', async () => {
    const user = userEvent.setup()
    await reachCodeStage()
    await user.keyboard('12')
    const slot = screen.getByRole('textbox', { name: 'Character 3 of 6' })
    expect(slot).toHaveFocus()

    fireEvent.compositionStart(slot)
    fireEvent.input(slot, { target: { value: '３' }, isComposing: true })
    fireEvent.keyDown(slot, { key: 'ArrowLeft', isComposing: true })
    expect(slot).toHaveValue('３')
    expect(slot).toHaveFocus()

    fireEvent.compositionEnd(slot, { data: '３' })
    expect(slotValues()).toEqual(['1', '2', '3', '', '', ''])
    expect(screen.getByRole('textbox', { name: 'Character 4 of 6' })).toHaveFocus()
  })

  it('refuses digits an input method commits past the last slot', async () => {
    const user = userEvent.setup()
    await reachCodeStage()
    await user.keyboard('12')
    const slot = screen.getByRole('textbox', { name: 'Character 3 of 6' })

    fireEvent.compositionStart(slot)
    fireEvent.input(slot, { target: { value: '３４５６７' }, isComposing: true })
    fireEvent.compositionEnd(slot, { data: '３４５６７' })

    expect(slotValues()).toEqual(['', '', '', '', '', ''])
    expect(screen.getByRole('button', { name: 'Pair' })).toHaveAttribute('aria-disabled', 'true')
  })

  it('takes digits only, from the keyboard and from a paste', async () => {
    const user = userEvent.setup()
    await reachCodeStage()

    await user.keyboard('1a2-b3')
    expect(slotValues()).toEqual(['1', '2', '3', '', '', ''])

    await pasteText(user, 'x9y')
    expect(slotValues()).toEqual(['1', '2', '3', '9', '', ''])
    expect(screen.getByRole('button', { name: 'Pair' })).toHaveAttribute('aria-disabled', 'true')
  })

  it('reads a code typed in full-width digits as the digits it is', async () => {
    vi.mocked(redeemPairingCode).mockResolvedValueOnce(undefined)
    await reachCodeStage()

    fireEvent.change(await codeSlot(), { target: { value: '１２３\u3000４５６' } })
    expect(slotValues()).toEqual(['1', '2', '3', '4', '5', '6'])
    fireEvent.click(screen.getByRole('button', { name: 'Pair' }))

    await waitFor(() =>
      expect(redeemPairingCode).toHaveBeenCalledWith({
        hostId: expect.any(String),
        endpoint: '1.2.3.4:3737',
        confirmedFingerprint: 'SHA256:aaaa',
        code: '123456',
        name: 'homelab',
      }),
    )
  })
})
