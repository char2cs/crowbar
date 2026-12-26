use layout::{IdeFrame, IdeStop, PaneGroup, Rect, SidebarSide};

#[derive(Debug, Clone, Copy, PartialEq)]
pub(crate) struct IdeGeometry {
    pub(crate) area: Rect,
    pub(crate) share: f32,
    pub(crate) edge: layout::Edge,
    pub(crate) stop: IdeStop,
}

impl IdeGeometry {
    pub(crate) fn of(
        group: &PaneGroup,
        area: Rect,
        side: SidebarSide,
    ) -> Option<Self> {
        Some(Self {
            area,
            share: group.chat_share(),
            edge: group.ide_edge_in(area, side),
            stop: group.ide_stop_in(area, side)?,
        })
    }

    pub(crate) fn frame(
        &self,
        stop: IdeStop,
    ) -> IdeFrame {
        let context = stop.edge().unwrap_or(self.edge);
        IdeFrame::of(stop, context, self.area, self.share)
    }
}

#[cfg(test)]
mod tests {
    use std::collections::BTreeSet;

    use gpui::{TestAppContext, px};
    use layout::{Edge, EditorView, IdeStop};

    use crate::layout_view::swipe::test_support::*;
    use crate::test_support::{FakeSource, pane_id};
    use layout::Command;

    use super::*;
    use crate::test_support::{layout_of, open_tab};

    #[test]
    fn a_stop_s_frame_comes_from_its_own_edge_and_a_full_one_from_the_pane_s() {
        let mut layout = layout_of("a", &[]);
        open_tab(&mut layout, "t1");
        let (pane, view) = (pane_id("a"), EditorView::Open);
        layout
            .apply(Command::PlaceIde {
                pane,
                view,
                edge: Edge::Left,
            })
            .expect("placed");
        let group = layout
            .showing("")
            .and_then(|tab| tab.group_of(&pane_id("a")));
        let area = Rect {
            x: 0.0,
            y: 0.0,
            width: 1000.0,
            height: 700.0,
        };
        let geometry = IdeGeometry::of(group.expect("a group"), area, SidebarSide::Left);
        let geometry = geometry.expect("a chat");
        assert_eq!(geometry.stop, IdeStop::Dock(Edge::Left));
        let cases = [
            (IdeStop::Closed(Edge::Top), Edge::Top),
            (IdeStop::Full, Edge::Left),
        ];
        for (stop, context) in cases {
            let expected = IdeFrame::of(stop, context, area, geometry.share);
            assert_eq!(geometry.frame(stop), expected, "{stop:?}");
        }
    }

    fn sizes_while_moving(
        stage: &mut Stage<'_>,
        view: EditorView,
        name: &str,
    ) -> BTreeSet<(u32, u32)> {
        stage.apply(view);
        let mut sizes = BTreeSet::new();
        for _ in 0..8 {
            let hole = stage.hole(name).expect("a hole");
            sizes.insert((hole.rect.width.to_bits(), hole.rect.height.to_bits()));
            stage.after(FRAME);
        }
        stage.rest();
        sizes
    }

    #[gpui::test]
    fn a_glide_never_resizes_what_keeps_its_size(cx: &mut TestAppContext) {
        let cases = [
            ("a sliding page", EditorView::Closed, EditorView::Open, "t1"),
            ("a covered chat", EditorView::Open, EditorView::Cover, "a"),
            ("a leaving page", EditorView::Open, EditorView::Closed, "t1"),
            (
                "a spreading page",
                EditorView::Open,
                EditorView::Cover,
                "t1",
            ),
            (
                "an unspreading page",
                EditorView::Cover,
                EditorView::Open,
                "t1",
            ),
        ];
        for (name, from, to, pane) in cases {
            let mut stage = stage(cx, from);
            let sizes = sizes_while_moving(&mut stage, to, pane);
            assert_eq!(sizes.len(), 1, "{name}: {sizes:?}");
        }
    }

    #[gpui::test]
    fn a_native_view_in_a_sliding_card_is_laid_out_at_one_size(cx: &mut TestAppContext) {
        let source = FakeSource::starting_at_first_tab().native(pane_id("t1"));
        let mut stage = staged(cx, with_ide(EditorView::Closed), source);
        stage.apply(EditorView::Open);
        let mut sizes = Vec::new();
        for _ in 0..FRAMES_TO_REST {
            let at = stage.cx.debug_bounds("pane-part-t1").expect("an editor");
            sizes.push(at.size);
            stage.after(FRAME);
        }
        sizes.dedup();
        assert_eq!(sizes.len(), 1, "{sizes:?}");
    }

    fn sides(rect: Rect) -> [f32; 4] {
        [rect.x, rect.y, rect.width, rect.height]
    }

    fn apart(
        a: Rect,
        b: Rect,
    ) -> f32 {
        let gaps = sides(a).into_iter().zip(sides(b));
        gaps.map(|(a, b)| (a - b).abs()).fold(0.0, f32::max)
    }

    fn chat_room(stage: &mut Stage<'_>) -> Rect {
        let chat = stage.hole("a").expect("a chat");
        assert!(
            apart(chat.rect, chat.clip) <= 0.5,
            "all of it shows: {chat:?}"
        );
        let drawn = stage.left_of("pane-part-a").expect("drawn");
        assert!((drawn - chat.rect.x).abs() <= 1.5, "{drawn}: {chat:?}");
        chat.rect
    }

    fn rooms_to_rest(stage: &mut Stage<'_>) -> Vec<Rect> {
        (0..FRAMES_TO_REST)
            .map(|_| {
                stage.after(FRAME);
                chat_room(stage)
            })
            .collect()
    }

    fn assert_resizes_into_place(
        rooms: &[Rect],
        case: &str,
    ) {
        let seen: BTreeSet<[u32; 4]> = rooms
            .iter()
            .map(|room| sides(*room).map(f32::to_bits))
            .collect();
        assert!(seen.len() > 4, "{case}: every frame its own: {seen:?}");
        let jumps = rooms.windows(2).rev().take(FRAMES_TO_REST / 4);
        for pair in jumps {
            assert!(apart(pair[0], pair[1]) <= 1.5, "{case}: {pair:?}");
        }
    }

    fn place_ide(
        stage: &mut Stage<'_>,
        (edge, view): (Edge, EditorView),
    ) {
        let place = Command::PlaceIde {
            pane: pane_id("a"),
            edge,
            view,
        };
        stage.layout.apply(place).expect("placed");
        stage.show();
    }

    #[gpui::test]
    fn a_gliding_chat_page_is_its_room_in_every_frame_at_every_dock(cx: &mut TestAppContext) {
        use EditorView::{Closed, Open};
        let edges = [Edge::Left, Edge::Right, Edge::Top, Edge::Bottom];
        let cases = edges.map(|edge| [(edge, Closed, Open), (edge, Open, Closed)]);
        for (edge, from, to) in cases.concat() {
            let mut stage = stage(cx, Closed);
            stage.cx.simulate_resize(gpui::size(px(1600.0), px(1400.0)));
            place_ide(&mut stage, (edge, from));
            stage.rest();
            place_ide(&mut stage, (edge, to));
            let rooms = rooms_to_rest(&mut stage);
            assert_resizes_into_place(&rooms, &format!("{edge:?} {to:?}"));
        }
    }

    #[gpui::test]
    fn a_held_and_a_caught_chat_page_are_their_room_too(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Closed);
        let mut swipe = stage.swipe(Edge::Left, 40.0);
        stage.hold(&swipe);
        stage.apply(EditorView::Open);
        let mut widths = BTreeSet::new();
        for _ in 0..6 {
            swipe.advance(20.0, 1.05);
            stage.hold(&swipe);
            widths.insert(chat_room(&mut stage).width.to_bits());
        }
        assert_eq!(widths.len(), 6, "under the fingers");
        stage.release(3.0);
        stage.after(FRAME * 2);
        let moving = chat_room(&mut stage);
        let drawn = stage.caught().expect("a card in flight");
        let again = stage.swipe(Edge::Left, 20.0).catching(drawn);
        stage.hold(&again);
        assert!(apart(chat_room(&mut stage), moving) <= 1.5, "no jump");
        stage.release(0.0);
        let rooms = rooms_to_rest(&mut stage);
        assert_resizes_into_place(&rooms, "released again");
    }

    #[gpui::test]
    fn a_ringed_chat_page_resizes_into_place(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[("b", "a", Edge::Bottom)]);
        let open = Command::OpenPaneInGroup {
            instance: crate::test_support::editor("t1"),
            onto: pane_id("a"),
            index: None,
        };
        layout.apply(open).expect("a tab");
        set_view(&mut layout, EditorView::Closed);
        let mut stage = staged(cx, layout, FakeSource::starting_at_first_tab());
        stage.apply(EditorView::Open);
        let rooms = rooms_to_rest(&mut stage);
        assert_resizes_into_place(&rooms, "in a split");
    }

    #[gpui::test]
    fn a_pane_beside_the_moving_one_keeps_its_hole(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[("b", "a", Edge::Right)]);
        let open = Command::OpenPaneInGroup {
            instance: crate::test_support::editor("t1"),
            onto: pane_id("a"),
            index: None,
        };
        layout.apply(open).expect("a tab");
        set_view(&mut layout, EditorView::Closed);
        let mut stage = staged(cx, layout, FakeSource::starting_at_first_tab());
        let beside = stage.hole("b").expect("the other pane");
        stage.apply(EditorView::Cover);
        for _ in 0..8 {
            assert_eq!(stage.hole("b").as_ref(), Some(&beside));
            stage.after(FRAME);
        }
    }

    fn drawn_size(
        stage: &mut Stage<'_>,
        part: &'static str,
    ) -> (u32, u32) {
        let size = stage.cx.debug_bounds(part).expect(part).size;
        (
            f32::from(size.width).to_bits(),
            f32::from(size.height).to_bits(),
        )
    }

    fn drawn_sizes(
        stage: &mut Stage<'_>,
        part: &'static str,
    ) -> BTreeSet<(u32, u32)> {
        let frame = |_| {
            let size = drawn_size(stage, part);
            stage.after(FRAME);
            size
        };
        (0..8).map(frame).collect()
    }

    #[gpui::test]
    fn a_native_tab_is_laid_out_once_while_the_card_spreads_and_comes_back(
        cx: &mut TestAppContext
    ) {
        let source = FakeSource::starting_at_first_tab().native(pane_id("t1"));
        let mut stage = staged(cx, with_ide(EditorView::Open), source);
        let docked = drawn_size(&mut stage, "pane-part-t1");
        for view in [EditorView::Cover, EditorView::Open] {
            stage.apply(view);
            let moving = drawn_sizes(&mut stage, "pane-part-t1");
            assert_eq!(moving.len(), 1, "{view:?}: {moving:?}");
            stage.rest();
        }
        assert_eq!(drawn_size(&mut stage, "pane-part-t1"), docked);
    }

    #[gpui::test]
    fn a_held_drag_lays_the_page_out_once(cx: &mut TestAppContext) {
        let mut stage = stage(cx, EditorView::Closed);
        let mut swipe = stage.swipe(Edge::Left, 40.0);
        stage.hold(&swipe);
        stage.apply(EditorView::Open);
        let mut sizes = BTreeSet::new();
        for _ in 0..10 {
            swipe.advance(20.0, 1.05);
            stage.hold(&swipe);
            let page = stage.hole("t1").expect("a page").rect;
            sizes.insert([page.width, page.height].map(f32::to_bits));
        }
        assert_eq!(sizes.len(), 1, "{sizes:?}");
    }
}
