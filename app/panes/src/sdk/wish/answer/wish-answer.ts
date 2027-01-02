import type { PickedFile } from './picked-file.js'

export type WishAnswer =
  | { kind: 'closed' }
  | { kind: 'pickModel'; provider: string; model: string }
  | { kind: 'pickEffort'; effort: string }
  | { kind: 'pickPermission'; permission: string }
  | { kind: 'pickPlace'; place: string }
  | { kind: 'retryPlaces' }
  | { kind: 'pickEntry'; entry: string }
  | { kind: 'addFrom'; source: string }
  | { kind: 'addFiles'; files: PickedFile[] }
  | { kind: 'removeFile'; file: string }
  | { kind: 'retryFile'; file: string }
  | { kind: 'attach' }
  | { kind: 'name'; text: string }
  | { kind: 'confirmed' }
