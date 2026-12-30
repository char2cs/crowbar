import UIKit
import XCTest

@testable import Crowbar

final class MessageTests: XCTestCase {
  private enum Shape: Decodable, Equatable {
    case fields([String: Shape])
    case text
    case number

    init(from decoder: any Decoder) throws {
      let value = try decoder.singleValueContainer()
      if let fields = try? value.decode([String: Shape].self) {
        self = .fields(fields)
        return
      }
      self = (try? value.decode(String.self)) == nil ? .number : .text
    }
  }

  @MainActor
  func testEachMessageHasTheFieldsThatRustReads() throws {
    let host = UIView()
    let touch = FingerTouch(at: .zero, speed: .zero, in: host)
    let slide = try XCTUnwrap(Slide(SlideTests.HeldPan(.changed), in: host))
    let note = Notification(
      name: UIResponder.keyboardWillHideNotification,
      userInfo: [UIResponder.keyboardFrameEndUserInfoKey: NSValue(cgRect: .zero)]
    )
    let move = try XCTUnwrap(KeyboardMove(note, over: host))
    let cases: [(String, Message)] = [
      ("findSwipe", .findSwipe(touch)),
      ("slide", .slide(slide)),
      ("keyboard", .keyboard(move)),
    ]
    for (kind, message) in cases {
      let written = try JSONEncoder().encode(message)
      let shape = try JSONDecoder().decode([String: Shape].self, from: written)
      XCTAssertEqual(shape, try listed(kind), kind)
    }
  }

  private func listed(_ kind: String) throws -> [String: Shape] {
    let file = URL(fileURLWithPath: #filePath)
      .deletingLastPathComponent()
      .deletingLastPathComponent()
      .appendingPathComponent("Contract/sheet.json")
    let answers = try JSONSerialization.jsonObject(with: Data(contentsOf: file))
    let all = (answers as? [String: Any])?["answers"] as? [[String: Any]]
    let example = try XCTUnwrap(all?.first { $0["kind"] as? String == kind })
    let json = try JSONSerialization.data(withJSONObject: example)
    return try JSONDecoder().decode([String: Shape].self, from: json)
  }
}
