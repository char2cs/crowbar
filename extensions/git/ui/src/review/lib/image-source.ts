export function getImgSrc(base64: string | undefined): string | undefined {
  return base64 ? `data:image/*;base64,${base64}` : undefined
}
