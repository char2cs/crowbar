import type React from 'react'
import { render, screen, fireEvent, waitFor } from '@testing-library/react'
import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { enterShell, leaveShell } from '@/__tests__/__fixtures__/shell/in-shell'

vi.mock('@/components/ui/popover/popover', () => ({
  Popover: ({ children }: { children: React.ReactNode }) => <>{children}</>,
  PopoverContent: ({ children, ...props }: React.ComponentProps<'div'>) => (
    <div {...props}>{children}</div>
  ),
}))
vi.mock('@/components/ui/popover/popover-trigger', () => ({
  PopoverTrigger: ({ children, ...props }: React.ComponentProps<'button'>) => (
    <button {...props}>{children}</button>
  ),
}))
vi.mock('@/components/ui/avatar/avatar-image', () => ({
  AvatarImage: (props: React.ComponentProps<'img'>) => <img alt="" {...props} />,
}))

import * as fetchApi from '@/lib/api/fetch'

const realApiFetch = fetchApi.apiFetch
const apiFetch = vi.fn().mockResolvedValue(undefined)
vi.spyOn(fetchApi, 'apiFetch').mockImplementation((...args) => apiFetch(...args))

import { IconPopover } from '@/components/layout/project-icon/edit/icon-popover'
import {
  expectMigratingShown,
  expectReported,
  migratingRefusal,
  refusal,
  watchToasts,
} from '@/__tests__/__fixtures__/daemon/reports'
import { useHostConfigStore } from '@/features/hosts/host-config-store'
import { pairRemoteHost, resetHostWorld } from '@/__tests__/__fixtures__/entities/remote-host'

beforeEach(() => {
  vi.clearAllMocks()
})

const baseProps = {
  name: 'my-project',
  fallback: <span>fallback</span>,
  fallbackLarge: <span>fallback-large</span>,
}

describe('IconPopover — editing an icon', () => {
  it('emoji submit PUTs to base/icon/emoji', () => {
    render(<IconPopover {...baseProps} base="/v1/projects/p1" />)
    fireEvent.click(screen.getByRole('button', { name: 'Emoji' }))
    fireEvent.change(screen.getByPlaceholderText('Type an emoji…'), {
      target: { value: '🚀' },
    })
    fireEvent.click(screen.getByRole('button', { name: 'Set' }))

    expect(apiFetch).toHaveBeenCalledExactlyOnceWith(
      '/v1/projects/p1/icon/emoji',
      expect.objectContaining({ method: 'PUT', body: JSON.stringify({ emoji: '🚀' }) }),
    )
  })

  it('reset DELETEs base/icon', () => {
    render(<IconPopover {...baseProps} base="/v1/projects/p1" emoji="🚀" />)
    fireEvent.click(screen.getByRole('button', { name: 'Reset to default' }))

    expect(apiFetch).toHaveBeenCalledExactlyOnceWith('/v1/projects/p1/icon', { method: 'DELETE' })
  })

  it.each([
    {
      name: 'a refused reset reports the daemon’s reason',
      rejection: () => refusal('icon is read-only'),
      expectShown: (toasts: ReturnType<typeof watchToasts>) =>
        expectReported(toasts, 'Failed to reset icon', 'icon is read-only'),
    },
    {
      name: 'a reset refused while the daemon migrates shows the migrating state, not a toast',
      rejection: migratingRefusal,
      expectShown: expectMigratingShown,
    },
  ])('$name', async ({ rejection, expectShown }) => {
    const toasts = watchToasts()
    apiFetch.mockRejectedValueOnce(rejection())
    render(<IconPopover {...baseProps} base="/v1/projects/p1" emoji="🚀" />)
    fireEvent.click(screen.getByRole('button', { name: 'Reset to default' }))

    await waitFor(() => expectShown(toasts))
  })
})

describe('IconPopover — an upload to a remote entity sends the image', () => {
  const REMOTE = 'crowbar://h1/v1/projects/p1'

  function choose(container: HTMLElement) {
    const input = container.querySelector('input[type="file"]') as HTMLInputElement
    fireEvent.change(input, { target: { files: [new File(['pixels'], 'icon.png')] } })
  }

  afterEach(() => {
    apiFetch.mockReset().mockResolvedValue(undefined)
    leaveShell()
    vi.unstubAllGlobals()
    resetHostWorld()
  })

  it('PUTs the chosen image to the entity’s own host', async () => {
    const { container } = render(<IconPopover {...baseProps} base={REMOTE} />)
    choose(container)

    await vi.waitFor(() => expect(apiFetch).toHaveBeenCalledOnce())
    const [url, init] = apiFetch.mock.calls[0] as [string, RequestInit]
    expect(url).toBe(`${REMOTE}/icon`)
    expect(init.method).toBe('PUT')
    expect(((init.body as FormData).get('icon') as File).name).toBe('icon.png')
  })

  it('says the host is no longer paired, and sends it nothing, when it was removed meanwhile', async () => {
    const toasts = watchToasts()
    const sent = vi.fn()
    vi.stubGlobal('fetch', sent)
    enterShell()
    apiFetch.mockImplementation(realApiFetch)
    pairRemoteHost('h1', 'Studio Mac')
    const { container } = render(<IconPopover {...baseProps} base={REMOTE} />)

    useHostConfigStore.getState().removeHost('h1')
    choose(container)

    await vi.waitFor(() =>
      expect(toasts).toHaveBeenCalledWith(
        expect.objectContaining({
          type: 'error',
          description: expect.stringMatching(/no longer paired/),
        }),
      ),
    )
    expect(sent).not.toHaveBeenCalled()
  })
})

describe('IconPopover — a stored icon', () => {
  it('mounts AvatarFallback alongside AvatarImage, so a failed load has somewhere to fall back to', () => {
    render(
      <IconPopover
        {...baseProps}
        base="/v1/projects/p1"
        iconUrl="/v1/projects/p1/icon"
        fallbackLarge={<span data-testid="fallback-large">fallback-large</span>}
      />,
    )
    expect(document.querySelector('img[src^="/v1/projects/p1/icon"]')).not.toBeNull()
    expect(screen.getByTestId('fallback-large')).toBeInTheDocument()
  })
})
