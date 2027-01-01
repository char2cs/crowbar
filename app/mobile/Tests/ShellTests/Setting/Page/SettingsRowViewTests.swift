import SwiftUI
import XCTest

@testable import Crowbar

final class SettingsRowViewTests: XCTestCase {
  private struct Case {
    let controls: [SettingsControl]
    let columns: [String]
    let rows: ClosedRange<CGFloat>
  }

  private static let one: ClosedRange<CGFloat> = 0.99...1.01
  private static let more: ClosedRange<CGFloat> = 1.5...10

  @MainActor
  func testOnlyWhatNeedsRoomStandsUnderTheWordsOfAPhoneWithTheLargestText() {
    let mark = SettingsControl.mark(MarkSetting(label: "Current", isOn: true))
    let open = SettingsControl.open(OpenSetting(id: "open", text: nil))
    let told = SettingsControl.open(OpenSetting(id: "open", text: "4 hosts"))
    let toggle = SettingsControl.toggle(
      SwitchSetting(id: "on", label: "On", isOn: true, enabled: true)
    )
    let cases = [
      Case(controls: [open], columns: [], rows: Self.one),
      Case(controls: [mark, open], columns: [], rows: Self.one),
      Case(controls: [told], columns: [], rows: Self.more),
      Case(controls: [toggle, toggle], columns: ["Tools", "Enabled"], rows: Self.more),
    ]
    let sized = Sized(textSize: .accessibility5)
    let bare = sized.height(row([], columns: []))
    for item in cases {
      let height = sized.height(row(item.controls, columns: item.columns))
      XCTAssertTrue(item.rows.contains(height / bare), "\(item.controls) \(height) \(bare)")
    }
  }

  @MainActor
  private func row(
    _ controls: [SettingsControl],
    columns: [String]
  ) -> SettingsRowView {
    let row = SettingsRow(
      id: "one",
      title: "One",
      detail: nil,
      icon: nil,
      tone: .neutral,
      controls: controls,
      menu: []
    )
    return SettingsRowView(row: row, columns: columns) { _ in }
  }
}
