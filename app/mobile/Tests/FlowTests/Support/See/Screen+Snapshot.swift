import XCTest

@MainActor
extension Screen {
  private static let roles: [XCUIElement.ElementType: String] = [
    .alert: "alert", .button: "button", .cell: "cell", .image: "image", .key: "key",
    .keyboard: "keyboard", .link: "link", .menuItem: "menuItem",
    .popUpButton: "button", .searchField: "field",
    .secureTextField: "field", .sheet: "sheet", .slider: "slider", .staticText: "text",
    .switch: "switch", .textField: "field", .textView: "field", .webView: "webPage",
  ]

  init(_ snapshot: any XCUIElementSnapshot) {
    self.init(area: Area(snapshot.frame), parts: Self.parts(in: snapshot))
  }

  private static func parts(in snapshot: any XCUIElementSnapshot) -> [SeenPart] {
    let part = part(snapshot)
    let isNamed = !(part.id + part.label).isEmpty || part.role != "other" || part.value != nil
    return (isNamed ? [part] : []) + snapshot.children.flatMap(parts)
  }

  private static func part(_ snapshot: any XCUIElementSnapshot) -> SeenPart {
    let states = [(snapshot.isSelected, "selected"), (!snapshot.isEnabled, "disabled")]
    return SeenPart(
      id: snapshot.identifier,
      label: snapshot.label,
      role: roles[snapshot.elementType] ?? "other",
      value: snapshot.value.map { SeenPart.read("\($0)") },
      states: states.filter(\.0).map(\.1),
      area: Area(snapshot.frame)
    )
  }
}
