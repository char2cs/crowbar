import XCTest

@testable import Crowbar

final class SettingsSectionTests: XCTestCase {
  private enum Order {
    case free, fixed
  }

  private struct Move {
    let row: Int
    let gap: Int
    let place: Int?
  }

  func testAMoveTellsTheLastPlaceOfTheRow() {
    let section = section(.free)
    let cases = [
      Move(row: 0, gap: 0, place: nil),
      Move(row: 0, gap: 1, place: nil),
      Move(row: 0, gap: 2, place: 1),
      Move(row: 0, gap: 3, place: 2),
      Move(row: 2, gap: 0, place: 0),
      Move(row: 2, gap: 3, place: nil),
      Move(row: 5, gap: 0, place: nil),
    ]
    for item in cases {
      let row = section.rows.indices.contains(item.row) ? section.rows[item.row].id : ""
      let told = item.place.map { Message.moveRow(section: "all", row: row, place: $0) }
      XCTAssertEqual(section.move([item.row], to: item.gap), told)
    }
  }

  func testARowStepsUpAndDownOnlyWhereItCan() {
    let section = section(.free)
    let cases = [
      Move(row: 0, gap: -1, place: nil),
      Move(row: 0, gap: 1, place: 1),
      Move(row: 1, gap: -1, place: 0),
      Move(row: 1, gap: 1, place: 2),
      Move(row: 2, gap: 1, place: nil),
    ]
    for item in cases {
      let row = section.rows[item.row]
      let told = item.place.map { Message.moveRow(section: "all", row: row.id, place: $0) }
      XCTAssertEqual(section.step(row, by: item.gap), told)
    }
    let fixed = self.section(.fixed)
    XCTAssertNil(fixed.step(fixed.rows[0], by: 1))
  }

  func testThereIsAGripOnlyWhereARowCanGoElsewhere() {
    let one = section(.free, rows: ["a"])
    for (section, hasGrips) in [(section(.free), true), (section(.fixed), false), (one, false)] {
      let page = SettingsPage(id: "p", title: "P", detail: nil, sections: [section], buttons: [])
      XCTAssertEqual(section.hasGrips, hasGrips)
      XCTAssertEqual(page.hasGrips, hasGrips)
    }
  }

  private func section(
    _ order: Order,
    rows names: [String] = ["a", "b", "c"]
  ) -> SettingsSection {
    let rows =
      names
      .map { name in
        SettingsRow(
          id: name,
          title: name,
          detail: nil,
          icon: nil,
          tone: .neutral,
          controls: [],
          menu: []
        )
      }
    return SettingsSection(
      id: "all",
      title: nil,
      detail: nil,
      chooser: nil,
      columns: [],
      rows: rows,
      movable: order == .free,
      loading: false
    )
  }
}
