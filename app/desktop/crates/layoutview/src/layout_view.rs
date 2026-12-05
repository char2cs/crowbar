pub(crate) mod clock;
pub(crate) mod drag;
mod file_drop;
mod hover_source;
mod layout_drag;
mod layout_input;
mod layout_render;
mod leaf_cell;
pub(crate) mod pane;
mod strip;
pub(crate) mod swipe;

use std::rc::Rc;
use std::time::Instant;

use gpui::{App, Bounds, Context, EventEmitter, Pixels, Window};
use layout::{Rect, Tab, TabId};
use protocol::PaneId;
use ui::Motion;

use crate::empty_stage::EmptyStage;
use crate::geometry::chrome_context::ChromeContext;
use crate::geometry::pane_frame::PaneFrame;
use crate::host::pane_source::PaneSource;
use crate::layout_event::LayoutEvent;
use crate::layout_view::clock::Clock;
use crate::layout_view::drag::drop_hover::DropHover;
use crate::layout_view::drag::held_sash::HeldSash;
use crate::layout_view::hover_source::HoverSource;
use crate::layout_view::pane::pane_cell::handle_rect;
use crate::layout_view::pane::pane_fades::PaneFades;
use crate::layout_view::pane::pane_hover::PaneHover;
use crate::layout_view::strip::strip_scrolls::StripScrolls;
use crate::layout_view::swipe::ide_stages::IdeStages;

pub struct LayoutView {
    pub(crate) tab: Option<Tab>,
    pub(crate) empty: EmptyStage,
    pub(crate) chrome: ChromeContext,
    pub(crate) source: Rc<dyn PaneSource>,
    pub(crate) bounds: Bounds<Pixels>,
    pub(crate) hover: PaneHover,
    pub(crate) sash: Option<HeldSash>,
    pub(crate) drop: DropHover,
    pub(crate) rings: PaneFades,
    pub(crate) handles: PaneFades,
    pub(crate) reveals: PaneFades,
    pub(crate) announced_hole: Option<Rect>,
    pub(crate) ide: IdeStages,
    pub(crate) strips: StripScrolls,
    pub(crate) clock: Rc<dyn Clock>,
}

impl std::fmt::Debug for LayoutView {
    fn fmt(
        &self,
        formatter: &mut std::fmt::Formatter<'_>,
    ) -> std::fmt::Result {
        formatter
            .debug_struct("LayoutView")
            .field("tab", &self.tab.as_ref().map(Tab::id))
            .field("hovered", &self.hover.pane())
            .finish_non_exhaustive()
    }
}

impl EventEmitter<LayoutEvent> for LayoutView {}

impl LayoutView {
    pub fn new(source: Rc<dyn PaneSource>) -> Self {
        Self::with_clock(source, Rc::new(Instant::now))
    }

    pub fn with_clock(
        source: Rc<dyn PaneSource>,
        clock: Rc<dyn Clock>,
    ) -> Self {
        Self {
            tab: None,
            empty: EmptyStage::default(),
            chrome: ChromeContext::default(),
            source,
            bounds: Bounds::default(),
            hover: PaneHover::default(),
            sash: None,
            drop: DropHover::default(),
            rings: PaneFades::default(),
            handles: PaneFades::default(),
            reveals: PaneFades::default(),
            announced_hole: None,
            ide: IdeStages::default(),
            strips: StripScrolls::default(),
            clock,
        }
    }

    pub fn set_tab(
        &mut self,
        tab: Option<Tab>,
        cx: &mut Context<'_, Self>,
    ) {
        let before = std::mem::replace(&mut self.tab, tab);
        self.follow_ide(before.as_ref(), cx);
        self.ide.announced = (!self.ide.is_still()).then(|| self.holes(self.local()));
        let panes = self.tab.as_ref().map_or_else(Vec::new, Tab::pane_ids);
        self.strips.retain(&panes);
        self.rings.retain(&panes);
        self.handles.retain(&panes);
        self.reveals.retain(&panes);
        self.sync_fades(cx);
        cx.notify();
    }

    #[must_use]
    pub fn shown_tab(&self) -> Option<TabId> {
        self.tab.as_ref().map(Tab::id)
    }

    pub fn set_chrome(
        &mut self,
        chrome: ChromeContext,
        cx: &mut Context<'_, Self>,
    ) {
        self.chrome = chrome;
        cx.notify();
    }

    pub fn page_entered(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        self.pointer_entered((HoverSource::Page, pane), cx);
    }

    #[must_use]
    pub fn handle_hole(
        &self,
        cx: &App,
    ) -> Option<Rect> {
        let tab = self.tab.as_ref().filter(|tab| tab.group_count() > 1)?;
        let pane = self.hover.pane()?;
        let (rect, _) = tab
            .leaves(self.local())
            .into_iter()
            .find(|(_, group)| group.shown() == Some(pane))?;
        let frame = PaneFrame::new(rect, self.local(), self.chrome);
        let reveal = self.reveals.opacity(pane, self.clock.now(), Motion::of(cx));
        Some(handle_rect(&frame, reveal))
    }

    pub fn page_left(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        self.pointer_left((HoverSource::Page, pane), cx);
    }

    pub(crate) fn local(&self) -> Rect {
        Rect {
            x: 0.0,
            y: 0.0,
            width: f32::from(self.bounds.size.width),
            height: f32::from(self.bounds.size.height),
        }
    }

    pub(crate) fn measured(
        &mut self,
        bounds: Bounds<Pixels>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.bounds != bounds {
            self.bounds = bounds;
            cx.defer_in(window, |_, _, cx| cx.notify());
        }
    }

    pub(crate) fn sync_fades(
        &mut self,
        cx: &mut App,
    ) {
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        let multiple = self.tab.as_ref().is_some_and(|tab| tab.group_count() > 1);
        let focused = self.tab.as_ref().and_then(|tab| tab.focused().cloned());
        let ring = focused.filter(|_| multiple);
        self.rings.show_only(ring.as_ref(), now, motion);
        let handle = self.hover.pane().cloned().filter(|_| multiple);
        self.handles.show_only(handle.as_ref(), now, motion);
        let opened = self.hover.on_handle().cloned().filter(|_| multiple);
        self.reveals.show_only(opened.as_ref(), now, motion);
    }
}

#[cfg(test)]
mod tests {
    use crate::layout_event::LayoutEvent;
    use crate::layout_view::LayoutView;
    use gpui::{Modifiers, MouseButton, TestAppContext, point, px};
    use layout::{Command, DragSubject, Edge};

    use crate::test_support::{
        FakeSource, chat_row, file_row, layout_of, open, open_under_row_source, pane_id,
        resting_holes,
    };

    fn side_by_side() -> layout::Layout {
        layout_of("a", &[("b", "a", Edge::Right)])
    }

    #[gpui::test]
    fn while_the_drop_preview_shows_the_panes_are_tinted_and_the_window_covered(
        cx: &mut TestAppContext
    ) {
        let mut floating = crate::test_support::open_floating(cx, &side_by_side());
        let view = floating.view.clone();
        let over = DragSubject::Chat("t1".into());
        let window = &mut floating.window;
        assert_eq!(
            window.debug_bounds("pane-drag-tint"),
            None,
            "no drag, no tint"
        );
        view.update(window, |view, cx| {
            view.hover(&over, point(px(10.0), px(100.0)), cx);
        });
        window.run_until_parked();
        assert!(
            window.debug_bounds("drop-preview").is_some(),
            "in the window"
        );
        assert!(ui::testing::covered(window).0, "the web views are hidden");
        assert!(window.debug_bounds("pane-drag-tint").is_some(), "tinted");
        view.update(window, |view, cx| {
            view.hover(&over, point(px(-5.0), px(-5.0)), cx);
        });
        window.run_until_parked();
        assert_eq!(window.debug_bounds("drop-preview"), None, "gone outside");
        assert!(!ui::testing::covered(window).0, "the web views are back");
        assert_eq!(window.debug_bounds("pane-drag-tint"), None, "untinted");
    }

    #[gpui::test]
    fn the_view_measures_itself_and_lays_the_panes_out_in_its_bounds(cx: &mut TestAppContext) {
        let layout = side_by_side();
        let harness = open(cx, &layout);
        let (view, cx) = (harness.view, harness.cx);
        cx.run_until_parked();
        view.read_with(cx, |view, _| {
            assert!(view.bounds.size.width > px(0.0), "measured width");
            let slots = view.tab.as_ref().expect("tab").layout(view.local());
            assert_eq!(slots.len(), 2, "two slots");
        });
    }

    fn widest_painted(cx: &mut gpui::VisualTestContext) -> f32 {
        let widths: Vec<f32> = cx.update(|window, _| {
            let scale = window.scale_factor();
            let quads = window.painted_quads().into_iter();
            quads.map(|quad| quad.bounds.size.width.0 / scale).collect()
        });
        widths.into_iter().fold(0.0, f32::max)
    }

    #[gpui::test]
    fn a_resize_redraws_the_panes_in_the_new_bounds_unprompted(cx: &mut TestAppContext) {
        let layout = layout_of("a", &[]);
        let harness = open(cx, &layout);
        let cx = harness.cx;
        cx.run_until_parked();
        for width in [500.0, 900.0] {
            cx.simulate_resize(gpui::size(px(width), px(400.0)));
            cx.run_until_parked();
            let widest = widest_painted(cx);
            assert!((widest - width).abs() < 20.0, "{widest} in {width}");
        }
    }

    #[gpui::test]
    fn pressing_an_unfocused_pane_asks_to_focus_it(cx: &mut TestAppContext) {
        let layout = side_by_side();
        let harness = open(cx, &layout);
        let (view, cx, commands) = (harness.view, harness.cx, harness.commands);
        view.update(cx, |view, cx| view.pane_pressed(&pane_id("a"), cx));
        cx.run_until_parked();
        assert_eq!(
            commands.borrow().as_slice(),
            &[Command::FocusPane { pane: pane_id("a") }],
            "b is focused after opening, a asks for focus"
        );
    }

    #[gpui::test]
    fn pressing_the_focused_pane_asks_for_nothing(cx: &mut TestAppContext) {
        let layout = side_by_side();
        let harness = open(cx, &layout);
        let (view, cx, commands) = (harness.view, harness.cx, harness.commands);
        view.update(cx, |view, cx| view.pane_pressed(&pane_id("b"), cx));
        assert!(commands.borrow().is_empty(), "already focused");
    }

    #[gpui::test]
    fn dragging_a_sash_asks_the_model_to_resize_the_split(cx: &mut TestAppContext) {
        let layout = side_by_side();
        let harness = open(cx, &layout);
        let (view, cx, commands) = (harness.view, harness.cx, harness.commands);
        let width = view.read_with(cx, |view, _| f32::from(view.bounds.size.width));
        let sash_x = (width - 6.0) / 2.0 + 3.0;
        let at = |x: f32| point(px(x), px(200.0));
        cx.simulate_mouse_down(at(sash_x), MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_move(at(sash_x + 10.0), MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_move(at(sash_x + 60.0), MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_up(at(sash_x + 60.0), MouseButton::Left, Modifiers::none());
        let seen = commands.borrow();
        let Some(Command::ResizeSplit { first_extent, .. }) = seen.last() else {
            panic!("expected a resize, got {seen:?}");
        };
        let expected = (width - 6.0) / 2.0 + 60.0;
        assert!(
            (first_extent - expected).abs() < 1.5,
            "first extent {first_extent} vs {expected}"
        );
    }

    #[gpui::test]
    fn dragging_the_sash_beside_a_chat_widens_the_chat_by_the_drag(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[]);
        crate::test_support::open_tab(&mut layout, "t1");
        let harness = open(cx, &layout);
        let (view, cx, commands) = (harness.view, harness.cx, harness.commands);
        let (content, chrome) = view.read_with(cx, |view, _| (view.local(), view.chrome));
        let chat = |layout: &layout::Layout| {
            let tab = layout.showing("").expect("tab");
            resting_holes(tab, (content, chrome), &FakeSource::starting_at_first_tab())[0].rect
        };
        let before = chat(&layout);
        let on_sash = before.x + before.width + 3.0;
        let at = |x: f32| point(px(x), px(200.0));
        cx.simulate_mouse_down(at(on_sash), MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_move(at(on_sash + 10.0), MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_move(at(on_sash + 60.0), MouseButton::Left, Modifiers::none());
        cx.simulate_mouse_up(at(on_sash + 60.0), MouseButton::Left, Modifiers::none());
        let resize = commands.borrow().last().cloned().expect("a command");
        layout.apply(resize).expect("applied");
        let after = chat(&layout);
        assert!(
            (after.width - before.width - 60.0).abs() < 1.5,
            "{} then {}",
            before.width,
            after.width
        );
    }

    #[gpui::test]
    fn dragging_a_chat_row_onto_a_pane_asks_to_open_it_at_the_zone_under_the_pointer(
        cx: &mut TestAppContext
    ) {
        let layout = layout_of("a", &[]);
        let harness = open_under_row_source(cx, &layout, chat_row());
        let (view, cx, opened) = (harness.view, harness.cx, harness.opened);
        let size = view.read_with(cx, |view, _| view.bounds.size);
        let (width, height) = (f32::from(size.width), f32::from(size.height));
        let zones = [
            ((width / 2.0, height / 2.0), Edge::Right),
            ((width / 2.0, height - 10.0), Edge::Bottom),
            ((width / 2.0, 20.0), Edge::Top),
            ((20.0, height / 2.0), Edge::Left),
        ];
        for ((x, y), _) in zones {
            let none = Modifiers::none();
            cx.simulate_mouse_down(point(px(4.0), px(4.0)), MouseButton::Left, none);
            cx.simulate_mouse_move(point(px(40.0), px(40.0)), MouseButton::Left, none);
            cx.simulate_mouse_move(point(px(x), px(y)), MouseButton::Left, none);
            cx.simulate_mouse_up(point(px(x), px(y)), MouseButton::Left, none);
        }
        let edges: Vec<_> = opened
            .borrow()
            .iter()
            .map(|event| match event {
                LayoutEvent::OpenChat {
                    chat, placement, ..
                } => (chat.clone(), placement.target.clone(), placement.edge),
                other => panic!("unexpected {other:?}"),
            })
            .collect();
        let expected: Vec<_> = zones
            .iter()
            .map(|(_, edge)| ("t1".to_owned(), pane_id("a"), *edge))
            .collect();
        assert_eq!(edges, expected, "centre, bottom, top and left");
    }

    #[gpui::test]
    fn a_file_row_dropped_on_a_pane_asks_to_open_it_in_that_pane_wherever_it_lands(
        cx: &mut TestAppContext
    ) {
        let layout = layout_of("a", &[("b", "a", Edge::Right)]);
        let harness = open_under_row_source(cx, &layout, file_row("src/a.rs"));
        let (view, cx, opened) = (harness.view, harness.cx, harness.opened);
        let size = view.read_with(cx, |view, _| view.bounds.size);
        let (width, height) = (f32::from(size.width), f32::from(size.height));
        let spots = [(width * 0.75, height / 2.0), (width - 10.0, height - 10.0)];
        for (x, y) in spots {
            let none = Modifiers::none();
            cx.simulate_mouse_down(point(px(4.0), px(4.0)), MouseButton::Left, none);
            cx.simulate_mouse_move(point(px(40.0), px(40.0)), MouseButton::Left, none);
            cx.simulate_mouse_move(point(px(x), px(y)), MouseButton::Left, none);
            cx.simulate_mouse_up(point(px(x), px(y)), MouseButton::Left, none);
        }
        let expected = LayoutEvent::OpenFile {
            path: "src/a.rs".into(),
            chat: "t9".into(),
            onto: pane_id("b"),
        };
        assert_eq!(*opened.borrow(), [expected.clone(), expected]);
    }

    #[gpui::test]
    fn the_handle_close_button_closes_that_pane(cx: &mut TestAppContext) {
        let layout = side_by_side();
        let harness = open(cx, &layout);
        let (view, cx, commands) = (harness.view, harness.cx, harness.commands);
        view.update(cx, |_, cx| LayoutView::close(&pane_id("a"), cx));
        assert_eq!(
            commands.borrow().as_slice(),
            &[Command::ClosePane { pane: pane_id("a") }],
            "close"
        );
    }

    #[gpui::test]
    fn detaching_asks_the_source_for_a_fresh_tab(cx: &mut TestAppContext) {
        let layout = side_by_side();
        let harness = open(cx, &layout);
        let (view, cx, commands) = (harness.view, harness.cx, harness.commands);
        view.update(cx, |view, cx| view.detach(&pane_id("a"), cx));
        assert_eq!(
            commands.borrow().as_slice(),
            &[Command::DetachPane {
                pane: pane_id("a"),
                new_tab: layout::TabId(100),
                title: "Detached".into()
            }],
            "detach into a fresh tab"
        );
    }

    #[gpui::test]
    fn only_the_hovered_pane_of_a_split_shows_its_handle(cx: &mut TestAppContext) {
        let layout = side_by_side();
        let harness = open(cx, &layout);
        let (view, cx, clock) = (harness.view, harness.cx, harness.clock);
        view.update(cx, |view, cx| view.page_entered(&pane_id("a"), cx));
        clock.set(clock.get() + std::time::Duration::from_millis(200));
        cx.run_until_parked();
        view.read_with(cx, |view, _| {
            let now = view.clock.now();
            let motion = ui::Motion::default();
            assert_eq!(
                view.handles.opacity(&pane_id("a"), now, motion),
                1.0,
                "a shows its handle"
            );
            assert_eq!(
                view.handles.opacity(&pane_id("b"), now, motion),
                0.0,
                "b does not"
            );
            assert_eq!(
                view.rings.opacity(&pane_id("b"), now, motion),
                1.0,
                "the focused pane has the ring"
            );
        });
    }

    #[gpui::test]
    fn a_lone_pane_has_neither_ring_nor_handle(cx: &mut TestAppContext) {
        let layout = layout_of("a", &[]);
        let harness = open(cx, &layout);
        let (view, cx) = (harness.view, harness.cx);
        view.update(cx, |view, cx| view.page_entered(&pane_id("a"), cx));
        view.read_with(cx, |view, _| {
            let now = view.clock.now() + std::time::Duration::from_millis(200);
            let motion = ui::Motion::default();
            assert_eq!(
                view.handles.opacity(&pane_id("a"), now, motion),
                0.0,
                "no handle"
            );
            assert_eq!(
                view.rings.opacity(&pane_id("a"), now, motion),
                0.0,
                "no ring"
            );
        });
    }
}
