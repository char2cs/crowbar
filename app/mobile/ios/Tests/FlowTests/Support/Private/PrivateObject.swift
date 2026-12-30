import Foundation

@MainActor
enum PrivateObject {
  typealias Method<Call> = (call: Call, selector: Selector)

  static func make(
    _ name: String,
    start: (Unmanaged<AnyObject>) throws -> Unmanaged<AnyObject>
  ) throws -> NSObject {
    guard let type = NSClassFromString(name),
      let empty = (type as AnyObject).perform(NSSelectorFromString("alloc")),
      let object = try start(empty).takeRetainedValue() as? NSObject
    else { throw Problem(what: "XCTest has no \(name) any more") }
    return object
  }

  static func method<Call>(
    _ name: String,
    of object: Unmanaged<AnyObject>,
    as call: Call.Type
  ) throws -> Method<Call> {
    try method(name, of: object.takeUnretainedValue(), as: call)
  }

  static func method<Call>(
    _ name: String,
    of object: AnyObject,
    as call: Call.Type
  ) throws -> Method<Call> {
    let selector = NSSelectorFromString(name)
    guard let object = object as? NSObject, object.responds(to: selector),
      let found = object.method(for: selector)
    else { throw Problem(what: "XCTest can't do \(name) any more") }
    return (unsafeBitCast(found, to: call), selector)
  }
}
