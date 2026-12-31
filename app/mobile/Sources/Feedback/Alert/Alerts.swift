import UIKit

@MainActor
final class Alerts {
  private let covers: Covers
  private let say: Message.Say
  private var open: [String: UIAlertController] = [:]

  init(
    over covers: Covers,
    say: @escaping Message.Say
  ) {
    self.covers = covers
    self.say = say
  }

  func show(_ request: AlertRequest) {
    let alert = request.controller { [weak self, covers, say] alert, button in
      covers.leave(alert)
      self?.open[request.id] = nil
      let text = alert.textFields?.first?.text
      say(.pressButton(alert: request.id, button: button.id, text: text))
    }
    open[request.id] = alert
    covers.put(alert) {}
  }

  func close(_ id: String) {
    guard let alert = open.removeValue(forKey: id) else { return }
    covers.close(alert)
  }
}
