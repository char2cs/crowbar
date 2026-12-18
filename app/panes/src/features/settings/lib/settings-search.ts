import { scoreSearchQuery } from '@/lib/search/search-match'
import type { SearchResult } from '@/features/settings/types/search-result'
import type { SettingSearchRecord } from '@/features/settings/types/setting-search-record'

const LABEL_WEIGHT = 11
const KEYWORD_WEIGHT = 6
const TEXT_WEIGHT = 1

function scoreRecord(record: SettingSearchRecord, query: string): number {
  return scoreSearchQuery(query, [
    { value: record.label, weight: LABEL_WEIGHT },
    { value: record.description, weight: TEXT_WEIGHT },
    { value: record.section, weight: TEXT_WEIGHT },
    ...(record.keywords || []).map((keyword) => ({ value: keyword, weight: KEYWORD_WEIGHT })),
  ])
}

export function searchSettingRecords(
  records: SettingSearchRecord[],
  query: string,
): SearchResult[] {
  return records
    .map((record) => ({ ...record, score: scoreRecord(record, query) }))
    .filter((result) => result.score > 0)
    .sort((a, b) => b.score - a.score)
}
