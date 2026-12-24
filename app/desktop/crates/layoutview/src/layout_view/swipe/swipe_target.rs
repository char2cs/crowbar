use gpui::{Pixels, Point};
use layout::{PaneGroup, Reach, Rect, SwipePart};
use protocol::PaneId;

use crate::geometry::pane_frame::PaneFrame;
use crate::layout_view::LayoutView;
use crate::layout_view::swipe::laid_group::LaidGroup;

#[derive(Debug, Clone, PartialEq)]
pub struct SwipeTarget {
    pub group: PaneId,
    pub part: SwipePart,
    pub pane: Option<PaneId>,
    pub local: (f32, f32),
}

impl LayoutView {
    #[must_use]
    pub fn strip_reach(
        &self,
        group: &PaneId,
    ) -> Reach {
        self.strips.reach(group)
    }

    #[must_use]
    pub fn swipe_target(
        &self,
        at: Point<Pixels>,
    ) -> Option<SwipeTarget> {
        let at = self.local_point(at);
        let leaves = self.tab.as_ref()?.leaves(self.local());
        let (group, frame) = leaves
            .into_iter()
            .map(|(rect, group)| (group, PaneFrame::new(rect, self.local(), self.chrome)))
            .find(|(_, frame)| holds(frame.hole, at))?;
        let geometry = self.geometry_of(group, &frame)?;
        let within = (at.0 - frame.hole.x, at.1 - frame.hole.y);
        let laid = self.laid(group, &geometry);
        let (part, pane, corner) = part_at(group, &laid, within)?;
        let holes = self.holes(self.local());
        let page = holes.iter().find(|hole| Some(&hole.pane) == pane.as_ref());
        let corner = page.map_or((frame.hole.x + corner.x, frame.hole.y + corner.y), |hole| {
            (hole.rect.x, hole.rect.y)
        });
        Some(SwipeTarget {
            group: group.top()?.clone(),
            part,
            pane,
            local: (at.0 - corner.0, at.1 - corner.1),
        })
    }
}

type Part = (SwipePart, Option<PaneId>, Rect);

fn part_at(
    group: &PaneGroup,
    laid: &LaidGroup,
    at: (f32, f32),
) -> Option<Part> {
    let under = |rect: Option<Rect>| rect.filter(|rect| holds(*rect, at));
    if let Some(card) = under(laid.shown.card) {
        let editor = under(laid.shown.editor);
        let content = editor.map(|rect| (SwipePart::Content, group.active_tab().cloned(), rect));
        return Some(content.unwrap_or((SwipePart::TabBar, None, card)));
    }
    under(laid.chat_clip)?;
    Some((SwipePart::Chat, group.chat().cloned(), laid.shown.chat?))
}

fn holds(
    rect: Rect,
    (x, y): (f32, f32),
) -> bool {
    let across = x >= rect.x && x < rect.x + rect.width;
    across && y >= rect.y && y < rect.y + rect.height
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use layout::{Edge, EditorView, IdeStop, SwipePart};

    use super::*;
    use crate::layout_view::swipe::test_support::*;
    use crate::test_support::{FakeSource, pane_id, settings_layout};

    #[test]
    fn a_rect_holds_its_near_edges_and_not_its_far_ones() {
        let rect = Rect {
            x: 10.0,
            y: 20.0,
            width: 5.0,
            height: 5.0,
        };
        let cases = [
            ((10.0, 20.0), true),
            ((14.9, 24.9), true),
            ((15.0, 20.0), false),
            ((10.0, 25.0), false),
            ((9.9, 22.0), false),
        ];
        for (at, inside) in cases {
            assert_eq!(holds(rect, at), inside, "{at:?}");
        }
    }

    #[gpui::test]
    fn a_point_names_the_part_of_the_shell_under_it(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Open);
        let content = stage.content();
        let chat = stage.hole("a").expect("chat").rect;
        let editor = stage.hole("t1").expect("editor").rect;
        let cases = [
            ((chat.x + 10.0, chat.y + 20.0), SwipePart::Chat, Some("a")),
            (
                (editor.x + 10.0, editor.y + 20.0),
                SwipePart::Content,
                Some("t1"),
            ),
            ((editor.x + 10.0, editor.y - 20.0), SwipePart::TabBar, None),
        ];
        for ((x, y), part, pane) in cases {
            let target = stage.target((x, y)).expect("a target");
            assert_eq!((target.part, target.pane), (part, pane.map(pane_id)));
            assert_eq!(target.group, pane_id("a"));
            let rest = stage.rest_of();
            assert_eq!(rest.from, IdeStop::Dock(Edge::Right));
            assert_eq!(
                (rest.area.width, rest.area.height),
                (content.width, content.height)
            );
        }
        let local = stage
            .target((editor.x + 10.0, editor.y + 20.0))
            .expect("it")
            .local;
        assert_eq!(local, (10.0, 20.0), "from the page's own corner");
        assert_eq!(stage.target((content.width + 5.0, 5.0)), None, "outside");
    }

    #[gpui::test]
    fn a_pane_without_a_chat_takes_no_swipe(cx: &mut TestAppContext) {
        let mut stage = staged(cx, settings_layout(), FakeSource::starting_at_first_tab());
        let tab = stage.layout.showing("").cloned();
        assert!(tab.is_some());
        assert_eq!(stage.target((40.0, 200.0)).map(|target| target.part), None);
    }
}
