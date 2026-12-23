use gpui::{
    Modifiers, MouseDownEvent, MouseMoveEvent, MouseUpEvent, Pixels, PlatformInput, Point,
    ScrollDelta, ScrollEvent, ScrollSource, TouchPhase,
};
use serde::Deserialize;

use crate::system::automation::input::pointer::click_button::ClickButton;

const SINGLE_CLICK: u8 = 1;
const DOUBLE_CLICK: u8 = 2;

#[derive(Debug, Clone, PartialEq, Eq, Deserialize)]
pub(crate) struct Click {
    pub(crate) target: String,
    #[serde(default)]
    pub(crate) button: ClickButton,
    pub(crate) count: Option<u8>,
}

impl Click {
    pub(super) fn presses(&self) -> Option<usize> {
        let count = self.count.unwrap_or(SINGLE_CLICK);
        (SINGLE_CLICK..=DOUBLE_CLICK)
            .contains(&count)
            .then_some(usize::from(count))
    }

    pub(super) fn moved(at: Point<Pixels>) -> PlatformInput {
        PlatformInput::MouseMove(MouseMoveEvent {
            position: at,
            pressed_button: None,
            modifiers: Modifiers::default(),
        })
    }

    pub(super) fn wheel(
        at: Point<Pixels>,
        down: Pixels,
    ) -> PlatformInput {
        PlatformInput::Scroll(ScrollEvent {
            position: at,
            delta: ScrollDelta::Pixels(gpui::point(gpui::px(0.0), down)),
            modifiers: Modifiers::default(),
            touch_phase: TouchPhase::Moved,
            source: ScrollSource::Pointer,
        })
    }

    pub(super) fn down(
        &self,
        at: Point<Pixels>,
        click_count: usize,
    ) -> PlatformInput {
        PlatformInput::MouseDown(MouseDownEvent {
            button: self.button.mouse(),
            position: at,
            modifiers: Modifiers::default(),
            click_count,
            first_mouse: false,
        })
    }

    pub(super) fn up(
        &self,
        at: Point<Pixels>,
        click_count: usize,
    ) -> PlatformInput {
        PlatformInput::MouseUp(MouseUpEvent {
            button: self.button.mouse(),
            position: at,
            modifiers: Modifiers::default(),
            click_count,
        })
    }
}

#[cfg(test)]
mod tests {
    use gpui::{MouseButton, point, px};

    use super::*;

    fn click(
        button: ClickButton,
        count: Option<u8>,
    ) -> Click {
        Click {
            target: "go".into(),
            button,
            count,
        }
    }

    #[test]
    fn a_click_is_once_unless_asked_twice_and_never_more() {
        let cases = [
            (None, Some(1)),
            (Some(1), Some(1)),
            (Some(2), Some(2)),
            (Some(0), None),
            (Some(3), None),
        ];
        for (count, presses) in cases {
            assert_eq!(
                click(ClickButton::Left, count).presses(),
                presses,
                "{count:?}"
            );
        }
    }

    #[test]
    fn the_events_carry_the_button_the_position_and_the_press_number() {
        let at = point(px(3.0), px(4.0));
        let right = click(ClickButton::Right, None);
        let PlatformInput::MouseDown(down) = right.down(at, 2) else {
            panic!("not a press");
        };
        let PlatformInput::MouseUp(up) = right.up(at, 2) else {
            panic!("not a release");
        };
        let PlatformInput::MouseMove(moved) = Click::moved(at) else {
            panic!("not a move");
        };
        assert_eq!(
            (down.button, down.position, down.click_count),
            (MouseButton::Right, at, 2)
        );
        assert_eq!(
            (up.button, up.position, up.click_count),
            (MouseButton::Right, at, 2)
        );
        assert_eq!((moved.position, moved.pressed_button), (at, None));
    }
}
