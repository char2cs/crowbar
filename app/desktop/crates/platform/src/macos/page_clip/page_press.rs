use objc2::{DefinedClass as _, MainThreadMarker};
use objc2_app_kit::{NSApplication, NSEventType};

use crate::macos::page_clip::ClipView;

const PRESSES: [NSEventType; 3] = [
    NSEventType::LeftMouseDown,
    NSEventType::RightMouseDown,
    NSEventType::OtherMouseDown,
];

impl ClipView {
    pub(super) fn report_a_press(&self) {
        let Some(on_press) = &self.ivars().on_press else {
            return;
        };
        let app = NSApplication::sharedApplication(MainThreadMarker::from(self));
        if is_press(app.currentEvent().map(|event| event.r#type())) {
            on_press.press();
        }
    }
}

fn is_press(kind: Option<NSEventType>) -> bool {
    kind.is_some_and(|kind| PRESSES.contains(&kind))
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_a_button_going_down_is_a_press() {
        let cases = [
            (NSEventType::LeftMouseDown, true),
            (NSEventType::RightMouseDown, true),
            (NSEventType::OtherMouseDown, true),
            (NSEventType::LeftMouseUp, false),
            (NSEventType::MouseMoved, false),
            (NSEventType::LeftMouseDragged, false),
            (NSEventType::ScrollWheel, false),
            (NSEventType::KeyDown, false),
        ];
        for (kind, want) in cases {
            assert_eq!(is_press(Some(kind)), want, "{kind:?}");
        }
        assert!(!is_press(None), "no event at all");
    }
}
