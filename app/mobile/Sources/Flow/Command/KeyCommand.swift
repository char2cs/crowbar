enum KeyCommand: Decodable, Equatable {
  case type(text: String)
  case press(key: String, holding: [HeldKey])
}
