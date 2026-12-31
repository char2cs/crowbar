struct Note: Decodable, Equatable {
  let id: String
  let color: Tint?
  let title: String?
  let text: String
  let area: Frame

  var label: String { [title, text].compactMap(\.self).joined(separator: ", ") }
}
