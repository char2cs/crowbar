@MainActor
protocol Hand {
  func follow(_ order: Order) -> Answer
}
