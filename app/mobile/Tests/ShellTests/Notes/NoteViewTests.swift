import UIKit
import XCTest

@testable import Crowbar

final class NoteViewTests: XCTestCase {
  @MainActor
  func testASwipeAndVoiceOverAskRustToTakeTheNoteAway() throws {
    let rust = Rust()
    let stage = Stage.lit()
    let view = NoteView(strip: nil, say: rust.say)
    stage.view.addSubview(view)
    let request: NotesRequest = try Contract.read("requests", "notes")
    view.show(try XCTUnwrap(request.notes.first))
    view.stand(in: CGRect(x: 12, y: 600, width: 376, height: view.height(in: 376)))
    view.end(NoteSwipe(travelled: CGPoint(x: 9, y: 0), speed: .zero))
    XCTAssertEqual(rust.told, [])
    XCTAssertEqual(view.transform, .identity)
    view.end(NoteSwipe(travelled: CGPoint(x: 90, y: 0), speed: .zero))
    XCTAssertEqual(rust.told, [.dismissNote(id: "7")])
    let action = try XCTUnwrap(view.card.accessibilityCustomActions?.first)
    XCTAssertEqual(action.actionHandler?(action), true)
    XCTAssertEqual(rust.told.count, 2)
  }
}
