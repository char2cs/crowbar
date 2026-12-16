const MIN_FENCE_LENGTH = 3

function fenceFor(content: string): string {
  const runs = content.match(/`+/g) ?? []
  const longest = runs.reduce((max, run) => Math.max(max, run.length), 0)
  return '`'.repeat(Math.max(MIN_FENCE_LENGTH, longest + 1))
}

export function textAttachmentMarkdown(id: string, text: string): string {
  const fence = fenceFor(text)
  return `${fence}text-attachment:${id}\n${text}\n${fence}`
}

const MARKDOWN_SYNTAX = /[\\`*_~[\]<&]/g

const literal = (text: string) => text.replace(MARKDOWN_SYNTAX, '\\$&')

export function imageMarkdown(alt: string, ref: string): string {
  return `![${literal(alt)}](${ref})`
}

function fileMarkdown(filename: string, ref: string): string {
  return `[${literal(filename)}](${ref})`
}

export function markdownForUpload(result: {
  filename: string
  ref: string
  contentType: string
}): string {
  return result.contentType.startsWith('image/')
    ? imageMarkdown(result.filename, result.ref)
    : fileMarkdown(result.filename, result.ref)
}

export function extensionAttachmentMarkdown(typeId: string, blobKey: string): string {
  return `\`\`\`attachment:${typeId}:${blobKey}\n${blobKey}\n\`\`\``
}
