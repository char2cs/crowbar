struct CoverPlan {
  enum Step: Equatable {
    case rest
    case present(Int)
    case dismiss(Int)
  }

  private struct Move {
    let turn: Int
    let cover: Int?
  }

  private(set) var shown: [Int] = []
  private(set) var turn = 0
  private(set) var wanted: [Int] = []
  private var moving: Move?
  private var count = 0

  var isDue: Bool { moving == nil && wanted != shown }

  mutating func add() -> Int {
    count += 1
    wanted.append(count)
    return count
  }

  mutating func remove(_ cover: Int) {
    wanted.removeAll { $0 == cover }
  }

  mutating func left(_ cover: Int) {
    remove(cover)
    if moving?.cover == cover { moving = nil }
    guard let place = shown.firstIndex(of: cover) else { return }
    shown.removeSubrange(place...)
  }

  @discardableResult
  mutating func hold(_ cover: Int?) -> Int {
    turn += 1
    moving = Move(turn: turn, cover: cover)
    return turn
  }

  mutating func settle(_ turn: Int) {
    if isMoving(turn) { moving = nil }
  }

  mutating func next() -> Step {
    guard isDue else { return .rest }
    let kept = zip(wanted, shown).prefix { $0 == $1 }.count
    guard kept == shown.count else {
      let cover = shown[kept]
      shown.removeSubrange(kept...)
      hold(cover)
      return .dismiss(cover)
    }
    let cover = wanted[kept]
    shown.append(cover)
    hold(cover)
    return .present(cover)
  }

  func isMoving(_ turn: Int) -> Bool { moving?.turn == turn }

  func wants(_ cover: Int) -> Bool { wanted.contains(cover) }

  func knows(_ cover: Int) -> Bool { wants(cover) || shown.contains(cover) }
}
