import { FailureNotice } from '@/features/agent/transcript/rows/notice/failure-notice'

export function OfflineNotice() {
  return (
    <FailureNotice
      tone="warn"
      headline="You are offline"
      hint="You can keep typing. Sending is paused until this host is reachable again."
      headlineTestId="agent-offline-notice"
    />
  )
}
