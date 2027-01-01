import UIKit
import XCTest

@MainActor
struct TouchEvent {
  private typealias Object = Unmanaged<AnyObject>
  private typealias Named = @convention(c) (Object, Selector, NSString, Int) -> Object
  private typealias Add = @convention(c) (AnyObject, Selector, AnyObject) -> Void
  private typealias Happen =
    @convention(c) (
      AnyObject, Selector, UnsafeMutablePointer<Unmanaged<NSError>?>
    ) -> Bool

  private static let name = "XCSynthesizedEventRecord"
  private static let title = "Crowbar"

  private let paths: [NSObject]
  private let pace: Pace

  init(_ fingers: [Finger]) throws {
    paths = try fingers.map(TouchPath.moving)
    pace = try Pace(of: fingers)
  }

  init(typing text: String) throws {
    paths = [try TouchPath.typing(text)]
    pace = Pace(lasts: 0)
  }

  func happen() throws {
    let record = try PrivateObject.make(Self.name) { empty in
      let begin = "initWithName:interfaceOrientation:"
      let start = try PrivateObject.method(begin, of: empty, as: Named.self)
      let way = XCUIDevice.shared.orientation.interface.rawValue
      return start.call(empty, start.selector, Self.title as NSString, way)
    }
    let add = try PrivateObject.method("addPointerEventPath:", of: record, as: Add.self)
    for path in paths { add.call(record, add.selector, path) }
    let happen = try PrivateObject.method("synthesizeWithError:", of: record, as: Happen.self)
    var failure: Unmanaged<NSError>?
    let began = ProcessInfo.processInfo.systemUptime
    guard happen.call(record, happen.selector, &failure) else {
      throw failure?.takeUnretainedValue() ?? Problem(what: "iOS did not take the touches")
    }
    try pace.check(took: ProcessInfo.processInfo.systemUptime - began)
  }
}
