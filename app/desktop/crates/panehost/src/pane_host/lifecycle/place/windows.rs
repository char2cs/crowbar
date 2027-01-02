use protocol::PaneId;
use webview::{Color, ParentWindow};

use crate::error::Result;
use crate::pane_host::PaneHost;
use crate::pane_host::lifecycle::pane_runtime::PaneRuntime;
use crate::pane_host::reconcile::{Failures, LayoutSnapshot, WindowLook};

impl PaneHost {
    #[must_use]
    pub fn window_of(
        &self,
        pane: &PaneId,
    ) -> Option<ParentWindow> {
        self.slot_of(pane).ok().map(|slot| slot.parent)
    }

    pub(crate) fn look_of(
        &self,
        pane: &PaneId,
    ) -> WindowLook {
        let look = self.window_of(pane).map(|window| self.looks.of(window));
        let ground = self.panes.get(pane).map_or_default(PaneRuntime::ground);
        look.unwrap_or_default().on(ground)
    }

    pub fn paint_sidebar(
        &mut self,
        window: ParentWindow,
        ground: Option<Color>,
    ) -> Result<()> {
        let look = WindowLook {
            sidebar_background: ground,
            ..self.looks.of(window)
        };
        let mut failures = Failures::default();
        self.dress((window, &look), &mut failures);
        failures.into_first().map_or(Ok(()), Err)
    }

    pub(crate) fn show_windows(
        &mut self,
        snapshot: &LayoutSnapshot<'_>,
        failures: &mut Failures,
    ) {
        for window in snapshot.windows() {
            self.dress((window.parent, &window.look), failures);
        }
        self.evacuate(snapshot, failures);
        let shown = snapshot.windows().flat_map(|window| {
            let visible = window.visible.iter();
            visible.map(move |visible| (window, visible))
        });
        for (window, visible) in shown {
            failures.note(self.show(window, visible, snapshot.layout));
        }
        self.forget_unlisted(snapshot);
    }

    fn dress(
        &mut self,
        (window, look): (ParentWindow, &WindowLook),
        failures: &mut Failures,
    ) {
        let before = self.looks.wear(window, look.clone());
        if before == *look {
            return;
        }
        for pane in self.panes_in(|parent| parent == window) {
            failures.note(self.restyle(&pane, (&before, look)));
        }
    }

    fn evacuate(
        &mut self,
        snapshot: &LayoutSnapshot<'_>,
        failures: &mut Failures,
    ) {
        let listed = listed(snapshot);
        for pane in self.panes_in(|parent| !listed.contains(&parent)) {
            failures.note(self.carry_out(&pane, snapshot.key.parent));
        }
    }

    fn carry_out(
        &mut self,
        pane: &PaneId,
        parent: ParentWindow,
    ) -> Result<()> {
        self.move_view(pane, parent).or_else(|error| {
            self.release_slot(pane)?;
            Err(error)
        })
    }

    fn forget_unlisted(
        &mut self,
        snapshot: &LayoutSnapshot<'_>,
    ) {
        self.looks.keep_only(&listed(snapshot));
        self.key = Some(snapshot.key.parent);
    }

    pub(crate) fn move_view(
        &mut self,
        pane: &PaneId,
        parent: ParentWindow,
    ) -> Result<()> {
        let slot = self.panes.get(pane).and_then(|runtime| runtime.slot);
        let Some(slot) = slot.and_then(|id| self.pool.get_mut(id)) else {
            return Ok(());
        };
        if slot.parent == parent {
            return Ok(());
        }
        slot.handle.move_to(parent)?;
        let from = std::mem::replace(&mut slot.parent, parent);
        self.restyle(pane, (&self.looks.of(from), &self.looks.of(parent)))
    }

    fn restyle(
        &self,
        pane: &PaneId,
        (before, after): (&WindowLook, &WindowLook),
    ) -> Result<()> {
        let Some(runtime) = self.panes.get(pane) else {
            return Ok(());
        };
        let Some(slot) = runtime.slot.and_then(|id| self.pool.get(id)) else {
            return Ok(());
        };
        let colour = after.recolour_since(before, runtime.surface);
        if let Some(colour) = colour.filter(|_| slot.kind != webview::Kind::Browser) {
            slot.handle.set_background(colour)?;
        }
        if !runtime.is_mounted() {
            return Ok(());
        }
        let ground = runtime.ground();
        let (before, after) = (before.clone().on(ground), after.clone().on(ground));
        after
            .frames_since(&before)
            .iter()
            .try_for_each(|frame| self.send(pane, frame))
    }

    fn panes_in(
        &self,
        wanted: impl Fn(ParentWindow) -> bool,
    ) -> Vec<PaneId> {
        let placed = self
            .panes
            .keys()
            .filter(|pane| self.window_of(pane).is_some_and(&wanted));
        placed.cloned().collect()
    }
}

fn listed(snapshot: &LayoutSnapshot<'_>) -> Vec<ParentWindow> {
    snapshot.windows().map(|window| window.parent).collect()
}

#[cfg(test)]
mod tests {
    use protocol::{Breakpoint, Lifecycle, PaneId, ShellFrame, ThemeTokens, decode_shell_frame};
    use webview::{Call, Color, ParentWindow, Visibility};

    use crate::pane_host::SidebarPanel;
    use crate::pane_host::reconcile::{
        Covered, Ground, Keyboard, LayoutSnapshot, Overlays, PaneDisplay, PaneWindow, VisiblePane,
        WindowLook,
    };
    use crate::test_support::{
        Fixture, WINDOW, bounds, fixture, instance, lifecycle_events, register, window,
    };

    const FLOAT: ParentWindow = ParentWindow::X11(2);
    const PANE: (Option<&str>, Keyboard) = (None, Keyboard::Pane);

    fn pane(id: &str) -> PaneId {
        PaneId::new(id).unwrap()
    }

    fn parent_of(
        f: &Fixture,
        view: webview::Id,
    ) -> Option<ParentWindow> {
        f.mock
            .calls()
            .into_iter()
            .rev()
            .find_map(|call| match call {
                Call::Create { id, parent, .. } | Call::Reparent { id, parent } if id == view => {
                    Some(parent)
                },
                _ => None,
            })
    }

    fn frames_to(
        f: &Fixture,
        view: webview::Id,
        from: usize,
    ) -> Vec<ShellFrame> {
        let calls = f.mock.calls().into_iter().skip(from);
        let scripts = calls.filter_map(|call| match call {
            Call::Eval { id, script } if id == view => Some(script),
            _ => None,
        });
        scripts
            .filter_map(|script| {
                let (_, rest) = script.split_once("__crowbarReceive(")?;
                let text: String = serde_json::from_str(rest.strip_suffix(')')?).ok()?;
                decode_shell_frame(&text).ok()
            })
            .filter(|frame| !matches!(frame, ShellFrame::Lifecycle { .. }))
            .collect()
    }

    fn look(shade: u8) -> WindowLook {
        let tokens =
            ThemeTokens::default().with("surface", format!("#{shade:02x}{shade:02x}{shade:02x}"));
        WindowLook {
            theme: Some(tokens.unwrap()),
            tab_theme: None,
            background: Some(colour(shade)),
            sidebar_background: None,
            breakpoints: Some(vec![Breakpoint::Sm]),
        }
    }

    fn hides(call: &Call) -> bool {
        let hidden = Visibility::Hidden;
        matches!(call, Call::SetVisibility { visibility, .. } if *visibility == hidden)
    }

    fn born_in(f: &Fixture) -> Vec<Option<Color>> {
        let calls = f.mock.calls().into_iter();
        let born = calls.filter_map(|call| match call {
            Call::Create { background, .. } => Some(background),
            _ => None,
        });
        born.collect()
    }

    fn recoloured(
        f: &Fixture,
        from: usize,
    ) -> Vec<(webview::Id, Color)> {
        let calls = f.mock.calls().into_iter().skip(from);
        let painted = calls.filter_map(|call| match call {
            Call::SetBackground { id, color } => Some((id, color)),
            _ => None,
        });
        painted.collect()
    }

    fn worn(look: &WindowLook) -> Vec<ShellFrame> {
        look.frames_since(&WindowLook::default())
    }

    fn each_window_shows_its_own_panes_and_neither_hides_the_other_s() {
        let mut f = fixture();
        let panes = [instance("a", "core.chat"), instance("b", "core.chat")];
        let windows = vec![window(WINDOW, &["a"]), window(FLOAT, &["b"])];
        f.sync_windows(&panes, windows.clone(), PANE);
        f.sync_windows(&panes, windows, PANE);
        let parents = ["a", "b"].map(|id| parent_of(&f, f.view_of(id)));
        assert_eq!(parents, [Some(WINDOW), Some(FLOAT)]);
        let displays = ["a", "b"].map(|id| f.host.display(&pane(id)));
        assert_eq!(displays, [PaneDisplay::Web, PaneDisplay::Web]);
        let hidden = f.mock.calls().iter().any(hides);
        assert!(!hidden, "{:?}", f.mock.calls());
    }

    fn a_page_moved_to_another_window_is_carried_over_live_and_placed_there() {
        let mut f = fixture();
        let panes = [instance("a", "core.chat")];
        f.sync_windows(&panes, vec![window(WINDOW, &["a"])], PANE);
        register(&mut f, "a", "core.chat");
        let view = f.view_of("a");
        let before = f.mock.calls().len();
        let windows = vec![window(WINDOW, &[]), window(FLOAT, &["a"])];
        f.sync_windows(&panes, windows, PANE);
        let after = f.mock.calls().split_off(before);
        let moved = after.iter().position(
            |call| matches!(call, Call::Reparent { id, parent } if *id == view && *parent == FLOAT),
        );
        let placed = after
            .iter()
            .position(|call| matches!(call, Call::Place { id, .. } if *id == view));
        assert!(moved.is_some() && moved < placed, "{after:?}");
        let remade = after.iter().any(|call| {
            matches!(
                call,
                Call::Create { .. } | Call::Destroy { .. } | Call::Navigate { .. }
            )
        });
        assert!(!remade, "{after:?}");
        assert_eq!(
            lifecycle_events(&f.mock),
            [Lifecycle::Mount],
            "mounted once"
        );
        assert_eq!(f.host.window_of(&pane("a")), Some(FLOAT));
        assert_eq!(f.host.display(&pane("a")), PaneDisplay::Web);
    }

    fn no_view_is_left_in_a_window_the_shell_stops_listing() {
        let mut f = fixture();
        let panes = [
            instance("c", "core.chat"),
            instance("t", "core.term"),
            instance("k", "core.term"),
        ];
        let floating = vec![window(WINDOW, &[]), window(FLOAT, &["c", "t", "k"])];
        f.sync_windows(&panes, floating, PANE);
        for (id, type_id) in [("c", "core.chat"), ("t", "core.term"), ("k", "core.term")] {
            register(&mut f, id, type_id);
        }
        let tucked = vec![window(WINDOW, &[]), window(FLOAT, &["c", "t"])];
        f.sync_windows(&panes, tucked, PANE);
        f.sync_windows(&panes, vec![window(WINDOW, &[])], PANE);
        let parents: Vec<Option<ParentWindow>> = f
            .mock
            .live_views()
            .into_iter()
            .map(|view| parent_of(&f, view))
            .collect();
        assert_eq!(
            parents,
            [Some(WINDOW), Some(WINDOW)],
            "the two terminals live on"
        );
        assert_eq!(f.host.window_of(&pane("c")), None, "the chat was parked");
    }

    fn a_page_wears_the_look_of_the_window_it_is_in_and_changes_it_when_moved() {
        let mut f = fixture();
        let panes = [instance("a", "core.chat"), instance("b", "core.chat")];
        let (dark, light) = (look(20), look(240));
        let windows = |main: &[&str], floating: &[&str]| {
            let main = window(WINDOW, main).with_look(dark.clone());
            vec![main, window(FLOAT, floating).with_look(light.clone())]
        };
        f.sync_windows(&panes, windows(&["a"], &["b"]), PANE);
        register(&mut f, "a", "core.chat");
        register(&mut f, "b", "core.chat");
        let (a, b) = (f.view_of("a"), f.view_of("b"));
        assert_eq!(born_in(&f), [Some(colour(20)), Some(colour(240))]);
        let chats = vec!["a".to_owned(), "b".to_owned()];
        let held = vec![ShellFrame::ChatsHeld { chats }];
        assert_eq!(
            frames_to(&f, a, 0),
            [worn(&dark), held.clone()].concat(),
            "a mounts in the main window's look"
        );
        assert_eq!(
            frames_to(&f, b, 0),
            [worn(&light), held].concat(),
            "b mounts in its own window's look"
        );
        let before = f.mock.calls().len();
        f.sync_windows(&panes, windows(&["a", "b"], &[]), PANE);
        let theme = worn(&dark)[..1].to_vec();
        assert_eq!(
            frames_to(&f, b, before),
            theme,
            "b wears the main window's theme"
        );
        assert_eq!(recoloured(&f, before), [(b, colour(20))]);
        assert!(
            frames_to(&f, a, before).is_empty(),
            "a's look never changed"
        );
    }

    fn with_a_tab(shade: u8) -> PaneWindow {
        let mut window = window(WINDOW, &["a", "b"]).with_look(WindowLook {
            tab_theme: look(shade + 1).theme,
            ..look(shade)
        });
        window.visible[1].ground = Ground::Tabs;
        window
    }

    fn a_page_in_a_tab_wears_the_theme_of_the_tabs_and_follows_it() {
        let mut f = fixture();
        let panes = [instance("a", "core.chat"), instance("b", "core.chat")];
        f.sync_windows(&panes, vec![with_a_tab(20)], PANE);
        register(&mut f, "a", "core.chat");
        register(&mut f, "b", "core.chat");
        let (a, b) = (f.view_of("a"), f.view_of("b"));
        assert_eq!(frames_to(&f, a, 0)[0], worn(&look(20))[0]);
        assert_eq!(frames_to(&f, b, 0)[0], worn(&look(21))[0]);
        let before = f.mock.calls().len();
        f.sync_windows(&panes, vec![with_a_tab(40)], PANE);
        assert_eq!(frames_to(&f, a, before), worn(&look(40))[..1]);
        assert_eq!(frames_to(&f, b, before), worn(&look(41))[..1]);
    }

    fn a_window_s_new_look_reaches_only_its_own_pages_once() {
        let mut f = fixture();
        let panes = [instance("a", "core.chat"), instance("b", "core.chat")];
        let windows = |float: WindowLook| {
            let main = window(WINDOW, &["a"]).with_look(look(20));
            vec![main, window(FLOAT, &["b"]).with_look(float)]
        };
        f.sync_windows(&panes, windows(look(240)), PANE);
        register(&mut f, "a", "core.chat");
        register(&mut f, "b", "core.chat");
        let before = f.mock.calls().len();
        f.sync_windows(&panes, windows(look(100)), PANE);
        f.sync_windows(&panes, windows(look(100)), PANE);
        let (a, b) = (f.view_of("a"), f.view_of("b"));
        assert!(
            frames_to(&f, a, before).is_empty(),
            "the main window kept its look"
        );
        let theme = worn(&look(100))[..1].to_vec();
        assert_eq!(
            frames_to(&f, b, before),
            theme,
            "once, only the theme changed"
        );
        assert_eq!(recoloured(&f, before), [(b, colour(100))]);
    }

    fn the_shell_s_keyboard_goes_to_the_key_window() {
        let mut f = fixture();
        let panes = [instance("a", "core.chat"), instance("b", "core.chat")];
        let main_key = vec![window(WINDOW, &["a"]), window(FLOAT, &["b"])];
        f.sync_windows(&panes, main_key, (Some("a"), Keyboard::Pane));
        let float_key = vec![window(FLOAT, &["b"]), window(WINDOW, &["a"])];
        f.sync_windows(&panes, float_key, (Some("b"), Keyboard::Shell));
        let before = f.mock.calls().len();
        f.host.apply_keyboard().unwrap();
        let handed: Vec<Call> = f.mock.calls().split_off(before);
        assert_eq!(handed, [Call::FocusParent { id: f.view_of("b") }]);
    }

    fn a_frozen_page_and_a_page_s_menu_are_told_apart_by_their_window() {
        let mut f = fixture();
        let panes = [instance("a", "core.chat"), instance("b", "core.chat")];
        let everything = Overlays {
            covered: Covered::Everything,
            ..Overlays::default()
        };
        let covered = vec![
            window(WINDOW, &["a"]),
            window(FLOAT, &["b"]).with_overlays(everything),
        ];
        f.sync_windows(&panes, covered, PANE);
        f.freeze_covered();
        let frozen: Vec<(PaneId, ParentWindow)> = f
            .host
            .frozen_pages()
            .into_iter()
            .map(|page| (page.at.pane, page.window))
            .collect();
        assert_eq!(
            frozen,
            [(pane("b"), FLOAT)],
            "only the covered window froze"
        );
        let windows = ["a", "b", "none"].map(|id| f.host.window_of(&pane(id)));
        assert_eq!(windows, [Some(WINDOW), Some(FLOAT), None]);
    }

    fn a_view_that_cannot_leave_a_window_the_shell_stops_listing_is_let_go() {
        let mut f = fixture();
        let panes = [instance("a", "core.chat"), instance("b", "core.term")];
        f.sync_windows(
            &panes,
            vec![window(WINDOW, &["a"]), window(FLOAT, &["b"])],
            PANE,
        );
        register(&mut f, "a", "core.chat");
        register(&mut f, "b", "core.term");
        let b = f.view_of("b");
        f.mock.fail_next_reparent();
        let layout = f.layout.clone();
        let main = LayoutSnapshot::from_layout(&layout, window(WINDOW, &["a"]));
        let report = f.host.sync(&main.with_keyboard(Keyboard::Pane));
        assert!(report.failure.is_some(), "the refused move is reported");
        assert!(!f.mock.live_views().contains(&b), "b went with its window");
        assert_eq!(f.host.window_of(&pane("b")), None, "and holds no window");
    }

    fn panel() -> SidebarPanel {
        SidebarPanel {
            extension: "git".into(),
            panel: "changes".into(),
            entry: "ui/changes.html".into(),
            thread_id: None,
            folder_id: None,
            window: None,
        }
    }

    fn column(
        f: &mut Fixture,
        panel: Option<SidebarPanel>,
        look: WindowLook,
    ) {
        let shown = panel
            .map(|panel| VisiblePane::sidebar(panel, bounds(), webview::Corners::default()))
            .transpose()
            .unwrap();
        let main = PaneWindow::new(WINDOW, shown.into_iter().collect()).with_look(look);
        f.sync_windows(&[], vec![main], PANE);
    }

    #[derive(Clone, Copy)]
    enum Start {
        Unmounted,
        Mounted,
    }

    type PanelCase = (&'static str, Start, Option<Color>, &'static [u8]);

    const PANEL_CASES: [PanelCase; 2] = [
        (
            "born under a known colour",
            Start::Unmounted,
            Some(colour(20)),
            &[],
        ),
        ("live when the colour arrives", Start::Mounted, None, &[20]),
    ];

    fn shown_in_the_column(start: Start) -> Fixture {
        let mut f = fixture();
        let dressed = WindowLook {
            background: Some(colour(250)),
            sidebar_background: Some(colour(20)),
            ..WindowLook::default()
        };
        let first = matches!(start, Start::Mounted).then(panel);
        if first.is_some() {
            column(&mut f, first.clone(), WindowLook::default());
        }
        column(&mut f, first, dressed.clone());
        column(&mut f, Some(panel()), dressed);
        f
    }

    fn a_sidebar_panel_s_view_stands_in_the_colour_of_the_column() {
        for (name, start, born, repainted) in PANEL_CASES {
            let f = shown_in_the_column(start);
            let painted = recoloured(&f, 0).into_iter().map(|(_, color)| color);
            let repainted: Vec<Color> = repainted.iter().copied().map(colour).collect();
            let painted = (born_in(&f), painted.collect::<Vec<_>>());
            assert_eq!(painted, (vec![born], repainted), "{name}");
        }
    }

    const fn colour(shade: u8) -> Color {
        Color {
            red: shade,
            green: shade,
            blue: shade,
            alpha: 255,
        }
    }

    const CASES: &[fn()] = &[
        a_page_in_a_tab_wears_the_theme_of_the_tabs_and_follows_it,
        a_sidebar_panel_s_view_stands_in_the_colour_of_the_column,
        each_window_shows_its_own_panes_and_neither_hides_the_other_s,
        a_view_that_cannot_leave_a_window_the_shell_stops_listing_is_let_go,
        a_page_moved_to_another_window_is_carried_over_live_and_placed_there,
        no_view_is_left_in_a_window_the_shell_stops_listing,
        a_page_wears_the_look_of_the_window_it_is_in_and_changes_it_when_moved,
        a_window_s_new_look_reaches_only_its_own_pages_once,
        the_shell_s_keyboard_goes_to_the_key_window,
        a_frozen_page_and_a_page_s_menu_are_told_apart_by_their_window,
    ];

    #[test]
    fn every_window_the_shell_lists_is_served_on_its_own() {
        for case in CASES {
            case();
        }
    }
}
