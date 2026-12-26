import type { SearchCandidateField } from '@/lib/search/search-candidate-field'

const COMBINING_MARKS = /[̀-ͯ]/g
const NON_ALPHANUMERIC = /[^a-z0-9]+/g
const DEFAULT_WEIGHT = 1
const NO_MATCH = 0

function normalizeSearchText(value: string) {
  return value
    .normalize('NFKD')
    .replace(COMBINING_MARKS, '')
    .toLowerCase()
    .replace(NON_ALPHANUMERIC, ' ')
    .trim()
}

function compactSearchText(value: string) {
  return normalizeSearchText(value).replace(/\s+/g, '')
}

function searchTextIncludes(value: string, normalizedQuery: string, compactQuery: string) {
  return (
    normalizeSearchText(value).includes(normalizedQuery) ||
    compactSearchText(value).includes(compactQuery)
  )
}

export function matchesSearchQuery(query: string, candidates: string[]) {
  const normalizedQuery = normalizeSearchText(query)
  if (!normalizedQuery) return true

  const compactQuery = compactSearchText(query)

  return candidates.some((candidate) =>
    searchTextIncludes(candidate, normalizedQuery, compactQuery),
  )
}

function scoreToken(token: string, fields: SearchCandidateField[]) {
  const compactToken = compactSearchText(token)
  const matched = fields.filter((field) => searchTextIncludes(field.value, token, compactToken))
  if (matched.length === 0) return null
  return matched.reduce((total, field) => total + (field.weight ?? DEFAULT_WEIGHT), NO_MATCH)
}

export function scoreSearchQuery(query: string, fields: SearchCandidateField[]) {
  const tokens = normalizeSearchText(query).split(/\s+/).filter(Boolean)
  const tokenScores = tokens.map((token) => scoreToken(token, fields))

  if (tokenScores.includes(null)) return NO_MATCH
  return tokenScores.reduce<number>(
    (total, tokenScore) => total + (tokenScore ?? NO_MATCH),
    NO_MATCH,
  )
}
