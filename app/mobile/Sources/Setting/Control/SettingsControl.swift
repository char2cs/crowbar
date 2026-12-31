enum SettingsControl: Decodable, Equatable {
  case toggle(SwitchSetting)
  case select(ChoiceSetting)
  case segmented(ChoiceSetting)
  case number(NumberSetting)
  case text(TextSetting)
  case texts(TextsSetting)
  case readout(ReadoutSetting)
  case mark(MarkSetting)
  case button(ButtonSetting)
  case open(OpenSetting)

  static let variants = Variants<Self>([
    "switch": Variants.each(SwitchSetting.self) { .toggle($0) },
    "select": Variants.each(ChoiceSetting.self) { .select($0) },
    "segmented": Variants.each(ChoiceSetting.self) { .segmented($0) },
    "number": Variants.each(NumberSetting.self) { .number($0) },
    "text": Variants.each(TextSetting.self) { .text($0) },
    "texts": Variants.each(TextsSetting.self) { .texts($0) },
    "readout": Variants.each(ReadoutSetting.self) { .readout($0) },
    "mark": Variants.each(MarkSetting.self) { .mark($0) },
    "button": Variants.each(ButtonSetting.self) { .button($0) },
    "open": Variants.each(OpenSetting.self) { .open($0) },
  ])

  var isWide: Bool {
    switch self {
    case .segmented, .text, .texts: true
    default: false
    }
  }

  var isStill: Bool {
    switch self {
    case .readout, .mark, .open: true
    default: false
    }
  }

  var opens: String? {
    guard case .open(let open) = self else { return nil }
    return open.id
  }

  init(from decoder: any Decoder) throws {
    self = try Self.variants.read(decoder)
  }
}
