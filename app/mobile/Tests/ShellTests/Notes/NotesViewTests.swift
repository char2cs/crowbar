import UIKit
import XCTest

@testable import Crowbar

final class NotesViewTests: XCTestCase {
  private static let area = Frame(left: 12, top: 122, width: 376, height: 600)
  private static let column = Frame(left: 400, top: 122, width: 300, height: 600)

  @MainActor
  func testTheNewestStandsLowestAndEachColumnHasItsOwnStack() throws {
    let notes = view()
    notes.follow([note("2"), note("3", in: Self.column), note("1")])
    let places = try ["1", "2", "3"].map { try XCTUnwrap(notes.shown[$0]).frame }
    XCTAssertEqual(places[1].maxY, 722)
    XCTAssertEqual(places[0].maxY, places[1].minY - 8)
    XCTAssertEqual(places[2].origin.x, 400)
    XCTAssertEqual(places[2].maxY, 722)
  }

  @MainActor
  func testANoteThatNoLongerFitsMakesRoomForTheNewest() {
    let notes = view()
    let low = Frame(left: 12, top: 122, width: 376, height: 60)
    notes.follow([note("2", in: low), note("1", in: low)])
    XCTAssertEqual(Set(notes.shown.keys), ["2"])
  }

  @MainActor
  func testAKeptNoteTakesItsNewTextInPlaceAndTouchesBesideGoThrough() throws {
    let notes = view()
    notes.follow([note("1")])
    let first = try XCTUnwrap(notes.shown["1"])
    notes.follow([Note(id: "1", color: nil, title: nil, text: "Pushed", area: Self.area)])
    XCTAssertIdentical(notes.shown["1"], first)
    XCTAssertEqual(first.card.accessibilityLabel, "Pushed")
    XCTAssertNotNil(notes.hitTest(CGPoint(x: 200, y: 710), with: nil))
    XCTAssertNil(notes.hitTest(CGPoint(x: 200, y: 300), with: nil))
    notes.follow([])
    XCTAssertEqual(notes.shown.count, 0)
    XCTAssertNil(notes.hitTest(CGPoint(x: 200, y: 710), with: nil))
  }

  @MainActor
  func testWhatIsLeftToTheTableIsReadFromTheContract() throws {
    let request: NotesRequest = try Contract.read("requests", "notes")
    let cases = [request.notes, []]
    for item in cases {
      let notes = view()
      notes.follow(item)
      XCTAssertEqual(Set(notes.shown.keys), Set(item.map(\.id)))
    }
  }

  @MainActor
  private func view() -> NotesView {
    NotesView(over: Stage.lit().view, strip: nil, say: { _ in })
  }

  private func note(
    _ id: String,
    in area: Frame = NotesViewTests.area
  ) -> Note {
    Note(id: id, color: nil, title: nil, text: "Copied", area: area)
  }
}
