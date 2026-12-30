import UIKit
import XCTest

@testable import Crowbar

final class ShellTests: XCTestCase {
  @MainActor
  func testRustIsAskedAboutTheFingersOnTheFirstWindow() throws {
    let host = UIView()
    let window = UIWindow()
    window.rootViewController = UIViewController()
    window.rootViewController?.view = host
    let swipe = Array(#"{"kind":"swipe","begins":true}"#.utf8)
    let answer = UnsafeMutableBufferPointer<UInt8>.allocate(capacity: swipe.count)
    _ = answer.initialize(from: swipe)
    let answered = CrowbarAnswer(bytes: UnsafePointer(answer.baseAddress), length: swipe.count)
    let object = UnsafeMutablePointer<CrowbarAnswer>.allocate(capacity: 1)
    object.initialize(to: answered)
    Shell()
      .start { _, _, done in
        done.initialize(
          to: CrowbarDone(
            object: UnsafeRawPointer(object),
            call: { object, _, _ in object.load(as: CrowbarAnswer.self) }
          )
        )
        NotificationCenter.default.post(
          name: UIWindow.didBecomeKeyNotification,
          object: window
        )
      }
    let pans = try XCTUnwrap(host.gestureRecognizers)
    let fingers = try XCTUnwrap(pans.compactMap { $0.delegate as? Fingers }.first)
    XCTAssertTrue(pans.contains { $0.delegate is Keyboard })
    XCTAssertTrue(fingers.gestureRecognizerShouldBegin(fingers.pan))
  }
}
