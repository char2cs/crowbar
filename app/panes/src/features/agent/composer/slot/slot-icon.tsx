import {
  CheckIcon,
  FileIcon,
  ImageIcon,
  LockIcon,
  PaperclipIcon,
  PencilSimpleIcon,
  PuzzlePieceIcon,
  type Icon,
} from '@phosphor-icons/react'

interface SlotGlyph {
  Icon: Icon
  native: string
  tint?: string
}

const SLOT_GLYPHS: Record<string, SlotGlyph> = {
  check: { Icon: CheckIcon, native: 'Check', tint: 'text-success' },
  lock: { Icon: LockIcon, native: 'Lock' },
  file: { Icon: FileIcon, native: 'File' },
  image: { Icon: ImageIcon, native: 'Images' },
  paperclip: { Icon: PaperclipIcon, native: 'Paperclip' },
  pencil: { Icon: PencilSimpleIcon, native: 'PencilSimple' },
}

const FALLBACK_GLYPH: SlotGlyph = { Icon: PuzzlePieceIcon, native: 'PuzzlePiece' }

export function slotGlyphOf(name: string | undefined): SlotGlyph {
  return (name && SLOT_GLYPHS[name]) || FALLBACK_GLYPH
}
