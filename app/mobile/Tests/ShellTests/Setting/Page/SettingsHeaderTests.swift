import SwiftUI
import XCTest

@testable import Crowbar

final class SettingsHeaderTests: XCTestCase {
  @MainActor
  func testTheChooserStandsBesideTheTitleUntilTheTextIsLarge() {
    let computers = ChoiceSetting(
      id: "computer",
      label: "Computer",
      choices: [Choice(id: "studio", title: "Studio", detail: nil, icon: nil)],
      chosen: "studio"
    )
    let cases: [(DynamicTypeSize, Bool)] = [
      (.large, false), (.xxxLarge, false), (.accessibility1, true), (.accessibility5, true),
    ]
    for (size, isUnder) in cases {
      let sized = Sized(textSize: size)
      let title = sized.height(header(nil))
      let whole = sized.height(header(.select(computers)))
      XCTAssertEqual(whole >= title + Metric.tapTarget, isUnder, "\(size) \(title) \(whole)")
    }
  }

  @MainActor
  private func header(_ chooser: SettingsControl?) -> SettingsHeader {
    let section = SettingsSection(
      id: "engine",
      title: "Engine",
      detail: nil,
      chooser: chooser,
      columns: [],
      rows: [],
      movable: false,
      loading: false
    )
    return SettingsHeader(section: section) { _ in }
  }
}
