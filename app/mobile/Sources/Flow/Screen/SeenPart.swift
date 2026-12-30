struct SeenPart: Encodable, Equatable {
  let id: String
  let label: String
  let role: String
  var value: String?
  var states: [String] = []
  let area: Area
}
