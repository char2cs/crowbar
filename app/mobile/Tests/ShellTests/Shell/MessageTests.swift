import UIKit
import XCTest

@testable import Crowbar

final class MessageTests: XCTestCase {
  private static let link = "crowbar://pair?a=studio.local:3737&c=482913"
  private static let measured: Set<String> = ["findSwipe", "slide", "keyboard", "surroundings"]

  private let sheets: [Message] = [
    .closed(id: "sheet-1"),
    .pickModel(provider: "first", model: "small"),
    .pickEffort(effort: "low"),
    .pickPermission(permission: "ask"),
    .pickPlace(place: "branch"),
    .retryPlaces,
    .addFrom(source: "command"),
    .addFiles(
      files: [
        PickedFile(name: "photo.jpg", path: "/tmp/photo.jpg", mime: "image/jpeg", bytes: 3_145_728)
      ]
    ),
    .removeFile(file: "file-1"),
    .retryFile(file: "file-3"),
    .attach,
    .set(id: "lineHeight", value: .number(1.2)),
    .press(id: "terminal"),
    .leavePage(page: "agents"),
    .moveRow(section: "agents", row: "first", place: 2),
    .moveDot(dot: 1, place: Spot(CGPoint(x: 0.5, y: 0.25)), phase: .moved),
    .setStrength(strength: 0.625, phase: .ended),
    .setDepth(depth: 5, phase: .moved),
    .pickTexture(texture: "sand"),
    .pickSwatch(swatch: 1),
    .pickScheme(scheme: .light),
    .stepTheme(step: .addDot),
  ]

  private let others: [Message] = [
    .pickEntry(menu: "thread-1", entry: "rename"),
    .pressButton(alert: "rename-1", button: "rename", text: "Fix the sign-in"),
    .findRow(place: Spot(CGPoint(x: 200, y: 260))),
    .findElements,
    .carry(row: "thread-1", place: Spot(CGPoint(x: 210, y: 300)), phase: .began),
    .landed,
    .readCode(text: link),
    .cameraRefused,
    .picture(
      id: "space-picture",
      file: PickedFile(name: "mark.png", path: "/tmp/mark.png", mime: "image/png", bytes: 20_480)
    ),
    .newThread,
    .openRunning(row: "row home drafts"),
    .holdRunning(
      row: "row home drafts",
      frame: Frame(left: 18, top: 620, width: 366, height: 50)
    ),
    .seekRunning(text: "tide"),
    .runningStands(height: 248, raised: false),
    .escape,
    .scrollToTop,
    .pressHeaderButton(id: "back-thread"),
    .dismissNote(id: "7"),
    .keyboardPutAway,
    .leave,
    .return,
    .shortcut(id: "new-thread"),
    .menuClosed(menu: "thread-1"),
  ]

  func testEachMessageIsTheExampleOfTheContract() throws {
    var kinds = Self.measured
    for message in sheets + others {
      let written = try fields(message)
      let kind = try XCTUnwrap(written["kind"] as? String)
      XCTAssertEqual(message.name, kind)
      let example = try Contract.example("answers", kind)
      let read = try JSONSerialization.jsonObject(with: example)
      XCTAssertEqual(written as NSDictionary, read as? NSDictionary, kind)
      kinds.insert(kind)
    }
    XCTAssertEqual(kinds, try Contract.kinds("answers"))
  }

  @MainActor
  func testWhatIsMeasuredHasTheFieldsOfTheContract() throws {
    let host = UIView()
    let touch = FingerTouch(at: .zero, movement: .zero, in: host)
    let slide = try XCTUnwrap(Slide(SlideTests.HeldPan(.changed), after: .zero, in: host))
    let note = Notification(name: UIResponder.keyboardWillHideNotification, userInfo: [:])
    let move = KeyboardMove(try XCTUnwrap(KeyboardMotion(note)), to: 0, over: host)
    let cases: [Message] = [
      .findSwipe(touch), .slide(slide), .keyboard(move), .surroundings(Surroundings(around: host)),
    ]
    for message in cases {
      let written = try fields(message)
      let kind = try XCTUnwrap(written["kind"] as? String)
      let example = try Contract.example("answers", kind)
      let read = try JSONSerialization.jsonObject(with: example)
      XCTAssertEqual(Self.names(written), Self.names(read), kind)
    }
  }

  private func fields(_ message: Message) throws -> [String: Any] {
    let json = try JSONSerialization.jsonObject(with: message.json())
    return try XCTUnwrap(json as? [String: Any])
  }

  private static func names(_ value: Any) -> Set<String> {
    guard let fields = value as? [String: Any] else { return [] }
    let inner = fields.flatMap { name, value in names(value).map { "\(name).\($0)" } }
    return Set(fields.keys).union(inner)
  }
}
