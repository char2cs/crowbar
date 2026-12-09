import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { Button } from '@/review/components/controls/button'

describe('Button', () => {
  it('is a plain button that reports clicks and shows its tooltip as a title', () => {
    const onClick = vi.fn()
    render(
      <Button tooltip="Save it" onClick={onClick}>
        Save
      </Button>,
    )

    const button = screen.getByRole('button', { name: 'Save' })
    fireEvent.click(button)

    expect(button.getAttribute('type')).toBe('button')
    expect(button.getAttribute('title')).toBe('Save it')
    expect(onClick).toHaveBeenCalledTimes(1)
  })

  it('does not report clicks while disabled', () => {
    const onClick = vi.fn()
    render(
      <Button disabled onClick={onClick}>
        Save
      </Button>,
    )

    fireEvent.click(screen.getByRole('button', { name: 'Save' }))

    expect(onClick).not.toHaveBeenCalled()
  })
})
