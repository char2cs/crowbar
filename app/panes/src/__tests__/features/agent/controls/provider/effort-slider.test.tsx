import { fireEvent, render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { EffortSlider } from '@/features/agent/controls/provider/effort-slider'

const levels = ['low', 'medium', 'high', 'xhigh']

function draw(over: { effort?: string; defaultEffort?: string; levels?: string[] } = {}) {
  const onPick = vi.fn()
  render(
    <EffortSlider
      levels={over.levels ?? levels}
      effort={over.effort ?? 'medium'}
      defaultEffort={over.defaultEffort ?? ''}
      onPick={onPick}
    />,
  )
  return { onPick, slider: screen.queryByRole('slider') }
}

describe('EffortSlider', () => {
  it('draws nothing for a model with no levels', () => {
    const { slider } = draw({ levels: [] })
    expect(slider).toBeNull()
  })

  it.each([
    { effort: 'low', now: 0, text: 'Low' },
    { effort: 'xhigh', now: 3, text: 'XHigh' },
  ])('places $effort at step $now', ({ effort, now, text }) => {
    const { slider } = draw({ effort })
    expect(slider).toHaveAttribute('aria-valuenow', String(now))
    expect(slider).toHaveAttribute('aria-valuetext', text)
  })

  it('shows the model’s default while none is chosen', () => {
    const { slider } = draw({ effort: '', defaultEffort: 'high' })
    expect(slider).toHaveAttribute('aria-valuetext', 'High (default)')
    expect(slider).toHaveAttribute('aria-valuenow', '2')
  })

  it('reports no position for an effort the model does not declare', () => {
    const { slider } = draw({ effort: 'ultra' })
    expect(slider).not.toHaveAttribute('aria-valuenow')
  })

  it.each([
    { key: 'ArrowRight', picked: 'high' },
    { key: 'ArrowUp', picked: 'high' },
    { key: 'ArrowLeft', picked: 'low' },
    { key: 'ArrowDown', picked: 'low' },
  ])('$key moves to $picked', ({ key, picked }) => {
    const { onPick } = draw()
    fireEvent.keyDown(screen.getByRole('slider'), { key })
    expect(onPick).toHaveBeenCalledWith(picked)
  })

  it('ignores other keys', () => {
    const { onPick } = draw()
    fireEvent.keyDown(screen.getByRole('slider'), { key: 'Enter' })
    expect(onPick).not.toHaveBeenCalled()
  })

  it('picks the level whose tick is clicked', () => {
    const { onPick } = draw()
    fireEvent.click(screen.getByRole('button', { name: 'XHigh' }))
    expect(onPick).toHaveBeenCalledWith('xhigh')
  })
})
