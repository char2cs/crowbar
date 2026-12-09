mod ide_geometry;
mod ide_ghost;
mod ide_glide;
mod ide_rest;
mod ide_stage;
pub(crate) mod ide_stages;
pub(crate) mod laid_group;
mod swipe_target;
#[cfg(test)]
mod test_support;

use std::time::Instant;

use gpui::{App, Context};
use layout::{IdeDrawn, PaneGroup, Presentation, Rect, Settled, Tab};
use protocol::PaneId;
use ui::Motion;

use crate::geometry::pane_frame::PaneFrame;
use crate::host::pane_hole::PaneHole;
use crate::layout_view::LayoutView;
use crate::layout_view::swipe::ide_geometry::IdeGeometry;
use crate::layout_view::swipe::laid_group::LaidGroup;
use crate::layoutview::holes_in;

pub use crate::layout_view::swipe::ide_rest::IdeRest;
pub use crate::layout_view::swipe::swipe_target::SwipeTarget;

impl LayoutView {
    pub fn hold_ide(
        &mut self,
        pane: &PaneId,
        drawn: IdeDrawn,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((group, geometry)) = self.ide_of(pane) else {
            return;
        };
        let clock = self.ide_clock(cx);
        if self.ide.hold(&group, (drawn, &geometry), clock) {
            cx.notify();
        }
    }

    pub fn release_ide(
        &mut self,
        pane: &PaneId,
        settled: Settled,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((group, geometry)) = self.ide_of(pane) else {
            return;
        };
        let clock = self.ide_clock(cx);
        let geometry = IdeGeometry {
            stop: settled.form,
            ..geometry
        };
        if self
            .ide
            .release(&group, settled.velocity, (&geometry, clock))
        {
            cx.notify();
        }
    }

    #[must_use]
    pub fn catch_ide(
        &self,
        pane: &PaneId,
    ) -> Option<IdeDrawn> {
        let (group, geometry) = self.ide_of(pane)?;
        Some(self.ide.get(&group)?.drawn(&geometry))
    }

    #[must_use]
    pub fn holes(
        &self,
        content: Rect,
    ) -> Vec<PaneHole> {
        let laying = |group: &PaneGroup, frame: &PaneFrame| self.laid_in(group, frame);
        self.tab.as_ref().map_or_else(Vec::new, |tab| {
            holes_in(tab, (content, self.chrome), (self.source.as_ref(), &laying))
        })
    }

    pub(crate) fn laid(
        &self,
        group: &PaneGroup,
        geometry: &IdeGeometry,
    ) -> LaidGroup {
        let stage = group.top().and_then(|top| Some((top, self.ide.get(top)?)));
        let Some((top, stage)) = stage else {
            return LaidGroup::resting(Presentation::of(group, geometry.area, self.chrome.side));
        };
        let frame = stage.drawn(geometry).frame;
        LaidGroup::moving(group, frame, self.ide.ghost(top))
    }

    pub(crate) fn laid_in(
        &self,
        group: &PaneGroup,
        frame: &PaneFrame,
    ) -> LaidGroup {
        let shown = || Presentation::of(group, frame.local(), self.chrome.side);
        let laid = self.geometry_of(group, frame).map_or_else(
            || LaidGroup::resting(shown()),
            |geometry| self.laid(group, &geometry),
        );
        self.below_title(laid, (group, frame))
    }

    pub(crate) fn geometry_of(
        &self,
        group: &PaneGroup,
        frame: &PaneFrame,
    ) -> Option<IdeGeometry> {
        IdeGeometry::of(group, frame.local(), self.chrome.side)
    }

    pub(crate) fn follow_ide(
        &mut self,
        before: Option<&Tab>,
        cx: &App,
    ) {
        let clock = self.ide_clock(cx);
        let shown = self.ide_groups();
        for (top, geometry) in &shown {
            self.follow_group(before, (top, geometry), clock);
        }
        let kept: Vec<PaneId> = shown.into_iter().map(|(top, _)| top).collect();
        self.ide.retain(&kept);
    }

    fn follow_group(
        &mut self,
        before: Option<&Tab>,
        (top, geometry): (&PaneId, &IdeGeometry),
        clock: (Instant, Motion),
    ) {
        let old = before.and_then(|tab| tab.group_of(top));
        let old = old.filter(|old| old.top() == Some(top));
        let was = old.and_then(|old| old.ide_stop_in(geometry.area, self.chrome.side));
        if let Some(was) = was {
            self.ide.follow(top, (was, geometry), clock);
        }
    }

    pub(crate) fn ide_clock(
        &self,
        cx: &App,
    ) -> (Instant, Motion) {
        (self.clock.now(), Motion::of(cx))
    }

    fn ide_of(
        &self,
        pane: &PaneId,
    ) -> Option<(PaneId, IdeGeometry)> {
        let top = self.tab.as_ref()?.group_of(pane)?.top()?;
        self.ide_groups().into_iter().find(|(held, _)| held == top)
    }

    fn ide_groups(&self) -> Vec<(PaneId, IdeGeometry)> {
        let content = self.local();
        let shown = self.tab.as_ref().filter(|_| content.width > 0.0);
        let leaves = shown.map_or_else(Vec::new, |tab| tab.leaves(content));
        let laid = |(rect, group): (Rect, &PaneGroup)| {
            let frame = PaneFrame::new(rect, content, self.chrome);
            group.top().cloned().zip(self.geometry_of(group, &frame))
        };
        leaves.into_iter().filter_map(laid).collect()
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::TestAppContext;
    use layout::{Edge, EditorView};
    use ui::Motion;

    use crate::layout_view::swipe::test_support::*;

    fn resting_card(cx: &mut TestAppContext) -> f32 {
        stage(cx, EditorView::Open).card()
    }

    #[gpui::test]
    fn opening_slides_the_card_in_from_its_edge(cx: &mut TestAppContext) {
        let rest = resting_card(cx);
        let mut stage = stage(cx, EditorView::Closed);
        assert_eq!(stage.left_of("ide-card"), None, "closed rests bare");
        stage.apply(EditorView::Open);
        let right = f32::from(stage.view.read_with(stage.cx, |v, _| v.bounds.right()));
        let mut last = stage.card();
        assert!(last >= right - 1.0, "from outside the right edge: {last}");
        for _ in 0..4 {
            stage.after(FRAME);
            let next = stage.card();
            assert!(next < last && next > rest, "{next} after {last}");
            last = next;
        }
        stage.rest();
        assert_eq!(stage.card(), rest);
    }

    #[gpui::test]
    fn closing_keeps_drawing_until_the_spring_rests(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Open);
        let rest = stage.card();
        stage.apply(EditorView::Closed);
        assert_eq!(stage.card(), rest, "from where it stood");
        stage.after(FRAME * 4);
        assert!(stage.card() > rest, "on its way out");
        assert!(stage.left_of("pane-part-tab-bar").is_some(), "its tabs");
        assert!(stage.hole("t1").is_some(), "its page stays shown");
        stage.rest();
        assert_eq!(stage.left_of("ide-card"), None);
        assert_eq!(stage.hole("t1"), None);
    }

    #[gpui::test]
    fn reduced_motion_lands_at_once(cx: &mut TestAppContext) {
        let rest = resting_card(cx);
        let mut stage = stage(cx, EditorView::Closed);
        stage.cx.update(|_, cx| cx.set_global(Motion::reduced()));
        stage.apply(EditorView::Open);
        assert_eq!(stage.card(), rest);
        stage.apply(EditorView::Closed);
        assert_eq!(stage.hole("t1"), None);
        assert_eq!(*stage.framed.borrow(), 0, "nothing moved");
    }

    #[gpui::test]
    fn held_frames_move_the_web_holes_with_the_card(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Closed);
        let mut swipe = stage.swipe(Edge::Left, 40.0);
        stage.hold(&swipe);
        stage.apply(EditorView::Open);
        let first = stage.hole("t1").expect("listed from the first frame");
        assert_eq!(first.rect.x, stage.card(), "the page is in the card");
        swipe.advance(200.0, 1.05);
        stage.hold(&swipe);
        let next = stage.hole("t1").expect("a hole");
        assert_eq!(next.rect.x, stage.card());
        assert!(
            (first.rect.x - next.rect.x - 160.0).abs() <= 1.0,
            "{next:?}"
        );
        assert_eq!(next.rect.width, first.rect.width, "no reflow");
        assert!(next.clip.width > first.clip.width, "more of it shows");
        stage.after(Duration::from_secs(1));
        assert_eq!(
            stage.hole("t1"),
            Some(next),
            "nothing runs on its own clock"
        );
    }

    #[gpui::test]
    fn a_frame_is_announced_only_when_a_hole_changed(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Closed);
        let mut swipe = stage.swipe(Edge::Left, 40.0);
        let cases = [(0.0, 1), (0.0, 1), (80.0, 2), (0.0, 2), (-80.0, 3)];
        for (delta, announced) in cases {
            swipe.advance(delta, 1.05);
            stage.hold(&swipe);
            stage.after(FRAME);
            assert_eq!(*stage.framed.borrow(), announced, "after {delta}");
        }
    }

    #[gpui::test]
    fn a_release_glides_from_the_held_frame_and_a_catch_never_jumps(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Closed);
        let mut swipe = stage.swipe(Edge::Left, 40.0);
        swipe.advance(200.0, 1.05);
        stage.hold(&swipe);
        stage.apply(EditorView::Open);
        let held = stage.card();
        stage.release(3.0);
        assert_eq!(stage.card(), held, "the glide starts where the card is");
        stage.after(FRAME * 2);
        let moving = stage.card();
        assert!(moving < held, "{moving}");
        let drawn = stage.caught().expect("a card in flight");
        let again = stage.swipe(Edge::Left, 20.0).catching(drawn);
        stage.hold(&again);
        assert!((stage.card() - moving).abs() <= 1.0, "caught, not moved");
        stage.after(Duration::from_secs(1));
        assert!((stage.card() - moving).abs() <= 1.0, "and held there");
        stage.release(0.0);
        stage.rest();
        assert_eq!(stage.caught(), None, "at rest there is nothing to catch");
    }

    #[gpui::test]
    fn a_card_caught_while_closing_enters_again_from_the_new_edge(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Open);
        stage.apply(EditorView::Closed);
        stage.after(FRAME * 2);
        let closing = stage.card();
        let drawn = stage.caught().expect("a card in flight");
        assert_eq!(drawn.leaving, Some(Edge::Right));
        let swipe = stage.swipe(Edge::Right, 40.0).catching(drawn);
        stage.hold(&swipe);
        assert!(stage.card() < 0.0, "the card comes from the left");
        let ghost = stage.left_of("ide-leaving").expect("the old one");
        assert!((ghost - closing).abs() <= 1.0, "{ghost} from {closing}");
        let chat = stage.hole("a").expect("the chat");
        assert!(chat.clip.x + chat.clip.width <= ghost.ceil(), "{chat:?}");
        stage.after(FRAME * 4);
        assert!(stage.left_of("ide-leaving").expect("still going") > ghost);
        stage.after(FRAME * 12);
        assert_eq!(stage.left_of("ide-leaving"), None, "gone after 180 ms");
    }
}
