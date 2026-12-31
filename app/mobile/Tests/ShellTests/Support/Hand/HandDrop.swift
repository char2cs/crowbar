import UIKit

@MainActor
final class HandDrop: NSObject, UIDropSession {
  let items: [UIDragItem] = []
  let allowsMoveOperation = true
  let isRestrictedToDraggingApplication = true
  let localDragSession: (any UIDragSession)? = nil
  let progress = Progress()
  var progressIndicatorStyle = UIDropSessionProgressIndicatorStyle.default
  private let place: CGPoint

  init(at place: CGPoint) {
    self.place = place
  }

  func location(in view: UIView) -> CGPoint { place }

  func hasItemsConforming(toTypeIdentifiers types: [String]) -> Bool { false }

  func canLoadObjects(ofClass type: any NSItemProviderReading.Type) -> Bool { false }

  func loadObjects(
    ofClass type: any NSItemProviderReading.Type,
    completion: @escaping ([any NSItemProviderReading]) -> Void
  ) -> Progress { progress }
}
