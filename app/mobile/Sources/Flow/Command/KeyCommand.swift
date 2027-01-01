enum KeyCommand: Decodable, Equatable {
  case type(text: String)
  case erase(count: Int)
  case press(key: String, holding: [HeldKey])
}
