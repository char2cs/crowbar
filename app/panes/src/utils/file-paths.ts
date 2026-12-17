const DRIVE_ROOT_LENGTH = 3

export const normalizePath = (path: string): string => {
  return path.replace(/\\/g, '/')
}

export const stripTrailingPathSeparators = (path: string): string => {
  if (path === '/' || path === '\\') return path
  if (/^[A-Za-z]:[\\/]$/.test(path)) return path
  return path.replace(/[\\/]+$/, '')
}

export const getPathSeparator = (path: string): '/' | '\\' => {
  return path.includes('\\') || /^[A-Za-z]:/.test(path) ? '\\' : '/'
}

const appendSegment = (result: string, segment: string, separator: string): string => {
  const cleanSegment = segment.replace(/^[\\/]+|[\\/]+$/g, '')
  if (!cleanSegment) return result

  const needsSeparator = !/[\\/]$/.test(result)
  return `${result}${needsSeparator ? separator : ''}${cleanSegment}`
}

export const joinPath = (parentPath: string, ...segments: string[]): string => {
  const separator = getPathSeparator(parentPath)
  return segments.reduce((result, segment) => appendSegment(result, segment, separator), parentPath)
}

export const getBaseName = (path: string, fallback = 'Untitled'): string => {
  const strippedPath = stripTrailingPathSeparators(path)
  const normalizedPath = normalizePath(strippedPath)
  const name = normalizedPath.split('/').filter(Boolean).pop()
  return name || fallback
}

export const getDirName = (path: string): string => {
  const strippedPath = stripTrailingPathSeparators(path)
  const lastSeparatorIndex = Math.max(strippedPath.lastIndexOf('/'), strippedPath.lastIndexOf('\\'))

  if (lastSeparatorIndex < 0) return ''
  if (/^[A-Za-z]:[\\/]/.test(strippedPath) && lastSeparatorIndex === 2) {
    return strippedPath.slice(0, DRIVE_ROOT_LENGTH)
  }
  if (lastSeparatorIndex === 0) return strippedPath[0] || '/'

  return strippedPath.slice(0, lastSeparatorIndex)
}

export const pathStartsWithRoot = (fullPath: string, rootPath: string): boolean => {
  const normalizedFullPath = normalizePath(stripTrailingPathSeparators(fullPath))
  const normalizedRootPath = normalizePath(stripTrailingPathSeparators(rootPath))
  const fullPathForCompare = /^[A-Za-z]:\//.test(normalizedFullPath)
    ? normalizedFullPath.toLowerCase()
    : normalizedFullPath
  const rootPathForCompare = /^[A-Za-z]:\//.test(normalizedRootPath)
    ? normalizedRootPath.toLowerCase()
    : normalizedRootPath

  const rootPrefix = rootPathForCompare.endsWith('/')
    ? rootPathForCompare
    : `${rootPathForCompare}/`

  return fullPathForCompare === rootPathForCompare || fullPathForCompare.startsWith(rootPrefix)
}

export const getRelativePath = (
  fullPath: string,
  rootFolderPath: string | null | undefined,
): string => {
  if (!rootFolderPath) return fullPath

  const normalizedFullPath = normalizePath(stripTrailingPathSeparators(fullPath))
  const normalizedRootPath = normalizePath(stripTrailingPathSeparators(rootFolderPath))

  if (pathStartsWithRoot(fullPath, rootFolderPath)) {
    if (normalizedFullPath.length === normalizedRootPath.length) return ''
    const relativeOffset = normalizedRootPath.endsWith('/')
      ? normalizedRootPath.length
      : normalizedRootPath.length + 1
    return normalizedFullPath.substring(relativeOffset)
  }

  return fullPath
}
