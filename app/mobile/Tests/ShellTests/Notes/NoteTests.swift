import XCTest

@testable import Crowbar

final class NoteTests: XCTestCase {
  func testANoteIsReadWithItsTitleBeforeItsText() throws {
    let request: NotesRequest = try Contract.read("requests", "notes")
    let note = try XCTUnwrap(request.notes.first)
    XCTAssertEqual(note.label, "Push failed, The remote has commits this branch lacks.")
    let plain = Note(id: "8", color: nil, title: nil, text: "Copied", area: note.area)
    XCTAssertEqual(plain.label, "Copied")
  }
}
