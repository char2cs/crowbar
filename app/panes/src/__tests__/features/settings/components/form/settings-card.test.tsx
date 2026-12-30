import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { SettingsCard } from '@/features/settings/components/form/settings-card'

describe('SettingsCard', () => {
  it('holds the rows of its section', () => {
    render(<SettingsCard>content</SettingsCard>)
    expect(screen.getByText('content')).toBeInTheDocument()
  })
})
