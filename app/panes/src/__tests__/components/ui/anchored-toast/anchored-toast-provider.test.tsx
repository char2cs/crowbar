import { Toast } from '@base-ui/react/toast'
import { act, fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { AnchoredToastProvider } from '@/components/ui/anchored-toast/anchored-toast-provider'

type Spec = Parameters<ReturnType<typeof Toast.useToastManager>['add']>[0]

function Adder({ spec }: { spec: Spec }) {
  const manager = Toast.useToastManager()

  return (
    <button type="button" onClick={() => manager.add(spec)}>
      raise toast
    </button>
  )
}

function renderToast(spec: Omit<Spec, 'positionerProps'>, anchored = true) {
  const anchor = document.createElement('button')
  document.body.appendChild(anchor)
  const full = anchored ? { ...spec, positionerProps: { anchor } } : spec

  const view = render(
    <AnchoredToastProvider>
      <p>app content</p>
      <Adder spec={full as Spec} />
    </AnchoredToastProvider>,
  )
  fireEvent.click(screen.getByRole('button', { name: 'raise toast' }))

  return view
}

describe('AnchoredToastProvider', () => {
  it('renders its children', () => {
    render(
      <AnchoredToastProvider>
        <p>app content</p>
      </AnchoredToastProvider>,
    )

    expect(screen.getByText('app content')).toBeInTheDocument()
  })

  it.each([['error'], ['info'], ['loading'], ['success'], ['warning']])(
    'shows a %s toast with its title, description and icon',
    async (type) => {
      renderToast({ type, title: 'Saved', description: 'All good' })

      expect(await screen.findByText('Saved')).toBeInTheDocument()
      expect(screen.getByText('All good')).toBeInTheDocument()
      expect(document.querySelector('[data-slot="toast-icon"] svg')).not.toBeNull()
      expect(document.querySelector('[data-slot="toast-icon"]')).toHaveAttribute(
        'data-essential-motion',
      )
    },
  )

  it('leaves out the icon for a toast of no type', async () => {
    renderToast({ title: 'Plain' })

    expect(await screen.findByText('Plain')).toBeInTheDocument()
    expect(document.querySelector('[data-slot="toast-icon"]')).toBeNull()
  })

  it('runs the action button of a toast', async () => {
    const onClick = vi.fn()
    renderToast({ title: 'Undo?', actionProps: { children: 'Undo', onClick } })

    await act(async () => screen.getByRole('button', { name: 'Undo' }).click())

    expect(onClick).toHaveBeenCalledOnce()
  })

  it('shows only the title in a tooltip-style toast', async () => {
    renderToast({
      title: 'Copied',
      description: 'hidden',
      data: { tooltipStyle: true },
    })

    expect(await screen.findByText('Copied')).toBeInTheDocument()
    expect(screen.queryByText('hidden')).toBeNull()
  })

  it('shows nothing for a toast with no anchor', () => {
    renderToast({ title: 'Orphan' }, false)

    expect(screen.queryByText('Orphan')).toBeNull()
  })
})
