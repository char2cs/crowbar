import Observation

@MainActor
@Observable
final class Pen {
  @ObservationIgnored private let say: Message.Say
  @ObservationIgnored private var draft: Draft?

  init(say: @escaping Message.Say) {
    self.say = say
  }

  func take(_ draft: Draft) {
    guard draft !== self.draft else { return }
    lift()
    self.draft = draft
  }

  func leave(_ draft: Draft) {
    if draft === self.draft { lift() }
  }

  func strike(
    _ draft: Draft,
    saying message: Message
  ) {
    if draft === self.draft { self.draft = nil }
    say(message)
  }

  func lift() {
    let message = draft?.finish()
    draft = nil
    if let message { say(message) }
  }
}
