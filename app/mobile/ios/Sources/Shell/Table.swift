import Foundation

@MainActor
struct Table {
  typealias Draw = @MainActor () -> Void

  private struct Line: DecodableWithConfiguration {
    let draw: Draw

    init(
      from decoder: any Decoder,
      configuration: Variants<Draw>
    ) throws {
      draw = try configuration.read(decoder)
    }
  }

  let lines: Variants<Draw>

  init(_ interface: Interface) {
    lines = Variants(
      Self.sheets(interface.sheets)
        .merging(Self.held(interface)) { $1 }
        .merging(Self.typed(interface)) { $1 }
        .merging(Self.told(interface)) { $1 }
    )
  }

  func draw(_ request: Data) throws -> Draw {
    try JSONDecoder().decode(Line.self, from: request, configuration: lines).draw
  }

  private static func sheets(_ sheets: Sheets) -> [String: Variants<Draw>.Read] {
    [
      "show": Variants.each(SheetRequest.self) { request in { sheets.show(request) } },
      "change": Variants.each(SheetRequest.self) { request in { sheets.change(request) } },
      "close": Variants.each(SheetClosing.self) { closing in { sheets.close(closing.id) } },
    ]
  }

  private static func held(_ interface: Interface) -> [String: Variants<Draw>.Read] {
    let (menu, button, screen) = (interface.menu, interface.newThread, interface.driver)
    return [
      "menu": Variants.each(MenuRequest.self) { request in { menu.show(request) } },
      "elements": Variants.each(ElementList.self) { list in { screen.follow(list) } },
      "newThread": Variants.each(NewThreadRequest.self) { request in { button.show(request) } },
      "hideNewThread": Variants.only { { button.hide() } },
    ]
  }

  private static func typed(_ interface: Interface) -> [String: Variants<Draw>.Read] {
    let (keyboard, shortcuts) = (interface.keyboard, interface.shortcuts)
    return [
      "shortcuts": Variants.each(ShortcutRequest.self) { request in
        { shortcuts.follow(request.items) }
      },
      "keys": Variants.each(KeyRowRequest.self) { request in { keyboard.show(request.items) } },
      "hideKeyboard": Variants.only { { keyboard.hide() } },
    ]
  }

  private static func told(_ interface: Interface) -> [String: Variants<Draw>.Read] {
    let (alerts, sharing, ticks) = (interface.alerts, interface.sharing, interface.ticks)
    return [
      "alert": Variants.each(AlertRequest.self) { request in { alerts.show(request) } },
      "share": Variants.each(ShareRequest.self) { request in { sharing.share(request) } },
      "lookUp": Variants.each(LookUpRequest.self) { request in { sharing.lookUp(request.term) } },
      "tick": Variants.each(TickRequest.self) { request in { ticks.play(request.tick) } },
      "openIosSettings": Variants.only { { interface.openIosSettings() } },
      "look": Variants.each(LookRequest.self) { request in { interface.follow(request) } },
    ]
  }
}
