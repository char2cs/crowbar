mod mode;
mod pressed;

pub(crate) use mode::Mode;
pub(crate) use pressed::pressed;

use gpui::Keystroke;
use settings::RailMove;

use crate::interaction::Intent;

pub(crate) fn route(
    keystroke: &Keystroke,
    mode: Mode,
) -> Option<Intent> {
    if mode != Mode::Rail {
        return None;
    }
    let movement = match keystroke.key.as_str() {
        "down" | "right" => RailMove::Next,
        "up" | "left" => RailMove::Previous,
        "home" => RailMove::First,
        "end" => RailMove::Last,
        _ => return None,
    };
    Some(Intent::Move(movement))
}

#[cfg(test)]
mod tests {
    use super::*;

    fn routed(
        keystroke: &'static str,
        mode: Mode,
    ) -> Option<Intent> {
        route(&Keystroke::parse(keystroke).unwrap(), mode)
    }

    #[test]
    fn arrows_move_the_rail_only_while_it_has_focus() {
        const CASES: &[(&str, RailMove)] = &[
            ("down", RailMove::Next),
            ("right", RailMove::Next),
            ("up", RailMove::Previous),
            ("left", RailMove::Previous),
            ("home", RailMove::First),
            ("end", RailMove::Last),
        ];
        for &(key, expected) in CASES {
            assert!(
                matches!(routed(key, Mode::Rail), Some(Intent::Move(m)) if m == expected),
                "{key}"
            );
            assert!(routed(key, Mode::Page).is_none(), "{key}");
        }
        assert!(routed("a", Mode::Rail).is_none());
        assert!(routed("escape", Mode::Rail).is_none());
    }
}
