struct RunningSpace: Decodable, Equatable {
  let id: String
  let name: String
  let tile: RunningTile
  let rows: [RunningRow]
}
