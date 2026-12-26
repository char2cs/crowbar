import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { FontFamilySettingRow } from '@/features/settings/components/tabs/appearance/font-family-setting-row'

afterEach(cleanup)

describe('FontFamilySettingRow', () => {
  it('labels the editor font family row', () => {
    render(<FontFamilySettingRow />)
    expect(screen.getByText('Editor Font Family')).toBeInTheDocument()
  })
})
