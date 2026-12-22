use gpui::{Context, DragMoveEvent, MouseDownEvent, Pixels, Point, Window};
use layout::{Command, PaneGroup, Presentation, Rect, Sash};
use protocol::PaneId;
use ui::SashDrag;

use crate::layout_view::LayoutView;
use crate::layout_view::drag::sash::chat_sash_grab::ChatSashGrab;
use crate::layout_view::drag::sash::held_sash::HeldSash;
use crate::layout_view::drag::sash::sash_grab::SashGrab;
use crate::layout_view::input::layout_event::LayoutEvent;
use crate::layout_view::pane::hover::hover_source::HoverSource;

impl LayoutView {
    pub(crate) fn grab_sash(
        &mut self,
        sash: &Sash,
        event: &MouseDownEvent,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(tab) = self.tab.clone() else {
            return;
        };
        let local = self.local_point(event.position);
        let grab = SashGrab::begin(&tab, sash, local, self.local());
        if event.click_count < 2 {
            self.sash = grab.map(HeldSash::Split);
            return;
        }
        self.sash = None;
        if let Some(grab) = grab {
            cx.emit(LayoutEvent::Apply(grab.reset()));
        }
    }

    pub(crate) fn grab_chat_sash(
        &mut self,
        chat: &PaneId,
        (shown, area): (&Presentation, Rect),
        event: &MouseDownEvent,
    ) {
        let pointer = self.local_point(event.position);
        let group = self.tab.as_ref().and_then(|tab| tab.group_of(chat));
        let edge = group.map(|group| group.ide_edge_in(area, self.chrome.side));
        let grab =
            edge.and_then(|edge| ChatSashGrab::begin(chat.clone(), (shown, area), edge, pointer));
        self.sash = grab.map(HeldSash::Chat);
    }

    pub(crate) fn sash_moved(
        &mut self,
        event: &DragMoveEvent<SashDrag>,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(grab) = &self.sash else {
            return;
        };
        let command = grab.resize(self.local_point(event.event.position));
        cx.emit(LayoutEvent::Apply(command));
    }

    pub(crate) fn pointer_entered(
        &mut self,
        (source, pane): (HoverSource, &PaneId),
        cx: &mut Context<'_, Self>,
    ) {
        self.hover.entered(source, pane);
        self.sync_fades(cx);
        cx.notify();
    }

    pub(crate) fn pointer_left(
        &mut self,
        (source, pane): (HoverSource, &PaneId),
        cx: &mut Context<'_, Self>,
    ) {
        self.hover.left(source, pane);
        self.sync_fades(cx);
        cx.notify();
    }

    pub(crate) fn pane_pressed(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(tab) = &self.tab else {
            return;
        };
        if tab.focused() == Some(pane) {
            return;
        }
        let command = focusing(tab.group_of(pane), pane.clone());
        cx.emit(LayoutEvent::Apply(command));
    }

    pub(crate) fn detach(
        &mut self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        let (new_tab, title) = self.source.fresh_tab(pane);
        cx.emit(LayoutEvent::Apply(Command::DetachPane {
            pane: pane.clone(),
            new_tab,
            title,
        }));
    }

    pub(crate) fn close(
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        cx.emit(LayoutEvent::Apply(Command::ClosePane {
            pane: pane.clone(),
        }));
    }

    pub(crate) fn local_point(
        &self,
        position: Point<Pixels>,
    ) -> (f32, f32) {
        let local = position - self.bounds.origin;
        (f32::from(local.x), f32::from(local.y))
    }
}

fn focusing(
    group: Option<&PaneGroup>,
    pane: PaneId,
) -> Command {
    if group.is_some_and(|group| group.shows_ide_menu() && !group.chat_selected()) {
        return Command::ShowIdeMenu { pane };
    }
    Command::FocusPane { pane }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, px};
    use layout::{Command, Edge};

    use crate::layout_view::input::layout_event::LayoutEvent;

    use crate::layout_view::LayoutView;
    use crate::layout_view::pane::handle::pane_handle::PaneHandle;
    use crate::layout_view::pane::hover::hover_source::HoverSource;
    use crate::test_support::{Harness, layout_of, open, open_tab, pane_id};

    fn chat_showing_its_second_ide_tab() -> layout::Layout {
        let mut layout = layout_of("a", &[("b", "a", Edge::Right)]);
        let focus = Command::FocusPane { pane: pane_id("a") };
        layout.apply(focus).expect("a is focused");
        open_tab(&mut layout, "t1");
        open_tab(&mut layout, "t2");
        layout
    }

    fn handle_over(
        harness: &mut Harness<'_>,
        shown: &str,
    ) -> PaneHandle {
        let (view, shown) = (harness.view.clone(), pane_id(shown));
        view.update(harness.cx, |view: &mut LayoutView, cx| {
            view.pointer_entered((HoverSource::Cell, &shown), cx);
        });
        harness
            .clock
            .set(harness.clock.get() + std::time::Duration::from_secs(1));
        view.update(harness.cx, |view, cx| {
            let at = (view.clock.now(), ui::Motion::of(cx));
            view.handle_for(&shown, at, cx).expect("a handle")
        })
    }

    #[gpui::test]
    fn the_handle_closes_the_chat_not_just_its_ide_tabs(cx: &mut TestAppContext) {
        let mut harness = open(cx, &chat_showing_its_second_ide_tab());
        let handle = handle_over(&mut harness, "t2");
        let close = handle.on_close.expect("a close button");
        harness.cx.update(|window, cx| close(window, cx));
        assert_eq!(
            harness.commands.borrow().as_slice(),
            &[Command::ClosePane { pane: pane_id("a") }],
            "the chat, which takes its IDE with it"
        );
    }

    #[gpui::test]
    fn the_handle_of_a_pinned_tab_offers_no_close(cx: &mut TestAppContext) {
        let mut layout = chat_showing_its_second_ide_tab();
        let tab = layout.tabs()[0].id();
        layout.apply(Command::PinTab { tab }).expect("pinned");
        let mut harness = open(cx, &layout);
        let handle = handle_over(&mut harness, "t2");
        assert!(handle.on_close.is_none());
    }

    #[gpui::test]
    fn the_handle_detaches_the_chat_while_an_ide_tab_is_shown(cx: &mut TestAppContext) {
        let mut harness = open(cx, &chat_showing_its_second_ide_tab());
        let handle = handle_over(&mut harness, "t2");
        harness
            .cx
            .update(|window, cx| (handle.on_detach)(window, cx));
        assert_eq!(handle.pane, pane_id("a"), "the chat is what drags");
        assert_eq!(
            harness.commands.borrow().as_slice(),
            &[Command::DetachPane {
                pane: pane_id("a"),
                new_tab: layout::TabId(100),
                title: "Detached".into()
            }],
            "the chat detaches"
        );
    }

    #[gpui::test]
    fn hovering_a_pane_of_a_split_marks_it_hovered_until_the_pointer_leaves(
        cx: &mut TestAppContext
    ) {
        let layout = layout_of("a", &[("b", "a", Edge::Right)]);
        let harness = open(cx, &layout);
        let (view, cx) = (harness.view, harness.cx);
        view.update(cx, |view, cx| {
            view.pointer_entered((HoverSource::Cell, &pane_id("a")), cx);
        });
        view.read_with(cx, |view, _| {
            assert_eq!(view.hover.pane(), Some(&pane_id("a")), "hovered");
        });
        view.update(cx, |view, cx| {
            view.pointer_left((HoverSource::Cell, &pane_id("a")), cx);
        });
        view.read_with(cx, |view, _| {
            assert_eq!(view.hover.pane(), None, "hover ended");
        });
    }

    #[gpui::test]
    fn pressing_an_unfocused_ide_menu_focuses_its_chat_and_keeps_the_menu(cx: &mut TestAppContext) {
        let mut layout = layout_of("a", &[("b", "a", Edge::Right)]);
        for command in [
            Command::ShowIdeMenu { pane: pane_id("a") },
            Command::FocusPane { pane: pane_id("b") },
        ] {
            layout
                .apply(command)
                .expect("a shows its menu, b is focused");
        }
        let harness = open(cx, &layout);
        let (view, cx, commands) = (harness.view, harness.cx, harness.commands);
        view.update(cx, |view, cx| view.pane_pressed(&pane_id("a"), cx));
        cx.run_until_parked();
        for command in commands.take() {
            layout.apply(command).expect("the press applies");
        }
        let tab = layout.showing("").expect("tab");
        let group = tab.group_of(&pane_id("a")).expect("the group of a");
        assert_eq!(tab.focused(), Some(&pane_id("a")), "focused");
        assert!(!group.chat_selected(), "a narrow pane still shows the menu");
    }

    #[gpui::test]
    fn leaving_a_pane_that_is_not_the_hovered_one_changes_nothing(cx: &mut TestAppContext) {
        let layout = layout_of("a", &[("b", "a", Edge::Right)]);
        let harness = open(cx, &layout);
        let (view, cx) = (harness.view, harness.cx);
        view.update(cx, |view, cx| {
            view.pointer_entered((HoverSource::Cell, &pane_id("a")), cx);
        });
        view.update(cx, |view, cx| {
            view.pointer_left((HoverSource::Cell, &pane_id("b")), cx);
        });
        view.read_with(cx, |view, _| {
            assert_eq!(view.hover.pane(), Some(&pane_id("a")), "still a");
        });
    }

    fn later(harness: &mut Harness<'_>) {
        harness
            .clock
            .set(harness.clock.get() + std::time::Duration::from_secs(1));
        harness.view.update(harness.cx, |_, cx| cx.notify());
        harness.cx.run_until_parked();
    }

    fn handle_after_moving_to(
        harness: &mut Harness<'_>,
        (x, y): (f32, f32),
    ) -> gpui::Bounds<gpui::Pixels> {
        let at = gpui::point(px(x), px(y));
        harness
            .cx
            .simulate_mouse_move(at, None, gpui::Modifiers::none());
        later(harness);
        harness.cx.debug_bounds("pane-handle").expect("a handle")
    }

    #[gpui::test]
    fn the_handle_rests_as_a_nub_above_every_control_and_opens_under_the_pointer(
        cx: &mut TestAppContext
    ) {
        let mut harness = open(cx, &layout_of("a", &[("b", "a", Edge::Right)]));
        let nub = handle_after_moving_to(&mut harness, (100.0, 200.0));
        assert!(
            nub.size.height <= px(5.0),
            "clear of a tab 6px down: {nub:?}"
        );
        let close = gpui::point(nub.right() - px(13.0), nub.top() + px(11.0));
        harness.cx.simulate_click(close, gpui::Modifiers::none());
        let closed = Command::ClosePane { pane: pane_id("a") };
        assert!(
            !harness.commands.borrow().contains(&closed),
            "nothing under the nub is a close button"
        );
        let x = f32::from(nub.center().x);
        let full = handle_after_moving_to(&mut harness, (x, 2.0));
        assert_eq!(full.size.height, px(21.0), "the whole handle");
        assert_eq!(full.origin, nub.origin, "hanging from the same edge");
        harness.cx.simulate_click(close, gpui::Modifiers::none());
        assert!(harness.commands.borrow().contains(&closed), "now it closes");
        let rested = handle_after_moving_to(&mut harness, (100.0, 200.0));
        assert_eq!(rested.size, nub.size, "a nub again");
    }

    type Heights = std::rc::Rc<std::cell::RefCell<Vec<Option<f32>>>>;

    fn holes_told(
        view: &gpui::Entity<LayoutView>,
        cx: &mut gpui::App,
    ) -> (Heights, gpui::Subscription) {
        let told = Heights::default();
        let seen = std::rc::Rc::clone(&told);
        let record =
            move |view: gpui::Entity<LayoutView>, event: &LayoutEvent, cx: &mut gpui::App| {
                let hole = view.read(cx).handle_hole(cx).map(|hole| hole.height);
                let moved = (*event == LayoutEvent::Hovered).then_some(hole);
                seen.borrow_mut().extend(moved);
            };
        (told, cx.subscribe(view, record))
    }

    #[gpui::test]
    fn the_handle_slides_out_and_the_hole_follows_it(cx: &mut TestAppContext) {
        let mut harness = open(cx, &layout_of("a", &[("b", "a", Edge::Right)]));
        let nub = handle_after_moving_to(&mut harness, (100.0, 200.0));
        let view = harness.view.clone();
        let (told, _telling) = harness.cx.update(|_, cx| holes_told(&view, cx));
        let at = gpui::point(nub.center().x, px(2.0));
        harness
            .cx
            .simulate_mouse_move(at, None, gpui::Modifiers::none());
        for millis in [40, 200] {
            let step = std::time::Duration::from_millis(millis);
            harness.clock.set(harness.clock.get() + step);
            view.update(harness.cx, |_, cx| cx.notify());
            harness.cx.run_until_parked();
        }
        let told = told.borrow();
        let [Some(part), Some(whole)] = told[..] else {
            panic!("a partial hole, then the whole one: {told:?}");
        };
        assert!(part > 5.0 && part < 21.0, "partway: {part}");
        assert_eq!(whole, 21.0, "all of it");
    }

    #[gpui::test]
    fn the_handle_of_a_hovered_pane_is_drawn_in_the_window_over_its_hole(cx: &mut TestAppContext) {
        let layout = layout_of("a", &[("b", "a", Edge::Right)]);
        let mut floating = crate::test_support::open_floating(cx, &layout);
        let (view, window) = (floating.view.clone(), &mut floating.window);
        view.update(window, |view, cx| {
            view.pointer_entered((HoverSource::Page, &pane_id("b")), cx);
        });
        let hovered = std::rc::Rc::new(std::cell::Cell::new(0));
        let counted = std::rc::Rc::clone(&hovered);
        let count = move |_, event: &LayoutEvent, _: &mut gpui::App| {
            counted.set(counted.get() + usize::from(*event == LayoutEvent::Hovered));
        };
        let _counting = window.update(|_, cx| cx.subscribe(&view, count));
        view.update(window, |view, cx| {
            view.pointer_entered((HoverSource::Cell, &pane_id("a")), cx);
            view.pointer_entered((HoverSource::Handle, &pane_id("a")), cx);
        });
        let later = floating.clock.get() + std::time::Duration::from_secs(1);
        floating.clock.set(later);
        view.update(window, |_, cx| cx.notify());
        window.run_until_parked();
        let drawn = window.debug_bounds("pane-handle").expect("in the window");
        let hole = view
            .read_with(window, LayoutView::handle_hole)
            .expect("a hole while hovered");
        assert_eq!(
            (drawn.origin.x, drawn.origin.y, drawn.size.width),
            (px(hole.x), px(hole.y), px(hole.width)),
            "the hole is where the handle is drawn"
        );
        assert!(hovered.get() > 0, "the shell is told the hole moved to a");
        let told = hovered.get();
        view.update(window, |view, cx| {
            view.pointer_left((HoverSource::Cell, &pane_id("a")), cx);
        });
        assert_eq!(hovered.get(), told, "still on the handle: nothing moved");
    }
}
