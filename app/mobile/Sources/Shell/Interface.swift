import UIKit

@MainActor
final class Interface {
  let camera: Camera
  let rows: RowHold
  let sheets: Sheets
  let picks: Picks
  let menu: AnchorMenu
  let running: RunningCard
  let capsule: CapsuleView
  let notes: NotesView
  let header: HeaderView
  let driver: DriverView
  let keyboard: Keyboard
  let shortcuts: Shortcuts
  let alerts: Alerts
  let sharing: Sharing
  let ticks = Ticks()
  let announcer = Announcer()
  private let covers: Covers
  private let look = Look()
  private let pictures = RowPictures()
  private let symbols = SymbolShelf(.main)
  private let watchers: [AnyObject]
  private weak var window: UIWindow?

  init(
    in window: UIWindow,
    host: UIViewController,
    camera source: CameraSource,
    wire: Wire
  ) {
    let view: UIView = host.view
    let say = wire.say
    self.window = window
    covers = Self.covers(over: host, say: say)
    camera = Camera(in: view, source: source, say: say)
    picks = Picks(over: covers, say: say)
    let art = SheetArt(look: look, symbols: symbols)
    let felt = SheetTap.felt(ticks.play, then: say)
    sheets = Sheets(over: covers, art: art, picks: picks, say: felt)
    menu = AnchorMenu(in: view, symbols: symbols, say: say)
    running = RunningCard(over: view, symbols: symbols, say: say)
    header = HeaderView(over: view, symbols: symbols, say: say)
    running.order = CardOrder(header: header)
    let strip = DotStrip(in: .main)
    capsule = CapsuleView(over: view, strip: strip)
    notes = NotesView(over: view, strip: strip, say: say)
    driver = DriverView(over: view, wire: wire, header: header)
    view.keyboardLayoutGuide.usesBottomSafeArea = false
    keyboard = Keyboard(under: view, from: view.keyboardLayoutGuide, say: say)
    shortcuts = Shortcuts(on: host, say: say)
    alerts = Alerts(over: covers, say: say)
    sharing = Sharing(over: covers, in: view)
    rows = RowHold(in: view, symbols: symbols, pictures: pictures, wire: wire)
    rows.watch(running.list)
    let fingers = Fingers(on: host, answers: Answers(ask: wire.ask), tell: say)
    watchers = [
      fingers,
      RowCarry(in: view, pictures: pictures, fingers: fingers, wire: wire),
      SurroundingsView(in: view, say: say),
      Presence(say: say),
    ]
  }

  private static func covers(
    over host: UIViewController,
    say: @escaping Message.Say
  ) -> Covers {
    let covers = Covers(over: host)
    let statusBar = StatusBar(over: host.view, say: say)
    covers.uncovered = { statusBar.scrollsToTop = $0 }
    return covers
  }

  func follow(_ request: LookRequest) {
    guard let window else { return }
    look.follow(request, on: window)
    running.follow(request.colors)
    keyboard.follow(request.colors.onAccent.ink)
    for glass: UIView in [capsule, notes, header] { glass.tintColor = request.colors.text.ink }
  }

  func close(_ id: String) {
    sheets.close(id)
    alerts.close(id)
    menu.close(id)
  }

  func clear() {
    covers.clear()
    menu.clear()
    rows.clear()
  }

  func openIosSettings() {
    guard let place = URL(string: UIApplication.openSettingsURLString) else { return }
    UIApplication.shared.open(place)
  }
}
