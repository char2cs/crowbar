enum PressedKey: Equatable {
  case letter(String)
  case named(NamedKey)

  init(_ key: String) throws {
    if let named = NamedKey(rawValue: key) {
      self = .named(named)
      return
    }
    guard key.count == 1 else {
      let known = NamedKey.allCases.map(\.rawValue).joined(separator: ", ")
      throw Problem(what: "No key is called “\(key)”. It takes one character, or \(known)")
    }
    self = .letter(key)
  }
}
