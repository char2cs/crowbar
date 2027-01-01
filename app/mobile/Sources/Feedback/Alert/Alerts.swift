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
      self?.open[request.id] = nil
      covers.leave(alert)
      let text = alert.textFields?.first?.text
      say(.pressButton(alert: request.id, button: button.id, text: text))
    }
    open[request.id] = alert
    covers.put(alert) { [weak self] in self?.left(request.id) }
  }

  func close(_ id: String) {
    guard let alert = open.removeValue(forKey: id) else { return }
    covers.close(alert)
  }

  private func left(_ id: String) {
    guard open.removeValue(forKey: id) != nil else { return }
    say(.closed(id: id))
  }
}
