import WebKit

final class RecordingHandler: NSObject, WKScriptMessageHandler {
  private let record: (Any) -> Void

  init(record: @escaping (Any) -> Void) {
    self.record = record
  }

  func userContentController(
    _ controller: WKUserContentController,
    didReceive message: WKScriptMessage
  ) {
    record(message.body)
  }
}
