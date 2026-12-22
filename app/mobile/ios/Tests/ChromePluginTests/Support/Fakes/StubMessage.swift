import WebKit

final class StubMessage: WKScriptMessage {
  private let payload: Any
  private let page: WKWebView?

  init(
    body: Any,
    webView: WKWebView? = nil
  ) {
    payload = body
    page = webView
    super.init()
  }

  override var body: Any { payload }
  override var webView: WKWebView? { page }
}
