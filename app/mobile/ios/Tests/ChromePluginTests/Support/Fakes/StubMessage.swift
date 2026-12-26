import WebKit

final class StubMessage: WKScriptMessage {
  private let payload: Any
  private let page: WKWebView?
  private let place: StubFrame.Place

  init(
    body: Any,
    webView: WKWebView? = nil,
    place: StubFrame.Place = .top
  ) {
    payload = body
    page = webView
    self.place = place
    super.init()
  }

  override var body: Any { payload }
  override var webView: WKWebView? { page }
  override var frameInfo: WKFrameInfo { place == .top ? StubFrame.top : StubFrame.nested }
}
