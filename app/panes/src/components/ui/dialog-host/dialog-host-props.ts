import type { DialogRequest } from '@/components/ui/primitive-dialog/dialog-request'

export interface DialogHostProps {
  request: DialogRequest
  onSettled(): void
}
