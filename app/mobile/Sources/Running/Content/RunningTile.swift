enum RunningTile: Decodable, Equatable {
  case letter(String, Tint)
  case emoji(String)
  case symbol(String, RunningPart.Tone)
  case file(String)

  private struct Letter: Decodable {
    let letter: String
    let color: Tint
  }

  private struct Emoji: Decodable {
    let text: String
  }

  private struct Drawn: Decodable {
    let name: String
    let tone: RunningPart.Tone
  }

  private struct Kept: Decodable {
    let path: String
  }

  static let variants = Variants<Self>([
    "letter": Variants.each(Letter.self) { .letter($0.letter, $0.color) },
    "emoji": Variants.each(Emoji.self) { .emoji($0.text) },
    "symbol": Variants.each(Drawn.self) { .symbol($0.name, $0.tone) },
    "file": Variants.each(Kept.self) { .file($0.path) },
  ])

  init(from decoder: any Decoder) throws {
    self = try Self.variants.read(decoder)
  }
}
