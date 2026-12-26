const IMAGE_EXTENSIONS: readonly string[] = ['png', 'jpg', 'jpeg', 'gif', 'webp', 'svg', 'bmp']

export function isImagePath(path: string): boolean {
  const extension = path.split(/[?#]/)[0]?.split('.').pop()?.toLowerCase() ?? ''
  return IMAGE_EXTENSIONS.includes(extension)
}
