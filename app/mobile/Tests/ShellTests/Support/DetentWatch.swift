import UIKit
import XCTest

@MainActor
final class DetentWatch {
  private typealias Change = @convention(c) (UISheetPresentationController, Selector) -> Void

  private static let name = #selector(UISheetPresentationController.invalidateDetents)

  private(set) var changes = 0
  private let method: Method
  private let original: IMP

  init(upTo most: Int) throws {
    method = try XCTUnwrap(
      class_getInstanceMethod(UISheetPresentationController.self, Self.name)
    )
    original = method_getImplementation(method)
    let change = unsafeBitCast(original, to: Change.self)
    let counted: @convention(block) (UISheetPresentationController) -> Void = { [weak self] in
      self?.changes += 1
      if (self?.changes ?? 0) <= most { change($0, Self.name) }
    }
    method_setImplementation(method, imp_implementationWithBlock(counted))
  }

  func stop() {
    method_setImplementation(method, original)
  }
}
