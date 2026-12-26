type AttachmentLangKind = 'text-attachment' | 'attachment'

interface ParsedAttachmentLang {
  kind: AttachmentLangKind
  id: string
}

interface ExtensionAttachmentRef {
  typeId: string
  blobKey: string
}

const ID_PATTERNS: Record<AttachmentLangKind, RegExp> = {
  'text-attachment': /^[A-Za-z0-9_-]{6,}$/,
  attachment: /^[^\s:]+:[^\s:]+$/,
}

function isKind(kind: string): kind is AttachmentLangKind {
  return kind in ID_PATTERNS
}

export function parseAttachmentLang(lang: string | null | undefined): ParsedAttachmentLang | null {
  if (!lang) return null
  const colon = lang.indexOf(':')
  if (colon === -1) return null
  const kind = lang.slice(0, colon)
  const id = lang.slice(colon + 1)
  if (!isKind(kind) || !ID_PATTERNS[kind].test(id)) return null
  return { kind, id }
}

export function extensionAttachmentRef(
  lang: string | null | undefined,
): ExtensionAttachmentRef | null {
  const parsed = parseAttachmentLang(lang)
  if (parsed?.kind !== 'attachment') return null
  const [typeId = '', blobKey = ''] = parsed.id.split(':')
  return { typeId, blobKey }
}
