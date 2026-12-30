enum SettingValue: Encodable, Equatable {
  case toggle(Bool)
  case choice(String)
  case number(Double)
  case text(String)
  case texts([String])

  private enum Key: String, CodingKey {
    case kind, choice, number, text, texts
    case isOn = "on"
  }

  private static let toggle = "switch"

  private var kind: String {
    switch self {
    case .toggle: Self.toggle
    case .choice: Key.choice.rawValue
    case .number: Key.number.rawValue
    case .text: Key.text.rawValue
    case .texts: Key.texts.rawValue
    }
  }

  func encode(to encoder: any Encoder) throws {
    var fields = encoder.container(keyedBy: Key.self)
    try fields.encode(kind, forKey: .kind)
    switch self {
    case .toggle(let isOn): try fields.encode(isOn, forKey: .isOn)
    case .choice(let choice): try fields.encode(choice, forKey: .choice)
    case .number(let number): try fields.encode(number, forKey: .number)
    case .text(let text): try fields.encode(text, forKey: .text)
    case .texts(let texts): try fields.encode(texts, forKey: .texts)
    }
  }
}
