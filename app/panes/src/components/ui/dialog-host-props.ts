import type { DialogRequest } from '@/components/ui/dialog-request'

export interface DialogHostProps {
  request: DialogRequest
  onSettled(): void
}
