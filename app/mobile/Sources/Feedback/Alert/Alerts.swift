import UIKit

@MainActor
final class Alerts {
  private let covers: Covers
  private let say: Message.Say

  init(
    over covers: Covers,
    say: @escaping Message.Say
  ) {
    self.covers = covers
    self.say = say
  }

  func show(_ request: AlertRequest) {
    let alert = request.controller { [covers, say] alert, button in
      covers.leave(alert)
      let text = alert.textFields?.first?.text
      say(.pressButton(alert: request.id, button: button.id, text: text))
    }
    covers.put(alert) { [say] in say(.closed(id: request.id)) }
  }
}
