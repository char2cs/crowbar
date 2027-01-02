enum SheetContent: Decodable, Equatable {
  case models(ModelsContent)
  case add(AddContent)
  case settings(SettingsContent)
  case theme(ThemeContent)
  case places(PlacesContent)

  static let variants = Variants<Self>([
    "models": Variants.each(ModelsContent.self) { .models($0) },
    "add": Variants.each(AddContent.self) { .add($0) },
    "settings": Variants.each(SettingsContent.self) { .settings($0) },
    "theme": Variants.each(ThemeContent.self) { .theme($0) },
    "places": Variants.each(PlacesContent.self) { .places($0) },
  ])

  var style: SheetStyle {
    switch self {
    case .models, .places: .half
    case .add: .fitting
    case .settings: .full
    case .theme: .low
    }
  }

  func changesItsHeight(from before: Self) -> Bool {
    guard case .theme(let old) = before, case .theme(let new) = self else {
      return style == .fitting
    }
    return (old.colors == nil) != (new.colors == nil)
  }

  init(from decoder: any Decoder) throws {
    self = try Self.variants.read(decoder)
  }
}
