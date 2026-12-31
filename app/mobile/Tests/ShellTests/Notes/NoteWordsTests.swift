import UIKit
import XCTest

@testable import Crowbar

final class NoteWordsTests: XCTestCase {
  @MainActor
  func testALongTextTakesMoreRoomAndStandsUnderItsTitle() throws {
    let request: NotesRequest = try Contract.read("requests", "notes")
    let note = try XCTUnwrap(request.notes.first)
    let words = NoteWords(nil)
    words.show(note)
    XCTAssertGreaterThan(words.height(in: 200), words.height(in: 378))
    words.frame = CGRect(x: 0, y: 0, width: 378, height: words.height(in: 378))
    words.layoutIfNeeded()
    XCTAssertEqual(words.title.frame.minX, 46)
    XCTAssertEqual(words.title.frame.maxY, words.text.frame.minY, accuracy: 0.5)
    XCTAssertEqual(words.mark.frame.midY, words.title.frame.midY, accuracy: 0.5)
    XCTAssertEqual(words.mark.dot.alpha, 1)
    XCTAssertEqual(words.mark.dot.backgroundColor, note.color?.ink)
  }

  @MainActor
  func testANoteWithoutAColorIsStillAtWork() {
    let area = Frame(left: 0, top: 0, width: 378, height: 600)
    let words = NoteWords(nil)
    words.show(Note(id: "8", color: nil, title: nil, text: "Pushing", area: area))
    XCTAssertEqual(words.mark.spinner.alpha, 1)
  }
}
