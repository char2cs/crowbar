import XCTest

@testable import tauri_plugin_crowbar_chrome

final class DialogsTests: XCTestCase {
  func testDialogOptions() throws {
    let prompt = try decode(
      Dialogs.PromptOptions.self,
      #"{"title":"t","value":"v","placeholder":"p","confirmLabel":"OK"}"#
    )
    XCTAssertNil(prompt.message)
    XCTAssertThrowsError(try decode(Dialogs.ConfirmOptions.self, #"{"title":"t"}"#))
  }

  func testPromptFieldTypesLiterally() throws {
    let root = UIViewController()
    let window = UIWindow(frame: OverlaysRig.screen)
    window.rootViewController = root
    window.makeKeyAndVisible()
    defer { window.isHidden = true }
    let options = try decode(
      Dialogs.PromptOptions.self,
      #"{"title":"t","value":"v","placeholder":"p","confirmLabel":"OK"}"#
    )

    Dialogs.prompt(options, over: root) { _ in }

    let alert = try XCTUnwrap(root.presentedViewController as? UIAlertController)
    let field = try XCTUnwrap(alert.textFields?.first)
    XCTAssertEqual(field.autocapitalizationType, .none)
    XCTAssertEqual(field.autocorrectionType, .no)
    XCTAssertEqual(field.spellCheckingType, .no)
  }
}
