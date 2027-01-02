struct ChoiceSetting: Decodable, Equatable {
  let id: String
  let label: String
  let choices: [Choice]
  let chosen: String?

  var title: String { choices.first { $0.id == chosen }?.title ?? "" }

  func choose(_ choice: String?) -> Message? {
    guard let choice, choice != chosen else { return nil }
    return .set(id: id, value: .choice(choice))
  }
}
