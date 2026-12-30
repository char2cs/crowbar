struct PathTokens {
  private static let digits: Set<Character> = Set("0123456789")
  private static let dot: Character = "."
  private static let arc: Character = "A"
  private static let flags = 3...4

  private var rest: Substring

  init(_ text: String) {
    rest = text[...]
  }

  mutating func command() -> Character? {
    skip()
    guard let letter = rest.first, letter.isLetter else { return nil }
    rest.removeFirst()
    return letter
  }

  mutating func numbers(
    _ count: Int,
    for command: Character
  ) -> [Double]? {
    let found = (0..<count)
      .compactMap { place in
        let isFlag = command == Self.arc && Self.flags.contains(place)
        return isFlag ? flag() : number()
      }
    return found.count == count ? found : nil
  }

  private mutating func flag() -> Double? {
    skip()
    guard let digit = rest.first, Self.digits.contains(digit) else { return nil }
    rest.removeFirst()
    return Double(String(digit))
  }

  private mutating func number() -> Double? {
    skip()
    let sign = rest.prefix { $0 == "-" }
    var digits = rest.dropFirst(sign.count).prefix { Self.digits.contains($0) || $0 == Self.dot }
    if let second = digits.indices.filter({ digits[$0] == Self.dot }).dropFirst().first {
      digits = digits[..<second]
    }
    let number = rest[..<digits.endIndex]
    rest = rest[digits.endIndex...]
    return Double(number)
  }

  private mutating func skip() {
    rest = rest.drop { $0 == " " || $0 == "," || $0.isNewline }
  }
}
