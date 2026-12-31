enum WrittenPlace: Equatable {
  case text(TextSetting)
  case texts(TextsSetting, place: Int)

  var text: String {
    switch self {
    case .text(let setting): setting.text
    case .texts(let setting, let place): isNew ? "" : setting.texts[place]
    }
  }

  var isNew: Bool {
    guard case .texts(let setting, let place) = self else { return false }
    return place >= setting.texts.count
  }

  func write(_ text: String) -> Message {
    switch self {
    case .text(let setting): .set(id: setting.id, value: .text(text))
    case .texts(let setting, let place): setting.write(text, at: place)
    }
  }
}
