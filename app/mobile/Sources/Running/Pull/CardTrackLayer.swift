import QuartzCore

final class CardTrackLayer: CALayer {
  static let key = "progress"

  @NSManaged var progress: CGFloat

  override class func needsDisplay(forKey name: String) -> Bool {
    name == key || super.needsDisplay(forKey: name)
  }
}
