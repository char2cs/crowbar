import Foundation

@MainActor
struct Table {
  typealias Draw = @MainActor () -> Void
  typealias Lines = Variants<Draw>

  private struct Line: DecodableWithConfiguration {
    let draw: Draw

    init(
      from decoder: any Decoder,
      configuration: Lines
    ) throws {
      draw = try configuration.read(decoder)
    }
  }

  let lines: Lines

  init(_ interface: Interface) {
    lines = Lines(
      Self.sheets(interface)
        .merging(Self.held(interface)) { $1 }
        .merging(Self.seen(interface)) { $1 }
        .merging(Self.typed(interface)) { $1 }
        .merging(Self.told(interface)) { $1 }
    )
  }

  func draw(_ request: Data) throws -> Draw {
    try JSONDecoder().decode(Line.self, from: request, configuration: lines).draw
  }

  private static func each<Part: Decodable & Sendable>(
    _ part: Part.Type,
    _ draw: @escaping @MainActor (Part) -> Void
  ) -> Lines.Read {
    Lines.each(part) { part in { draw(part) } }
  }

  private static func only(_ draw: @escaping Draw) -> Lines.Read {
    Lines.only { draw }
  }

  private static func sheets(_ interface: Interface) -> [String: Lines.Read] {
    let (sheets, picks) = (interface.sheets, interface.picks)
    return [
      "show": each(SheetRequest.self) { sheets.show($0) },
      "change": each(SheetRequest.self) { sheets.change($0) },
      "close": each(SheetClosing.self) { interface.close($0.id) },
      "closeSheets": only { interface.clear() },
      "pickPicture": each(PictureRequest.self) { picks.open($0) },
      "dropFiles": each(FileDrop.self) { picks.drop($0.paths) },
    ]
  }

  private static func held(_ interface: Interface) -> [String: Lines.Read] {
    let (menu, card, screen) = (interface.menu, interface.running, interface.driver)
    let (header, notes) = (interface.header, interface.notes)
    return [
      "menu": each(MenuRequest.self) { menu.show($0) },
      "screenChanged": only { screen.announce() },
      "newThread": each(NewThreadRequest.self) { card.show($0) },
      "hideNewThread": only { card.isHidden = true },
      "running": each(RunningContent.self) { card.show($0) },
      "placeRunning": each(RunningPlace.self) { card.move($0) },
      "hideRunning": only { card.isHidden = true },
      "headerButtons": each(HeaderRequest.self) { header.follow($0.buttons) },
      "notes": each(NotesRequest.self) { notes.follow($0.notes) },
    ]
  }

  private static func seen(_ interface: Interface) -> [String: Lines.Read] {
    let (camera, capsule) = (interface.camera, interface.capsule)
    return [
      "camera": each(CameraRequest.self) { camera.show($0) },
      "closeCamera": only { camera.close() },
      "capsule": each(CapsuleRequest.self) { capsule.show($0) },
      "hideCapsule": only { capsule.hide() },
    ]
  }

  private static func typed(_ interface: Interface) -> [String: Lines.Read] {
    let (keyboard, shortcuts) = (interface.keyboard, interface.shortcuts)
    return [
      "shortcuts": each(ShortcutRequest.self) { shortcuts.follow($0.items) },
      "keys": each(KeyRowRequest.self) { keyboard.show($0.items) },
      "hideKeyboard": only { keyboard.hide() },
    ]
  }

  private static func told(_ interface: Interface) -> [String: Lines.Read] {
    let (alerts, sharing, ticks) = (interface.alerts, interface.sharing, interface.ticks)
    let announcer = interface.announcer
    return [
      "announce": each(AnnounceRequest.self) { announcer.say($0) },
      "alert": each(AlertRequest.self) { alerts.show($0) },
      "share": each(ShareRequest.self) { sharing.share($0) },
      "lookUp": each(LookUpRequest.self) { sharing.lookUp($0.term) },
      "tick": each(TickRequest.self) { ticks.play($0.tick) },
      "openIosSettings": only { interface.openIosSettings() },
      "look": each(LookRequest.self) { interface.follow($0) },
    ]
  }
}
