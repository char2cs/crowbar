import UIKit
import XCTest

@testable import Crowbar

final class AlertRequestTests: XCTestCase {
  @MainActor
  func testAnAlertShowsItsWordsItsFieldAndItsButtons() throws {
    let request: AlertRequest = try Contract.read("requests", "alert")
    let alert = request.controller { _, _ in }
    XCTAssertEqual(alert.title, request.title)
    XCTAssertEqual(alert.message, request.message)
    XCTAssertEqual(alert.textFields?.map(\.text), ["Fix the login"])
    XCTAssertEqual(alert.textFields?.map(\.placeholder), ["A name"])
    XCTAssertEqual(alert.actions.map(\.title), ["Cancel", "Rename"])
    XCTAssertIdentical(alert.preferredAction, alert.actions.last)
  }

  @MainActor
  func testTheWholeNameIsSelectedWhenItsFieldOpens() throws {
    let stage = Stage.lit()
    let request: AlertRequest = try Contract.read("requests", "alert")
    let alert = request.controller { _, _ in }
    let field = try XCTUnwrap(alert.textFields?.first)
    stage.view.addSubview(field)
    XCTAssertTrue(field.becomeFirstResponder())
    let selected = try XCTUnwrap(field.selectedTextRange)
    XCTAssertEqual(field.text(in: selected), "Fix the login")
  }

  @MainActor
  func testTheRoleOfAButtonIsItsStyle() {
    let cases: [(PartRole, UIAlertAction.Style)] = [
      (.plain, .default), (.main, .default), (.cancel, .cancel), (.dangerous, .destructive),
    ]
    for (role, style) in cases {
      let button = ActionButton(id: "one", title: "One", role: role, enabled: false)
      let alert = AlertRequest(id: "a", title: "A", message: nil, field: nil, buttons: [button])
        .controller { _, _ in }
      XCTAssertEqual(alert.actions.map(\.style), [style])
      XCTAssertEqual(alert.actions.map(\.isEnabled), [false])
      XCTAssertNil(alert.textFields?.first)
    }
  }
}
