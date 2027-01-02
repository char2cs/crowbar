struct RunningRow: Decodable, Equatable {
  let id: String
  let tile: RunningTile?
  let name: RunningPart
  let detail: [RunningPart]
  let badges: [RunningPart]
  let spins: Bool
  let words: String?
}
