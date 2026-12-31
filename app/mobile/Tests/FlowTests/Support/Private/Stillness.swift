import Foundation
import ObjectiveC

@MainActor
enum Stillness {
  private typealias Skip = @convention(block) (AnyObject) -> Bool

  private static let name = "XCUIApplicationProcess"
  private static let waits = [
    "waitForQuiescenceIncludingAnimationsIdle:",
    "waitForQuiescenceIncludingAnimationsIdle:isPreEvent:",
    "waitForQuiescenceIncludingAnimationsIdle:usingActivity:isPreEvent:",
  ]

  static func stopWaitingForIt() throws {
    let process: AnyClass? = NSClassFromString(name)
    let found = waits.compactMap { class_getInstanceMethod(process, NSSelectorFromString($0)) }
    guard !found.isEmpty else {
      throw Problem(what: "XCTest waits for a still app in a way that can't be switched off")
    }
    let skip: Skip = { _ in true }
    for wait in found { method_setImplementation(wait, imp_implementationWithBlock(skip)) }
  }
}
