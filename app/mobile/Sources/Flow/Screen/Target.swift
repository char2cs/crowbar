struct Target: Codable, Equatable {
  var id: String?
  var idStart: String?
  var label: String?
  var says: String?
  var role: String?
  var value: String?
  var state: String?
  var place: Int?

  var name: String {
    let words = [
      ("id", id), ("id that starts with", idStart), ("label", label), ("label with", says),
      ("role", role), ("value", value), ("state", state), ("place", place.map(String.init)),
    ]
    let said = words.compactMap { word, text in text.map { "\(word) “\($0)”" } }
    return "The part with " + said.joined(separator: ", ")
  }

  func fits(_ part: SeenPart) -> Bool {
    let isNamed = agrees(id, part.id) && idStart.map(part.id.hasPrefix) ?? true
    let isLabelled = agrees(label, part.label) && says.map(part.label.contains) ?? true
    let isAlike = agrees(role, part.role) && agrees(value, part.value)
    return isNamed && isLabelled && isAlike && state.map(part.states.contains) ?? true
  }

  private func agrees(
    _ wanted: String?,
    _ found: String?
  ) -> Bool {
    wanted == nil || wanted == found
  }
}
