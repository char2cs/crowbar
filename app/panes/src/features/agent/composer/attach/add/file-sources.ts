import type { PlusItem } from '@/features/agent/composer/attach/picker/plus-item'
import type { WishSource } from '@/sdk/wish/part/file/wish-source'
import type { WishIcon } from '@/sdk/wish/part/wish-icon'

function symbol(name: string): WishIcon {
  return { kind: 'symbol', name }
}

export function itemSource({ id, label, glyph, checked }: PlusItem): WishSource {
  return { id, title: label, icon: symbol(checked ? 'Check' : glyph), opens: 'nothing' }
}

export function fileSources(): WishSource[] {
  return [
    {
      id: 'photos',
      title: 'Photo library',
      icon: symbol('Images'),
      opens: 'photos',
    },
    {
      id: 'camera',
      title: 'Take a photo',
      icon: symbol('Camera'),
      opens: 'camera',
    },
    {
      id: 'files',
      title: 'Attach files',
      icon: symbol('Paperclip'),
      opens: 'files',
    },
  ]
}
