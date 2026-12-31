import Observation

@MainActor
@Observable
final class SheetModel {
  var content: SheetContent
  let say: Message.Say
  let pen: Pen
  let pick: (AddSource) -> Void
  let close: () -> Void

  init(
    _ content: SheetContent,
    say: @escaping Message.Say,
    pick: @escaping (AddSource) -> Void,
    close: @escaping () -> Void
  ) {
    self.content = content
    self.say = say
    pen = Pen(say: say)
    self.pick = pick
    self.close = close
  }

  func leave(_ page: String) {
    pen.lift()
    say(.leavePage(page: page))
  }
}
