'use client'

import { useState } from 'react'
import { Dialog, DialogPortal, DialogPrimitive } from '@/components/ui/dialog/dialog'
import { DialogBackdrop } from '@/components/ui/primitive-dialog/dialog-backdrop'
import { DialogViewport } from '@/components/ui/primitive-dialog/dialog-viewport'
import { CloseIcon } from '@/features/agent/agent-icons'

const CLOSE_ICON_SIZE = 14

export function useChatImageLightbox() {
  const [open, setOpen] = useState(false)
  return { open, onOpenChange: setOpen, show: () => setOpen(true) }
}

interface ChatImageLightboxProps {
  src: string
  alt: string
  open: boolean
  onOpenChange: (open: boolean) => void
}

export function ChatImageLightbox({ src, alt, open, onOpenChange }: ChatImageLightboxProps) {
  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogPortal>
        <DialogBackdrop />
        <DialogViewport className="grid-rows-1 items-center p-4" data-swipe="keep">
          <DialogPrimitive.Popup
            data-slot="chat-image-lightbox"
            className="relative row-start-1 max-h-[88vh] max-w-[88vw] origin-center opacity-[calc(1-var(--nested-dialogs))] outline-none transition-opacity duration-200 ease-in-out data-ending-style:opacity-0 data-starting-style:opacity-0"
          >
            <img
              src={src}
              alt={alt}
              className="block max-h-[88vh] max-w-[88vw] rounded-lg object-contain shadow-2xl"
            />
            <DialogPrimitive.Close
              aria-label="Close"
              className="-top-3.5 -right-3.5 absolute flex size-8 in-data-[platform=ios]:size-11 pointer-coarse:after:absolute pointer-coarse:after:size-11 items-center justify-center rounded-full border bg-popover text-foreground shadow-md outline-none focus-visible:ring-2 focus-visible:ring-ring"
            >
              <CloseIcon size={CLOSE_ICON_SIZE} />
            </DialogPrimitive.Close>
          </DialogPrimitive.Popup>
        </DialogViewport>
      </DialogPortal>
    </Dialog>
  )
}
