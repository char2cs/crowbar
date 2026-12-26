export interface ReviewMessage {
  id: string
  author: string | null
  isAgent: boolean
  body: string
  createdAt: string
  providerId?: string
  chatId?: string
  avatarUrl?: string
}
