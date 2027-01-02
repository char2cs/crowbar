import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'
import { OfflineNotice } from '@/features/agent/trays/failure/offline-notice'

it('says that typing goes on and sending waits', () => {
  render(<OfflineNotice />)
  expect(screen.getByTestId('agent-offline-notice')).toHaveTextContent('You are offline')
  expect(screen.getByTestId('agent-failed-hint')).toHaveTextContent(/Sending is paused/)
})
