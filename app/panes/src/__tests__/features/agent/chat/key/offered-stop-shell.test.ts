import { afterEach, describe, expect, it, vi } from 'vitest'
<<<<<<< HEAD:app/panes/src/__tests__/features/agent/chat/lib/offered-stop-shell.test.ts
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import { offeredStopShell } from '@/features/agent/chat/key/offered-stop-shell'
import * as toasts from '@/features/window/stores/notice/toast-store'
import { ApiError } from '@/lib/errors/problem/api-error'
=======
import * as commands from '@/features/agent/api/chat/agent-chat-commands'
import { offeredStopShell } from '@/features/agent/chat/key/offered-stop-shell'
import * as toasts from '@/features/window/stores/notice/toast-store'
import { ApiError } from '@/lib/errors/problem/api-error'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/__tests__/features/agent/chat/key/offered-stop-shell.test.ts
import * as errors from '@/lib/errors/report'

afterEach(() => vi.restoreAllMocks())

const refusals = [
  {
    name: 'asks for the shell by id and reports a refusal instead of throwing it at the page',
    failure: new ApiError('not running', 409, 'conflict'),
    toasted: 0,
    reported: 1,
  },
  {
    name: 'says a working chat cannot end the shell yet instead of showing the daemon text',
    failure: new ApiError('agent: chat is busy', 409, 'chat_busy'),
    toasted: 1,
    reported: 0,
  },
]

describe('offeredStopShell', () => {
  it('is not offered where the provider cannot be asked', () => {
    expect(offeredStopShell('w1', 'c1', 'withheld')).toBeUndefined()
  })

  it.each(refusals)('$name', async ({ failure, toasted, reported }) => {
    const stop = vi.spyOn(commands, 'stopShell').mockRejectedValue(failure)
    const report = vi.spyOn(errors, 'report').mockImplementation(() => {})
    const shown = vi.spyOn(toasts.toast, 'info').mockImplementation(() => 'id')

    offeredStopShell('w1', 'c1', 'offered')?.('sh-1')

    await vi.waitFor(() => expect(report.mock.calls.length + shown.mock.calls.length).toBe(1))
    expect(stop).toHaveBeenCalledWith('w1', 'c1', 'sh-1')
    expect(shown).toHaveBeenCalledTimes(toasted)
    expect(report).toHaveBeenCalledTimes(reported)
  })
})
