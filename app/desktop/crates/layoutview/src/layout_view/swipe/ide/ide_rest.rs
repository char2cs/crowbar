use layout::{IdeStop, Rect};
use protocol::PaneId;

use crate::layout_view::LayoutView;

#[derive(Debug, Clone, Copy, PartialEq)]
pub struct IdeRest {
    pub from: IdeStop,
    pub area: Rect,
    pub share: f32,
    pub filled: bool,
}

impl LayoutView {
    #[must_use]
    pub fn ide_rest(
        &self,
        pane: &PaneId,
    ) -> Option<IdeRest> {
        let (_, geometry) = self.ide_of(pane)?;
        let group = self.tab.as_ref()?.group_of(pane)?;
        Some(IdeRest {
            from: geometry.stop,
            area: geometry.area,
            share: geometry.share,
            filled: group.fills(),
        })
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use layout::Edge;

    use super::*;
    use crate::test_support::{FakeSource, layout_of, open_tab, open_with, pane_id};

    #[gpui::test]
    fn a_swipe_starts_from_where_the_shell_rests_now(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[]);
        open_tab(&mut layout, "t1");
        let harness = open_with(cx, &layout, FakeSource::starting_at_first_tab());
        let (view, cx) = (harness.view, harness.cx);
        let rest = |name: &str, cx: &gpui::VisualTestContext| {
            view.read_with(cx, |view, _| view.ide_rest(&pane_id(name)))
        };
        let open = rest("t1", cx).expect("a chat's group");
        assert_eq!(open.from, IdeStop::Dock(Edge::Right));
        assert_eq!(open, rest("a", cx).expect("by any pane of it"));
        assert!(open.area.width > 0.0 && open.share > 0.0, "{open:?}");
        assert_eq!(rest("nobody", cx), None);
    }
}
