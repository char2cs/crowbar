'use client'

<<<<<<< HEAD:app/panes/src/features/agent/composer/plate/attachments/zoomable-chat-image.tsx
import { cn } from '@/lib/styling/class-names'
import { ChatImageLightbox, useChatImageLightbox } from './chat-image-lightbox'
=======
import { cn } from '@/lib/styling/class-names'
import { ChatImageLightbox, useChatImageLightbox } from '@/features/agent/composer/plate/attachments/image/chat-image-lightbox'
>>>>>>> pkt/RS-24-rs3-r1:app/panes/src/features/agent/composer/plate/attachments/image/zoomable-chat-image.tsx

const IMAGE_MAX_HEIGHT_CLASS = 'max-h-80'

export function ZoomableChatImage({ src, alt }: { src: string; alt: string }) {
  const lightbox = useChatImageLightbox()
  return (
    <>
      <button
        type="button"
        onClick={lightbox.show}
        className="group/zoom relative inline-block cursor-zoom-in rounded"
      >
        <img
          src={src}
          alt={alt}
          className={cn(
            'markdown-image inline-block w-auto max-w-full rounded object-contain',
            IMAGE_MAX_HEIGHT_CLASS,
          )}
        />
        <span className="absolute inset-0 rounded bg-black/0 transition-colors group-hover/zoom:bg-black/10" />
      </button>
      <ChatImageLightbox
        src={src}
        alt={alt}
        open={lightbox.open}
        onOpenChange={lightbox.onOpenChange}
      />
    </>
  )
}
