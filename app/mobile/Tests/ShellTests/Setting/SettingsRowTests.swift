import XCTest

@testable import Crowbar

final class SettingsRowTests: XCTestCase {
  private struct Case {
    let controls: [SettingsControl]
    let whole: String?
    let label: String?
  }

  func testARowWithAControlOfItsOwnIsPressedOnlyBesideIt() {
    let open = SettingsControl.open(OpenSetting(id: "open", text: nil))
    let readout = SettingsControl.readout(ReadoutSetting(text: "1.0"))
    let toggle = SettingsControl.toggle(
      SwitchSetting(id: "on", label: "On", isOn: true, enabled: true)
    )
    let cases = [
      Case(controls: [readout, open], whole: "open", label: nil),
      Case(controls: [toggle, open], whole: nil, label: "open"),
      Case(controls: [toggle], whole: nil, label: nil),
      Case(controls: [], whole: nil, label: nil),
    ]
    for item in cases {
      let row = SettingsRow(
        id: "one",
        title: "One",
        detail: nil,
        icon: nil,
        tone: .neutral,
        controls: item.controls,
        menu: []
      )
      XCTAssertEqual(row.whole, item.whole)
      XCTAssertEqual(row.label, item.label)
    }
  }
}
