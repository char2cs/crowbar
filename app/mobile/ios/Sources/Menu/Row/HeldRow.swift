struct HeldRow: Decodable, Equatable {
  let id: String
  let frame: Frame
  let corner: Double
  let groups: [MenuGroup]
  let movable: Bool
}
