import Foundation

enum Message: Encodable, Equatable {
  typealias Ask = @MainActor (Message) -> Data
  typealias Say = @MainActor (Message) -> Void

  case closed(id: String)
  case pickModel(provider: String, model: String)
  case pickEffort(effort: String)
  case pickPermission(permission: String)
  case pickPlace(place: String)
  case retryPlaces
  case addFrom(source: String)
  case addFiles(files: [PickedFile])
  case removeFile(file: String)
  case retryFile(file: String)
  case attach
  case set(id: String, value: SettingValue)
  case press(id: String)
  case leavePage(page: String)
  case moveRow(section: String, row: String, place: Int)
  case moveDot(dot: Int, place: Spot, phase: Phase)
  case setStrength(strength: Double, phase: Phase)
  case setDepth(depth: Double, phase: Phase)
  case pickTexture(texture: String)
  case pickSwatch(swatch: Int)
  case pickScheme(scheme: Scheme)
  case stepTheme(step: ThemeStep)
  case pickEntry(menu: String, entry: String)
  case pressButton(alert: String, button: String, text: String?)
  case findRow(place: Spot)
  case findElements
  case carry(row: String, place: Spot, phase: Phase)
  case landed
  case findSwipe(FingerTouch)
  case slide(Slide)
  case readCode(text: String)
  case cameraRefused
  case picture(id: String, file: PickedFile)
  case newThread
  case openRunning(row: String)
  case holdRunning(row: String, frame: Frame)
  case seekRunning(text: String)
  case runningStands(height: Double, raised: Bool)
  case escape
  case scrollToTop
  case pressHeaderButton(id: String)
  case dismissNote(id: String)
  case keyboard(KeyboardMove)
  case keyboardPutAway
  case surroundings(Surroundings)
  case leave
  case `return`
  case shortcut(id: String)
  case menuClosed(menu: String)

  private enum MoveRowCodingKeys: String, CodingKey {
    case section, row
    case place = "to"
  }

  private enum MoveDotCodingKeys: String, CodingKey {
    case dot, phase
    case place = "at"
  }

  private enum FindRowCodingKeys: String, CodingKey {
    case place = "at"
  }

  private enum CarryCodingKeys: String, CodingKey {
    case row, phase
    case place = "at"
  }

  private static let kind = "kind"
  private static let whole = "_0"

  var name: String { Mirror(reflecting: self).children.first?.label ?? "\(self)" }

  func json() throws -> Data {
    let written = try write(self)
    let read = try JSONSerialization.jsonObject(with: written) as? [String: [String: Any]]
    guard let (kind, parts) = read?.first else {
      throw EncodingError.invalidValue(self, .init(codingPath: [], debugDescription: Self.kind))
    }
    let fields = parts[Self.whole] as? [String: Any] ?? parts
    return try JSONSerialization.data(
      withJSONObject: fields.merging([Self.kind: kind]) { $1 }
    )
  }

  private func write<Part: Encodable>(_ part: Part) throws -> Data {
    try JSONEncoder().encode(part)
  }
}

extension JSONEncoder {
  @available(*, unavailable, message: "Rust reads only what json() writes")
  func encode(_ message: Message) throws -> Data { try message.json() }
}
