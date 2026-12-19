import { render, screen, waitFor } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'

vi.mock('@/features/agent/api/provider/agent-providers-api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/agent/api/provider/agent-providers-api')>()),
  getDefaultPermissionLevel: vi.fn().mockResolvedValue('trusted'),
  updateDefaultPermissionLevel: vi.fn(),
}))

import { DefaultPermissionLevelSetting } from '@/features/settings/components/tabs/chat/default-permission-level-setting'

describe('DefaultPermissionLevelSetting', () => {
  it('shows the level the daemon reports', async () => {
    render(<DefaultPermissionLevelSetting />)

    await waitFor(() =>
      expect(screen.getByTestId('default-permission-level-trigger')).toHaveTextContent(/trusted/i),
    )
  })
})
