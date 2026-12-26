export type ProjectIconSource = {
  name: string
  avatarEmoji?: string
} & ({ id: string; avatarUrl?: string } | { id?: string; avatarUrl?: undefined })
