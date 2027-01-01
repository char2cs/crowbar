use gpui::Hsla;
use sheet::{Frame, Note};
use ui::{StandingToast, Surface, Theme, ToastKind};

use crate::phone::swift::said::look::color;

const WIDEST: f32 = 420.0;
const EDGE: f32 = 12.0;
const GAP: f32 = 10.0;

#[must_use]
pub fn note(
    toast: StandingToast,
    area: Frame,
    theme: &Theme,
) -> Note {
    Note {
        id: toast.id.to_string(),
        color: color_of(toast.kind, theme).map(color),
        title: toast.title.map(|title| title.to_string()),
        text: toast.message.to_string(),
        area,
    }
}

#[must_use]
pub fn area(
    room: Frame,
    below: f32,
) -> Frame {
    let width = (room.width - EDGE * 2.0).min(WIDEST);
    Frame {
        x: room.x + (room.width - width) / 2.0,
        y: room.y + GAP,
        width,
        height: (room.height - below - GAP * 2.0).max(0.0),
    }
}

fn color_of(
    kind: ToastKind,
    theme: &Theme,
) -> Option<Hsla> {
    let palette = theme.palette(Surface::Window);
    match kind {
        ToastKind::Loading => None,
        ToastKind::Success => Some(palette.success()),
        ToastKind::Warning => Some(palette.warning()),
        ToastKind::Error => Some(palette.destructive()),
        _ => Some(palette.info()),
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_note_stands_in_the_middle_and_keeps_clear_of_what_is_above_and_below() {
        let room = |x, width| Frame {
            x,
            y: 112.0,
            width,
            height: 762.0,
        };
        for ((x, width), below, (left, wide, high)) in [
            ((0.0, 402.0), 34.0, (12.0, 378.0, 708.0)),
            ((400.0, 810.0), 100.0, (595.0, 420.0, 642.0)),
            ((0.0, 402.0), 900.0, (12.0, 378.0, 0.0)),
        ] {
            let stands = area(room(x, width), below);
            assert_eq!((stands.x, stands.width, stands.height), (left, wide, high));
            assert_eq!(stands.y, 122.0);
        }
    }

    #[test]
    fn only_a_note_that_is_still_at_work_has_no_color() {
        let theme = Theme::default();
        let colors = [
            ToastKind::Info,
            ToastKind::Success,
            ToastKind::Warning,
            ToastKind::Error,
        ]
        .map(|kind| color_of(kind, &theme));
        assert!(colors.iter().all(Option::is_some), "{colors:?}");
        assert_ne!(colors[1], colors[3]);
        assert_eq!(color_of(ToastKind::Loading, &theme), None);
    }
}
