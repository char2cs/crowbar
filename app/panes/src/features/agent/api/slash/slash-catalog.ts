import type { SlashCatalogCompleteness } from '@/features/agent/api/slash/slash-catalog-completeness'
import type { SlashCatalogItem } from '@/features/agent/api/slash/slash-catalog-item'

export interface SlashCatalog {
  providerId: string
  completeness: SlashCatalogCompleteness
  items: SlashCatalogItem[]
  warnings: string[]
}
