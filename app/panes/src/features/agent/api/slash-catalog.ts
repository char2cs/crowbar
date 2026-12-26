import type { SlashCatalogCompleteness } from '@/features/agent/api/slash-catalog-completeness'
import type { SlashCatalogItem } from '@/features/agent/api/slash-catalog-item'

export interface SlashCatalog {
  providerId: string
  completeness: SlashCatalogCompleteness
  items: SlashCatalogItem[]
  warnings: string[]
}
