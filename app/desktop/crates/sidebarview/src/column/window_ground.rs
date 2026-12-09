use gpui::{
    AnyElement, Context, Entity, InteractiveElement, IntoElement, MouseButton, MouseDownEvent,
    MouseMoveEvent, Styled, Window, canvas,
};

use crate::sidebar::Sidebar;

impl Sidebar {
    pub(crate) fn window_ground<E: InteractiveElement>(
        ground: E,
        cx: &mut Context<'_, Self>,
    ) -> E {
        let press = cx.listener(|this, down, win, _| this.grip.press(down, (win, this.scope)));
        ground.on_mouse_down(MouseButton::Left, press)
    }

    pub(crate) fn grip_listener(cx: &Context<'_, Self>) -> AnyElement {
        let sidebar = cx.entity();
        canvas(
            |_, _, _| {},
            move |_, (), window, _| listen_for_travel(&sidebar, window),
        )
        .absolute()
        .size_0()
        .into_any_element()
    }
}

fn listen_for_travel(
    sidebar: &Entity<Sidebar>,
    window: &mut Window,
) {
    let (pressed, moved) = (sidebar.clone(), sidebar.clone());
    window.on_mouse_event(move |_: &MouseDownEvent, phase, _, cx| {
        pressed.update(cx, |this, _| this.grip.forget_on_the_way_down(phase));
    });
    window.on_mouse_event(move |event: &MouseMoveEvent, _, window, cx| {
        moved.update(cx, |this, _| this.grip.travel(event, window));
    });
}

#[cfg(test)]
mod tests {
    use std::cell::{Cell, RefCell};
    use std::rc::Rc;
    use std::time::{Duration, Instant};

    use gpui::{
        Entity, Modifiers, MouseButton, MouseDownEvent, MouseMoveEvent, MouseUpEvent, Pixels,
        PlatformInput, Point, VisualTestContext, size,
    };
    use sidebar::DockSide;
    use ui::{Motion, ToastContent, ToastKind, ToastLifetime};

    use crate::overlays::Peek;
    use crate::sidebar::Sidebar;
    use crate::sidebar::window_grip::{Pull, WindowPull};
    use crate::test_support::prelude::*;
    use crate::test_support::press;

    type Pulls = Rc<RefCell<Vec<WindowPull>>>;

    const TRAVEL: f32 = 12.0;
    const ABOVE: f32 = 12.0;
    const FAR: f32 = 500.0;
    const FORM_GAP: f32 = 80.0;
    const FIELD_REACH: f32 = 40.0;
    const SHORT: f32 = 320.0;
    const THUMB_INSET: f32 = 7.0;
    const THUMB_REACH: f32 = 8.0;
    const PAST_THE_SLIDE: Duration = Duration::from_secs(1);

    struct Gripped<'a> {
        sidebar: Entity<Sidebar>,
        pulls: Pulls,
        cx: &'a mut VisualTestContext,
    }

    impl<'a> Gripped<'a> {
        fn over(
            cx: &'a mut TestAppContext,
            data: DemoShell,
        ) -> Self {
            let (_, sidebar, cx) = open(cx, data);
            cx.update(|_, cx| cx.set_global(Motion::reduced()));
            let pulls = Pulls::default();
            let seen = Rc::clone(&pulls);
            let record: Pull = Rc::new(move |pull, _| seen.borrow_mut().push(pull));
            sidebar.update(cx, |this, _| this.grip.pull = record);
            cx.run_until_parked();
            Self { sidebar, pulls, cx }
        }

        fn bounds(
            &mut self,
            selector: &'static str,
        ) -> gpui::Bounds<Pixels> {
            self.cx.debug_bounds(selector).expect(selector)
        }

        fn middle(
            &mut self,
            selector: &'static str,
        ) -> Point<Pixels> {
            self.bounds(selector).center()
        }

        fn above_footer(&mut self) -> Point<Pixels> {
            let footer = self.bounds("sidebar-footer");
            point(footer.center().x, footer.top() - px(ABOVE))
        }

        fn row(
            &mut self,
            name: &str,
        ) -> Point<Pixels> {
            let row = self
                .sidebar
                .read_with(self.cx, |this, _| this.row_bounds.of(&RowId::from(name)));
            row.expect("a drawn row").center()
        }

        fn drag(
            &mut self,
            from: Point<Pixels>,
        ) -> Vec<WindowPull> {
            let none = Modifiers::none();
            let to = from + point(px(0.0), px(TRAVEL));
            self.cx.simulate_mouse_down(from, MouseButton::Left, none);
            self.cx.simulate_mouse_move(to, MouseButton::Left, none);
            self.cx.simulate_mouse_move(from, MouseButton::Left, none);
            self.cx.simulate_mouse_up(from, MouseButton::Left, none);
            self.cx.run_until_parked();
            self.pulls.take()
        }

        fn nudge(
            &mut self,
            at: Point<Pixels>,
        ) -> Vec<WindowPull> {
            let none = Modifiers::none();
            let nudged = at + point(px(1.0), px(0.0));
            let outside = at + point(px(FAR), px(0.0));
            self.cx.simulate_mouse_down(at, MouseButton::Left, none);
            self.cx.simulate_mouse_move(nudged, MouseButton::Left, none);
            self.cx.simulate_mouse_up(outside, MouseButton::Left, none);
            self.cx.run_until_parked();
            self.pulls.take()
        }

        fn double_click(
            &mut self,
            at: Point<Pixels>,
        ) -> Vec<WindowPull> {
            self.click_numbered(at, 1);
            self.click_numbered(at, 2);
            self.cx.run_until_parked();
            self.pulls.take()
        }

        fn click_numbered(
            &mut self,
            position: Point<Pixels>,
            click_count: usize,
        ) {
            let button = MouseButton::Left;
            self.cx.simulate_event(MouseDownEvent {
                position,
                button,
                click_count,
                ..MouseDownEvent::default()
            });
            self.cx.simulate_event(MouseUpEvent {
                position,
                button,
                click_count,
                ..MouseUpEvent::default()
            });
        }

        fn select_main_file(&mut self) {
            let sidebar = self.sidebar.clone();
            sidebar.update_in(self.cx, select_main);
            self.cx.run_until_parked();
        }

        fn rail_gaps(&mut self) -> [(&'static str, Point<Pixels>); 2] {
            let rail = self.bounds("overview-rail");
            let back = self.bounds("rail-back");
            [
                ("rail top", point(rail.center().x, rail.top() + px(ABOVE))),
                ("rail gap", point(rail.center().x, back.top() - px(ABOVE))),
            ]
        }

        fn focused(&mut self) -> Option<gpui::FocusHandle> {
            self.cx.update(|window, cx| window.focused(cx))
        }

        fn moves_from_each(
            &mut self,
            spots: &[(&str, Point<Pixels>)],
        ) {
            let still = spots.iter().find(|(_, at)| self.drag(*at) != MOVED);
            assert_eq!(still, None, "no window move from there");
        }

        fn show(
            &mut self,
            mode: Mode,
        ) {
            let sidebar = self.sidebar.clone();
            sidebar.update(self.cx, |this, cx| this.set_mode(mode, cx));
            self.cx.run_until_parked();
        }

        fn dock(
            &mut self,
            side: DockSide,
        ) {
            let sidebar = self.sidebar.clone();
            sidebar.update(self.cx, |this, cx| this.dock_to(side, cx));
            self.cx.run_until_parked();
        }
    }

    const MOVED: &[WindowPull] = &[WindowPull::Move];

    fn select_main(
        sidebar: &mut Sidebar,
        window: &mut gpui::Window,
        cx: &mut gpui::Context<'_, Sidebar>,
    ) {
        sidebar.tree.select_file(Some("src/main.rs".into()));
        window.focus(&sidebar.files_focus, cx);
    }

    fn press_and_pull_in_one_frame(
        cx: &mut VisualTestContext,
        (from, to): (Point<Pixels>, Point<Pixels>),
    ) {
        let down = MouseDownEvent {
            position: from,
            button: MouseButton::Left,
            click_count: 1,
            ..MouseDownEvent::default()
        };
        let held = MouseMoveEvent {
            position: to,
            pressed_button: Some(MouseButton::Left),
            modifiers: Modifiers::none(),
        };
        cx.update(|window, cx| {
            window.dispatch_event(PlatformInput::MouseDown(down), cx);
            window.dispatch_event(PlatformInput::MouseMove(held), cx);
        });
    }

    #[gpui::test]
    fn dragging_empty_space_of_the_column_moves_the_window_once(cx: &mut TestAppContext) {
        for side in [DockSide::Left, DockSide::Right] {
            let mut gripped = Gripped::over(&mut *cx, DemoShell::reference());
            gripped.dock(side);
            let spots = [
                ("header", gripped.middle("sidebar-header")),
                ("footer", gripped.middle("sidebar-footer")),
                ("below the rows", gripped.above_footer()),
            ];
            gripped.moves_from_each(&spots);
        }
    }

    #[gpui::test]
    fn dragging_empty_space_of_the_other_panels_moves_the_window(cx: &mut TestAppContext) {
        let cases = [
            ("files", DemoShell::reference(), Mode::Files),
            ("changes", DemoShell::reference(), Mode::Changes),
            ("no spaces", DemoShell::empty(), Mode::Chats),
        ];
        for (name, data, mode) in cases {
            let mut gripped = Gripped::over(&mut *cx, data);
            gripped.show(mode);
            let at = gripped.above_footer();
            assert_eq!(gripped.drag(at), MOVED, "{name}");
        }
    }

    #[gpui::test]
    fn dragging_empty_space_of_the_view_and_its_rail_moves_the_window(cx: &mut TestAppContext) {
        let mut gripped = Gripped::over(cx, DemoShell::rich());
        press(gripped.cx, "space-button");
        gripped.pulls.take();
        let footer = gripped.bounds("sidebar-footer");
        let foot = point(footer.right() - px(ABOVE), footer.top() + px(1.0));
        gripped.moves_from_each(&[("new space foot", foot)]);
        let spots = gripped.rail_gaps();
        gripped.moves_from_each(&spots);
    }

    #[gpui::test]
    fn dragging_empty_rail_space_leaves_the_keyboard_in_search(cx: &mut TestAppContext) {
        let mut gripped = Gripped::over(cx, DemoShell::rich());
        press(gripped.cx, "space-button");
        gripped.pulls.take();
        let typing = gripped.focused();
        let spots = gripped.rail_gaps();
        gripped.moves_from_each(&spots);
        assert_eq!(gripped.focused(), typing);
        gripped.cx.simulate_input("chat");
        gripped.cx.run_until_parked();
        assert!(gripped.cx.debug_bounds("space-hit-chat").is_some());
    }

    #[gpui::test]
    fn dragging_empty_space_of_a_floating_sidebar_moves_the_window(cx: &mut TestAppContext) {
        let mut drawer = Gripped::over(&mut *cx, DemoShell::reference());
        drawer.cx.simulate_resize(size(px(600.0), px(800.0)));
        drawer.cx.run_until_parked();
        let at = drawer.above_footer();
        assert_eq!(drawer.drag(at), MOVED, "drawer");

        let mut peeked = Gripped::over(cx, DemoShell::reference());
        let sidebar = peeked.sidebar.clone();
        let time = Rc::new(Cell::new(Instant::now()));
        let read = Rc::clone(&time);
        sidebar.update(peeked.cx, |this, _| {
            this.peek = Peek::new(Rc::new(move || read.get()));
        });
        sidebar.update_in(peeked.cx, Sidebar::toggle);
        sidebar.update(peeked.cx, Sidebar::begin_peek);
        time.set(time.get() + PAST_THE_SLIDE);
        sidebar.update(peeked.cx, |_, cx| cx.notify());
        peeked.cx.run_until_parked();
        let at = peeked.above_footer();
        assert_eq!(peeked.drag(at), MOVED, "peek card");
    }

    #[gpui::test]
    fn a_double_click_on_empty_space_zooms(cx: &mut TestAppContext) {
        let mut gripped = Gripped::over(cx, DemoShell::reference());
        for selector in ["sidebar-header", "sidebar-footer"] {
            let at = gripped.middle(selector);
            assert_eq!(gripped.double_click(at), [WindowPull::Zoom], "{selector}");
        }
        gripped.show(Mode::Files);
        let at = gripped.above_footer();
        assert_eq!(gripped.double_click(at), [WindowPull::Zoom], "files");
    }

    #[gpui::test]
    fn a_click_on_empty_space_moves_nothing_even_when_the_pointer_moves_later(
        cx: &mut TestAppContext
    ) {
        let mut gripped = Gripped::over(cx, DemoShell::reference());
        let at = gripped.above_footer();
        gripped.cx.simulate_click(at, Modifiers::none());
        let later = at + point(px(0.0), px(TRAVEL));
        gripped
            .cx
            .simulate_mouse_move(later, None, Modifiers::none());
        gripped
            .cx
            .simulate_mouse_move(at, MouseButton::Left, Modifiers::none());
        assert_eq!(gripped.pulls.take(), []);
    }

    #[gpui::test]
    fn rows_buttons_and_tabs_keep_their_own_drags(cx: &mut TestAppContext) {
        let mut gripped = Gripped::over(cx, DemoShell::rich());
        let mut spots = vec![("a row", gripped.row("chat"))];
        for selector in [
            "space-button",
            "space-quick-website",
            "sidebar-settings",
            "sidebar-toggle",
        ] {
            spots.push((selector, gripped.middle(selector)));
        }
        for (name, at) in spots {
            assert_eq!(gripped.nudge(at), [], "{name}");
        }
        let at = gripped.row("chat");
        assert_eq!(gripped.double_click(at), [], "a row, twice");
    }

    #[gpui::test]
    fn a_row_dragged_over_empty_space_stays_a_row_drag(cx: &mut TestAppContext) {
        let mut gripped = Gripped::over(cx, DemoShell::rich());
        let from = gripped.row("chat");
        let empty = gripped.above_footer();
        let none = Modifiers::none();
        gripped
            .cx
            .simulate_mouse_down(from, MouseButton::Left, none);
        for _ in 0..2 {
            gripped
                .cx
                .simulate_mouse_move(empty, MouseButton::Left, none);
        }
        let lifted = gripped.cx.update(|_, cx| cx.has_active_drag());
        gripped.cx.simulate_mouse_up(empty, MouseButton::Left, none);
        assert!(lifted, "the row came along");
        assert_eq!(gripped.pulls.take(), []);
    }

    #[gpui::test]
    fn the_resize_handle_resizes_on_both_docks(cx: &mut TestAppContext) {
        for (side, inward) in [(DockSide::Left, -1.0), (DockSide::Right, 1.0)] {
            let mut gripped = Gripped::over(&mut *cx, DemoShell::reference());
            gripped.dock(side);
            let footer = gripped.bounds("sidebar-footer");
            let edge = match side {
                DockSide::Left => footer.right(),
                DockSide::Right => footer.left(),
            };
            let at = point(edge + px(inward), footer.top() - px(ABOVE));
            assert_eq!(gripped.drag(at), [], "{side:?}");
        }
    }

    #[gpui::test]
    fn the_views_rows_tabs_and_search_field_move_nothing(cx: &mut TestAppContext) {
        let mut gripped = Gripped::over(cx, DemoShell::rich());
        press(gripped.cx, "space-button");
        gripped.pulls.take();
        for selector in [
            "space-search",
            "space-row-website",
            "rail-host-local",
            "rail-back",
            "overview-new",
        ] {
            let at = gripped.middle(selector);
            assert_eq!(gripped.nudge(at), [], "{selector}");
        }
    }

    #[gpui::test]
    fn files_and_changes_rows_move_nothing(cx: &mut TestAppContext) {
        let cases = [
            (Mode::Files, "file-selected"),
            (Mode::Changes, "changed-row-src/lib.rs"),
        ];
        for (mode, selector) in cases {
            let mut gripped = Gripped::over(&mut *cx, DemoShell::reference());
            gripped.show(mode);
            gripped.select_main_file();
            let at = gripped.middle(selector);
            assert_eq!(gripped.drag(at), [], "{selector}");
        }
    }

    #[gpui::test]
    fn the_scrollbar_thumb_scrolls_and_moves_nothing(cx: &mut TestAppContext) {
        let gripped = Gripped::over(cx, DemoShell::rich());
        gripped.cx.simulate_resize(size(px(1200.0), px(SHORT)));
        gripped.cx.run_until_parked();
        let sidebar = gripped.sidebar.clone();
        let list = sidebar.update(gripped.cx, |this, _| {
            let project = this.data.active_project().expect("a space");
            this.scrolls.of_space(&project)
        });
        let area = list.bounds();
        let thumb = point(area.right() - px(THUMB_INSET), area.top() + px(THUMB_REACH));
        let pulled = thumb + point(px(0.0), px(TRAVEL));
        press_and_pull_in_one_frame(gripped.cx, (thumb, pulled));
        assert!(list.offset().y < px(0.0), "the thumb took it");
        assert_eq!(gripped.pulls.take(), []);
    }

    #[gpui::test]
    fn a_toast_keeps_its_swipe(cx: &mut TestAppContext) {
        let mut gripped = Gripped::over(cx, DemoShell::reference());
        let sidebar = gripped.sidebar.clone();
        sidebar.update(gripped.cx, |this, cx| {
            let saved = ToastContent::new(ToastKind::Info, "Saved".to_owned());
            this.toast(saved, (None, ToastLifetime::Pinned), cx);
        });
        gripped.cx.run_until_parked();
        let at = gripped.middle("ui-toast");
        assert_eq!(gripped.drag(at), []);
    }

    #[gpui::test]
    fn the_new_space_form_moves_the_window_only_from_its_gaps(cx: &mut TestAppContext) {
        let mut gripped = Gripped::over(cx, DemoShell::rich());
        let sidebar = gripped.sidebar.clone();
        sidebar.update_in(gripped.cx, |this, window, cx| {
            this.apply(Intent::StartCreateSpace, window, cx);
        });
        gripped.cx.run_until_parked();
        let icon = gripped.bounds("space-draft-icon");
        let spots = [
            ("the folder", gripped.middle("space-folder")),
            (
                "the name field",
                point(icon.right() + px(FIELD_REACH), icon.center().y),
            ),
            ("the icon", icon.center()),
        ];
        for (name, at) in spots {
            assert_eq!(gripped.nudge(at), [], "{name}");
        }
        let folder = gripped.bounds("space-folder");
        let at = point(folder.center().x, folder.bottom() + px(FORM_GAP));
        assert_eq!(gripped.drag(at), MOVED, "a gap");
    }
}
