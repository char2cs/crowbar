import Metal
import UIKit
import XCTest

@testable import Crowbar

final class ShellTests: XCTestCase {
  @MainActor
  func testEachCorrectionFindsWhatItReplacesInTheRunningApp() throws {
    let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
    let views = scenes.flatMap(\.windows).compactMap { $0.rootViewController?.view }
    let layers = views.compactMap { $0.layer as? CAMetalLayer }
    let view = try XCTUnwrap(views.first { $0.layer is CAMetalLayer })
    let queue = try XCTUnwrap(MTLCreateSystemDefaultDevice()?.makeCommandQueue())
    let buffer = try XCTUnwrap(queue.makeCommandBuffer())
    let kept: [(AnyClass?, String)] = [
      (NSClassFromString("GPUIIosSceneDelegate"), "crowbarRenderFrame:"),
      (type(of: view), "crowbarGestureRecognizerShouldBegin:"),
      (type(of: buffer), "crowbarPresentDrawable:"),
      (type(of: buffer), "crowbarCommit"),
      (NSClassFromString("GPUITextInputView"), "crowbarKeyboardType"),
    ]
    for (owner, method): (AnyClass?, String) in kept {
      let found: AnyClass = try XCTUnwrap(owner, method)
      XCTAssertNotNil(class_getInstanceMethod(found, Selector(method)), method)
    }
    XCTAssertEqual(layers.map(\.presentsWithTransaction), [true])
  }

  @MainActor
  func testTheOneFieldOfTheWindowAnswersWithTheKeyboardThatWasChosen() throws {
    let scenes = UIApplication.shared.connectedScenes.compactMap { $0 as? UIWindowScene }
    let views = scenes.flatMap(\.windows).compactMap { $0.rootViewController?.view }
    let fields = views.flatMap(\.subviews).filter { $0.conforms(to: UITextInput.self) }
    let field = try XCTUnwrap(fields.first)
    let traits = try XCTUnwrap(field as? any UITextInputTraits)
    XCTAssertEqual(fields.count, 1)
    let before = field.tag
    defer { field.tag = before }
    let cases: [UIKeyboardType] = [.default, .URL, .asciiCapableNumberPad, .default]
    for kind in cases {
      field.tag = kind.rawValue
      XCTAssertEqual(traits.keyboardType, kind)
      XCTAssertEqual(traits.autocapitalizationType, UITextAutocapitalizationType.none)
      XCTAssertEqual(traits.autocorrectionType, .no)
    }
  }

  @MainActor
  func testRustIsAnsweredFromTheFirstWindowOnAndNothingItAskedBeforeIsLost() throws {
    let stage = Stage.lit()
    let swipe = Array(#"{"kind":"swipe","begins":true}"#.utf8)
    let answer = UnsafeMutableBufferPointer<UInt8>.allocate(capacity: swipe.count)
    _ = answer.initialize(from: swipe)
    let answered = CrowbarAnswer(bytes: UnsafePointer(answer.baseAddress), length: swipe.count)
    let object = UnsafeMutablePointer<CrowbarAnswer>.allocate(capacity: 1)
    object.initialize(to: answered)
    let early = Array(try Contract.example("requests", "newThread"))
    Shell()
      .start { swift, show, done in
        done.initialize(
          to: CrowbarDone(
            object: UnsafeRawPointer(object),
            ask: { object, _, _ in object.load(as: CrowbarAnswer.self) },
            tell: { _, _, _ in }
          )
        )
        early.withUnsafeBufferPointer { show(swift, $0.baseAddress, $0.count) }
        NotificationCenter.default.post(
          name: UIWindow.didBecomeKeyNotification,
          object: stage.window
        )
      }
    let pans = try XCTUnwrap(stage.view.gestureRecognizers)
    let fingers = try XCTUnwrap(pans.compactMap { $0.delegate as? Fingers }.first)
    let button = stage.view.subviews.first { $0.accessibilityIdentifier == "new-thread" }
    XCTAssertTrue(pans.contains { $0.delegate is Keyboard })
    XCTAssertTrue(fingers.gestureRecognizerShouldBegin(fingers.pan))
    XCTAssertEqual(button?.isHidden, false)
  }
}
