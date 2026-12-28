const SVG_PATH = /\.svg$/i

export function getImgSrc(base64: string | null, path: string): string | undefined {
  if (!base64) return undefined
  const type = SVG_PATH.test(path) ? 'image/svg+xml' : 'image/*'
  return `data:${type};base64,${base64}`
}
