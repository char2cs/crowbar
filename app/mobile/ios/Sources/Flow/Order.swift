struct Order: Decodable, Equatable {
  let id: Int
  let settles: Settling
  let patience: Double
  let command: Command
}
