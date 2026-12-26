import WebKit

final class FakeSchemeTask: NSObject, WKURLSchemeTask {
  let request: URLRequest
  private(set) var responses: [URLResponse] = []
  private(set) var failure: Error?

  init(url: URL) {
    request = URLRequest(url: url)
    super.init()
  }

  func didReceive(_ response: URLResponse) {
    responses.append(response)
  }

  func didReceive(_ data: Data) {}

  func didFinish() {}

  func didFailWithError(_ error: Error) {
    failure = error
  }
}
