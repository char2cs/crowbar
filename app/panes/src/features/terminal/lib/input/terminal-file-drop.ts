function quoteTerminalPath(path: string): string {
  const escaped = path.replace(/(["\\$`])/g, '\\$1')
  return /[\s"'\\$`]/.test(path) ? `"${escaped}"` : escaped
}

function isAbsolutePath(entry: string): boolean {
  return entry.startsWith('/')
}

function decodeFileUrl(entry: string): string | null {
  try {
    const url = new URL(entry)
    return url.protocol === 'file:' ? decodeURIComponent(url.pathname) : null
  } catch {
    return null
  }
}

function droppedPath(entry: string): string | null {
  const fileUrlPath = decodeFileUrl(entry)
  if (fileUrlPath !== null) return fileUrlPath
  return isAbsolutePath(entry) ? entry : null
}

export function formatDroppedPathsForTerminal(rawPaths: string[]): string {
  const resolved = rawPaths.map(droppedPath).filter((path): path is string => path !== null)
  if (resolved.length === 0) return ''
  return `${resolved.map(quoteTerminalPath).join(' ')} `
}
