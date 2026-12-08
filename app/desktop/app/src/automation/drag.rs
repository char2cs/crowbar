use gpui::{
    Modifiers, MouseButton, MouseDownEvent, MouseMoveEvent, MouseUpEvent, Pixels, PlatformInput,
    Point,
};
use serde::Deserialize;

const HALF: f32 = 0.5;

#[derive(Debug, Clone, PartialEq, Eq, Deserialize)]
pub(crate) struct Drag {
    pub(crate) from: String,
    pub(crate) to: String,
}

impl Drag {
    pub(crate) fn halfway(
        from: Point<Pixels>,
        to: Point<Pixels>,
    ) -> Point<Pixels> {
        from + (to - from) * HALF
    }

    pub(crate) fn hover(at: Point<Pixels>) -> PlatformInput {
        PlatformInput::MouseMove(MouseMoveEvent {
            position: at,
            pressed_button: None,
            modifiers: Modifiers::default(),
        })
    }

    pub(crate) fn press(at: Point<Pixels>) -> PlatformInput {
        PlatformInput::MouseDown(MouseDownEvent {
            button: MouseButton::Left,
            position: at,
            modifiers: Modifiers::default(),
            click_count: 1,
            first_mouse: false,
        })
    }

    pub(crate) fn pull(at: Point<Pixels>) -> PlatformInput {
        PlatformInput::MouseMove(MouseMoveEvent {
            position: at,
            pressed_button: Some(MouseButton::Left),
            modifiers: Modifiers::default(),
        })
    }

    pub(crate) fn release(at: Point<Pixels>) -> PlatformInput {
        PlatformInput::MouseUp(MouseUpEvent {
            button: MouseButton::Left,
            position: at,
            modifiers: Modifiers::default(),
            click_count: 1,
        })
    }
}

#[cfg(test)]
mod tests {
    use gpui::{point, px};

    use super::*;

    #[test]
    fn a_drag_names_its_two_ends() {
        let parsed: Drag = serde_json::from_str(r#"{"from":"a","to":"b"}"#).unwrap();
        assert_eq!(
            parsed,
            Drag {
                from: "a".into(),
                to: "b".into()
            }
        );
        assert!(serde_json::from_str::<Drag>(r#"{"from":"a"}"#).is_err());
    }

    #[test]
    fn the_halfway_point_lies_between_the_ends() {
        let halfway = Drag::halfway(point(px(0.0), px(10.0)), point(px(20.0), px(30.0)));
        assert_eq!(halfway, point(px(10.0), px(20.0)));
    }

    #[test]
    fn the_events_hold_the_primary_button_only_while_pulling() {
        let at = point(px(3.0), px(4.0));
        let cases = [
            (Drag::hover(at), "move", None),
            (Drag::pull(at), "move", Some(MouseButton::Left)),
            (Drag::press(at), "down", Some(MouseButton::Left)),
            (Drag::release(at), "up", Some(MouseButton::Left)),
        ];
        for (event, kind, button) in cases {
            let seen = match event {
                PlatformInput::MouseMove(moved) => ("move", moved.pressed_button),
                PlatformInput::MouseDown(down) => ("down", Some(down.button)),
                PlatformInput::MouseUp(up) => ("up", Some(up.button)),
                _ => ("other", None),
            };
            assert_eq!(seen, (kind, button), "{kind}");
        }
    }
}
