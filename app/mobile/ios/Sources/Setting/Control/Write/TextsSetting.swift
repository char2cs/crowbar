struct TextsSetting: Decodable, Equatable {
  let id: String
  let label: String
  let texts: [String]
  let placeholder: String?

  func write(
    _ text: String,
    at place: Int
  ) -> Message {
    var texts = texts
    texts.replaceSubrange(place..<min(place + 1, texts.count), with: text.isEmpty ? [] : [text])
    return .set(id: id, value: .texts(texts))
  }
}
