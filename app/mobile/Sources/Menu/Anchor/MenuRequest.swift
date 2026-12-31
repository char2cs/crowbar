struct MenuRequest: Decodable {
  let id: String
  let anchor: Frame
  let groups: [MenuGroup]
}
