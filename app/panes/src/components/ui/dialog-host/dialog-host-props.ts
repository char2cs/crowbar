import type { DialogRequest } from '@/components/ui/dialog-host/dialog-request'

export interface DialogHostProps {
  request: DialogRequest
  onSettled(): void
}
