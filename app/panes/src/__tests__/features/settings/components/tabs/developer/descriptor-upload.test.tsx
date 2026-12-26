import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { DescriptorUpload } from '@/features/settings/components/tabs/developer/descriptor-upload'

describe('DescriptorUpload', () => {
  it('hands the chosen file to the caller', async () => {
    const onUpload = vi.fn()
    render(<DescriptorUpload uploading={false} onUpload={onUpload} />)
    const file = new File(['id: custom'], 'custom.yaml', { type: 'application/yaml' })

    await userEvent.upload(screen.getByLabelText('Upload agent descriptor'), file)

    expect(onUpload).toHaveBeenCalledWith(file)
  })

  it('shows progress and blocks a second pick while uploading', () => {
    render(<DescriptorUpload uploading onUpload={vi.fn()} />)

    expect(screen.getByLabelText('Adding agent…')).toBeDisabled()
  })
})
