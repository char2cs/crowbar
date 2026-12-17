import { filterWords } from '@platejs/combobox'

export type InlineComboboxFilter = (
  item: { value: string; group?: string; keywords?: string[]; label?: string },
  search: string,
) => boolean

export const defaultInlineComboboxFilter: InlineComboboxFilter = (
  { group, keywords = [], label, value },
  search,
) => {
  const terms = [value, ...keywords, group, label].filter((term): term is string => Boolean(term))

  return Array.from(new Set(terms)).some((keyword) => filterWords(keyword, search))
}
