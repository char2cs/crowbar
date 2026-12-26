use gpui::{AnyElement, IntoElement, Styled};
use layout::Rect;
use protocol::PaneId;

use crate::geometry::pane_frame::PaneFrame;
use crate::host::pane::pane_source::PaneSource;
use crate::layout_view::pane::cell::pane_ground::{placed, within};
use crate::layout_view::swipe::laid_group::LaidGroup;
use crate::layoutview::radius_under;

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct EditorSeat {
    at: Rect,
    window: Option<Rect>,
}

impl EditorSeat {
    pub(crate) fn of(
        held: (&dyn PaneSource, Option<&PaneId>),
        laid: &LaidGroup,
        frame: &PaneFrame,
    ) -> Option<Self> {
        let at = seated(held, (laid.shown.editor?, laid.page_card), frame);
        let seen = (laid.editor_seen()?, laid.shown.card);
        let window = (laid.page_card != laid.shown.card).then(|| seated(held, seen, frame));
        Some(Self { at, window })
    }

    pub(crate) fn content(&self) -> Rect {
        let Some(window) = self.window else {
            return self.at;
        };
        Rect {
            x: self.at.x - window.x,
            y: self.at.y - window.y,
            ..self.at
        }
    }

    pub(crate) fn around(
        &self,
        part: AnyElement,
    ) -> AnyElement {
        let Some(window) = self.window else {
            return part;
        };
        placed(window, "editor-window", part)
            .overflow_hidden()
            .into_any_element()
    }
}

pub(crate) fn seated(
    (source, pane): (&dyn PaneSource, Option<&PaneId>),
    part: (Rect, Option<Rect>),
    frame: &PaneFrame,
) -> Rect {
    if pane.is_some_and(|pane| !source.is_native(pane)) {
        return part.0;
    }
    let held = |rect: Rect| within(rect, frame.hole);
    let card = part.1.map(|card| frame.card_at_home(held(card)));
    radius_under((held(part.0), card), frame).clear_part(part.0)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn content_larger_than_its_window_is_placed_from_the_window_s_corner() {
        let at = Rect {
            x: 14.0,
            y: 50.0,
            width: 900.0,
            height: 600.0,
        };
        let window = Rect { width: 400.0, ..at };
        let seat = EditorSeat {
            at,
            window: Some(window),
        };
        assert_eq!(
            seat.content(),
            Rect {
                x: 0.0,
                y: 0.0,
                ..at
            }
        );
        assert_eq!(
            EditorSeat {
                window: None,
                ..seat
            }
            .content(),
            at
        );
    }
}
