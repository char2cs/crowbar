import { useRef, useState } from 'react'
import { Button } from '@/components/ui/button/button'
import { Dialog } from '@/components/ui/dialog/dialog'
import { DialogContent } from '@/components/ui/dialog/dialog-content'
import { DialogDescription } from '@/components/ui/dialog/dialog-description'
import { DialogFooter } from '@/components/ui/dialog/dialog-footer'
import { DialogHeader } from '@/components/ui/dialog/dialog-header'
import { DialogTitle } from '@/components/ui/dialog/dialog-title'
import type { DialogHostProps } from '@/components/ui/dialog-host/dialog-host-props'
import type { DialogRequest } from '@/components/ui/primitive-dialog/dialog-request'
import { Input } from '@/components/ui/input/input'
import { LITERAL_TEXT } from '@/lib/interaction/literal-text'

const PROMPT = 'prompt'
const CONFIRM = 'confirm'

type PromptFormProps = {
  request: DialogRequest
  value: string
  onChange: (value: string) => void
  onSubmit: VoidFunction
}

function PromptForm({ onChange, onSubmit, request, value }: PromptFormProps) {
  const placeholder = request.kind === PROMPT ? request.placeholder : undefined
  const handleSubmit = (event: React.FormEvent) => {
    event.preventDefault()
    onSubmit()
  }

  return (
    <form className="flex flex-col gap-2 px-6 pb-6" onSubmit={handleSubmit}>
      <label className="flex flex-col gap-2 text-sm text-foreground">
        {request.message}
        <Input
          {...LITERAL_TEXT}
          autoFocus
          value={value}
          placeholder={placeholder}
          onChange={(event) => onChange(event.target.value)}
        />
      </label>
    </form>
  )
}

function confirmVariant(request: DialogRequest) {
  return request.kind === CONFIRM && request.destructive ? 'destructive' : 'default'
}

function useDialogSettlement(request: DialogRequest, onSettled: VoidFunction) {
  const [value, setValue] = useState(request.kind === PROMPT ? request.defaultValue : '')
  const settled = useRef(false)
  const settle = (notifyCaller: VoidFunction) => {
    if (settled.current) return
    settled.current = true
    notifyCaller()
    onSettled()
  }
  const dismiss = () => settle(request.onDismiss)
  const confirm = () => {
    if (request.kind !== PROMPT) return settle(request.onConfirm)

    settle(() => request.onConfirm(value))
  }

  return { confirm, dismiss, setValue, value }
}

export function DialogHost({ request, onSettled }: DialogHostProps) {
  const cancelRef = useRef<HTMLButtonElement>(null)
  const { confirm, dismiss, setValue, value } = useDialogSettlement(request, onSettled)
  const isPrompt = request.kind === PROMPT

  return (
    <Dialog open onOpenChange={(next) => !next && dismiss()}>
      <DialogContent initialFocus={request.kind === CONFIRM ? cancelRef : undefined}>
        <DialogHeader>
          <DialogTitle>{request.title}</DialogTitle>
          {!isPrompt && (
            <DialogDescription render={<div />} className="whitespace-pre-wrap">
              {request.message}
            </DialogDescription>
          )}
        </DialogHeader>
        {isPrompt && (
          <PromptForm request={request} value={value} onChange={setValue} onSubmit={confirm} />
        )}
        <DialogFooter>
          <Button ref={cancelRef} variant="outline" onClick={dismiss}>
            {request.cancelLabel}
          </Button>
          <Button variant={confirmVariant(request)} onClick={confirm}>
            {request.confirmLabel}
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}
