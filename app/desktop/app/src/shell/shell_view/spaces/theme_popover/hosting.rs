use std::rc::Rc;

use gpui::{App, Context, Entity, Focusable as _, Window};
use gradient::SpaceTheme;
use sidebar::DockSide;
use sidebarview::Sidebar;
use themepicker::{PickerEvent, ThemePicker};
use ui::Portal;

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::sidebar::file_tree_flag::refusal;
use crate::shell::shell_view::spaces::theme_popover::{Close, ThemePopover};
use crate::shell::window::notice_key::NoticeKey;

fn close_in(
    shell: &Entity<ShellView>,
    window: &mut Window,
    cx: &mut App,
) {
    shell.update(cx, |shell, cx| shell.close_theme_popover(window, cx));
}

impl ShellView {
    pub(crate) fn toggle_theme_popover(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.theme_popover.is_some() {
            return self.close_theme_popover(window, cx);
        }
        self.theme_popover = self.open_theme_popover(window, cx);
        cx.notify();
    }

    pub(crate) fn theme_popover_layer(
        &self,
        cx: &Context<'_, Self>,
    ) -> Option<Portal> {
        let popover = self.theme_popover.as_ref()?;
        let side: DockSide = self.sidebar.read(cx).preferences().side;
        let shell = cx.entity();
        let close: Close = Rc::new(move |window, cx| close_in(&shell, window, cx));
        Some(popover.layer(side, close))
    }

    fn open_theme_popover(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<ThemePopover> {
        if self.modal_open(cx) {
            return None;
        }
        let space = self.data.active_project()?;
        let theme = store::space_theme(&self.settings_backend()?, &space);
        let editor = self.theme_editor(theme, window, cx);
        let changed = cx.subscribe_in(editor.picker(), window, |this, _, event, window, cx| {
            this.on_edited_theme(event, (window, cx));
        });
        let left = cx.observe_in(
            &self.sidebar,
            window,
            Self::close_theme_popover_of_left_space,
        );
        let back = window.focused(cx);
        window.focus(&editor.picker().focus_handle(cx), cx);
        Some(ThemePopover {
            space,
            editor,
            back,
            _changed: changed,
            _space: left,
        })
    }

    fn close_theme_popover(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(popover) = self.theme_popover.take() else {
            return;
        };
        let picker = popover.editor.picker().read(cx);
        self.theme_memory.picker = picker.memory();
        let held = picker.unsaved().cloned();
        if let Some(theme) = held {
            self.keep_theme(&popover.space, &theme, cx);
        }
        let focus = popover.editor.picker().focus_handle(cx);
        if focus.contains_focused(window, cx) {
            window.focus(popover.back.as_ref().unwrap_or(&self.focus), cx);
        }
        cx.notify();
    }

    pub(crate) fn close_theme_popover_under_a_modal(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.modal_open(cx) {
            self.close_theme_popover(window, cx);
        }
    }

    fn close_theme_popover_of_left_space(
        &mut self,
        _: Entity<Sidebar>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let active = self.data.active_project();
        let edited = self.theme_popover.as_ref().map(|popover| &popover.space);
        if edited.is_some() && edited != active.as_ref() {
            self.close_theme_popover(window, cx);
        }
    }

    pub(crate) fn popover_picker(
        &self,
        active: Option<&str>,
    ) -> Option<&Entity<ThemePicker>> {
        let shown = |popover: &&ThemePopover| Some(popover.space.as_str()) == active;
        let popover = self.theme_popover.as_ref().filter(shown)?;
        Some(popover.editor.picker())
    }

    fn on_edited_theme(
        &mut self,
        event: &PickerEvent,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) {
        let space = self.theme_popover.as_ref().map(|open| open.space.clone());
        match (event, space) {
            (PickerEvent::Previewed(_), Some(_)) => self.apply_space_theme(cx),
            (PickerEvent::Changed(theme), Some(space)) => self.keep_theme(&space, theme, cx),
            (PickerEvent::Dismissed, _) => self.close_theme_popover(window, cx),
            _ => {},
        }
    }

    fn keep_theme(
        &mut self,
        space: &str,
        theme: &SpaceTheme,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(settings) = self.settings_backend() else {
            return;
        };
        if let Err(error) = store::save_space_theme(&settings, space, theme) {
            self.show_notice(NoticeKey::Command, refusal(&error), cx);
        }
        self.apply_space_theme(cx);
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{
        Bounds, Context, FocusHandle, Hsla, Modifiers, MouseButton, Pixels, Point, ScrollDelta,
        ScrollEvent, ScrollSource, TestAppContext, TouchPhase, Window, point, px,
    };
    use gradient::{CustomColor, Rgb, SpaceTheme};
    use settings::{Key, Read as _, Value};
    use sidebar::{Command, DockSide, ProjectId, Sink as _};
    use store::SettingsAdapter;
    use ui::{Surface, Theme, ThemeMode, Vibrancy};

    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::tests::{Opened, open_started_shell};
    use crate::test_support::{CannedColors, RecordingHaptics};

    const ANSWER: [u8; 3] = [18, 52, 86];
    const ANSWER_HEX: &str = "#123456";
    const ZEN_FLOOR: f64 = 0.3;

    struct Rig {
        opened: Opened,
        haptics: Rc<RecordingHaptics>,
        colors: Rc<CannedColors>,
    }

    fn rig(cx: &mut TestAppContext) -> Rig {
        let mut opened = open_started_shell(cx);
        let haptics = Rc::new(RecordingHaptics::default());
        let colors = Rc::new(CannedColors::answering(Rgb::from(ANSWER)));
        let (ticking, choosing) = (Rc::clone(&haptics), Rc::clone(&colors));
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.ports.haptics = ticking;
            shell.ports.colors = choosing;
        });
        Rig {
            opened,
            haptics,
            colors,
        }
    }

    fn spaces(cx: &mut TestAppContext) -> Rig {
        let mut rig = rig(cx);
        rig.opened.shell.update(&mut rig.opened.window, |shell, _| {
            shell.data.list_projects(&["a", "b"]);
        });
        rig.opened.window.run_until_parked();
        rig
    }

    fn ask_to_edit(
        shell: &mut ShellView,
        window: &mut Window,
        cx: &mut Context<'_, ShellView>,
    ) {
        shell.on_sidebar_command(&Command::EditTheme, window, cx);
    }

    fn settings_of(
        shell: &mut ShellView,
        _: &mut Context<'_, ShellView>,
    ) -> SettingsAdapter {
        shell.settings_backend().expect("settings")
    }

    fn mode_written(
        shell: &mut ShellView,
        cx: &mut Context<'_, ShellView>,
    ) -> (Option<Value>, ThemeMode) {
        let stored = settings_of(shell, cx).get(&Key::new("themeMode"));
        (stored, Theme::of(cx).mode())
    }

    impl Rig {
        fn edit_theme(&mut self) {
            self.opened
                .shell
                .update_in(&mut self.opened.window, ask_to_edit);
            self.opened.window.run_until_parked();
        }

        fn card(&mut self) -> Option<Bounds<Pixels>> {
            self.opened.window.debug_bounds("theme-card")
        }

        fn click_at(
            &mut self,
            at: Point<Pixels>,
        ) {
            self.opened.window.simulate_click(at, Modifiers::none());
            self.opened.window.run_until_parked();
        }

        fn bounds(
            &mut self,
            selector: &'static str,
        ) -> Bounds<Pixels> {
            self.opened.window.debug_bounds(selector).expect(selector)
        }

        fn click(
            &mut self,
            selector: &'static str,
        ) {
            let at = self.bounds(selector).center();
            self.click_at(at);
        }

        fn place_a_dot(&mut self) {
            let field = self.bounds("theme-field");
            self.click_at(field.origin + point(px(300.0), px(171.0)));
        }

        fn in_field(
            &mut self,
            x: f32,
            y: f32,
        ) -> Point<Pixels> {
            self.bounds("theme-field").origin + point(px(x), px(y))
        }

        fn drag(
            &mut self,
            from: Point<Pixels>,
            to: Point<Pixels>,
        ) {
            let none = Modifiers::none();
            self.opened
                .window
                .simulate_mouse_down(from, MouseButton::Left, none);
            self.opened
                .window
                .simulate_mouse_move(to, MouseButton::Left, none);
            self.opened.window.run_until_parked();
        }

        fn let_go(
            &mut self,
            at: Point<Pixels>,
        ) {
            self.opened
                .window
                .simulate_mouse_up(at, MouseButton::Left, Modifiers::none());
            self.opened.window.run_until_parked();
        }

        fn theme_pushes(&self) -> usize {
            let calls = self.opened.mock.calls();
            let themed = |call: &&webview::Call| matches!(call, webview::Call::Eval { script, .. } if script.contains("sidebar-count-added"));
            calls.iter().filter(themed).count()
        }

        fn saved(
            &mut self,
            space: &str,
        ) -> SpaceTheme {
            let settings = self
                .opened
                .shell
                .update(&mut self.opened.window, settings_of);
            store::space_theme(&settings, space)
        }

        fn primary(&mut self) -> Hsla {
            self.opened
                .window
                .update(|_, cx| Theme::of(cx).palette(Surface::Window).primary())
        }

        fn select(
            &mut self,
            space: &str,
        ) {
            let select = Command::SelectProject(ProjectId::from(space));
            let commands = self
                .opened
                .shell
                .read_with(&self.opened.window, |shell, _| shell.data.commands());
            commands.dispatch(select).expect("selected");
            self.opened.window.run_until_parked();
        }
    }

    #[gpui::test]
    fn edit_theme_opens_the_editor_and_again_closes_it(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        assert_eq!(rig.card(), None, "closed at first");
        rig.edit_theme();
        assert!(rig.card().is_some(), "opened");
        rig.edit_theme();
        assert_eq!(rig.card(), None, "closed again");
    }

    #[gpui::test]
    fn a_click_outside_or_escape_closes_it(cx: &mut TestAppContext) {
        const CASES: &[fn(&mut Rig)] = &[
            |rig| rig.click_at(point(px(600.0), px(4.0))),
            |rig| {
                rig.opened.window.simulate_keystrokes("escape");
                rig.opened.window.run_until_parked();
            },
        ];
        let mut rig = spaces(cx);
        for close in CASES {
            rig.edit_theme();
            close(&mut rig);
            assert_eq!(rig.card(), None);
        }
    }

    #[gpui::test]
    fn escape_in_one_of_its_fields_closes_it(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        rig.edit_theme();
        rig.click("theme-custom-opacity");
        rig.opened.window.simulate_keystrokes("escape");
        rig.opened.window.run_until_parked();
        assert_eq!(rig.card(), None);
    }

    fn on_the_settings_search(rig: &mut Rig) -> FocusHandle {
        let shell = rig.opened.shell.clone();
        shell.update_in(&mut rig.opened.window, |shell, window, cx| {
            shell.show_settings(window, cx);
        });
        rig.opened.window.run_until_parked();
        let held = rig.opened.window.update(|window, cx| window.focused(cx));
        held.expect("the search holds the keyboard")
    }

    #[gpui::test]
    fn the_keyboard_is_the_editor_s_while_it_is_open_and_then_goes_back(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        let held = on_the_settings_search(&mut rig);
        rig.edit_theme();
        let kept = rig
            .opened
            .window
            .update(|window, _| held.is_focused(window));
        assert!(!kept, "the editor takes the keyboard");
        rig.opened.window.simulate_keystrokes("escape");
        rig.opened.window.run_until_parked();
        let back = rig
            .opened
            .window
            .update(|window, _| held.is_focused(window));
        assert!(back, "it goes back");
    }

    #[gpui::test]
    fn a_press_inside_the_editor_keeps_it_open(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        rig.edit_theme();
        let card = rig.card().expect("opened");
        rig.click_at(card.origin + point(px(4.0), px(4.0)));
        assert!(rig.card().is_some(), "still open");
    }

    #[gpui::test]
    fn an_edit_is_saved_to_the_space_and_repaints_it(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        let before = rig.primary();
        rig.edit_theme();
        rig.place_a_dot();
        assert_eq!(rig.saved("a").field().dots().len(), 1, "saved");
        assert_eq!(rig.saved("b"), SpaceTheme::default(), "only this space");
        assert_ne!(rig.primary(), before, "repainted");
    }

    #[gpui::test]
    fn switching_space_closes_the_editor_without_touching_the_new_space(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        rig.edit_theme();
        rig.select("b");
        assert_eq!(rig.card(), None, "closed");
        assert_eq!(rig.saved("b"), SpaceTheme::default(), "untouched");
        rig.edit_theme();
        assert!(rig.card().is_some(), "opens for the new space");
    }

    #[gpui::test]
    fn a_scheme_button_writes_theme_mode(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        rig.edit_theme();
        rig.click("theme-scheme-dark");
        let (stored, mode) = rig
            .opened
            .shell
            .update(&mut rig.opened.window, mode_written);
        assert_eq!(stored, Some(Value::Text("dark".into())), "written");
        assert_eq!(mode, ThemeMode::Dark, "the appearance follows");
    }

    #[gpui::test]
    fn a_tick_event_reaches_the_haptics_port(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        rig.edit_theme();
        rig.place_a_dot();
        assert_eq!(rig.haptics.ticks(), 0, "placing a dot is silent");
        rig.click("theme-slider");
        assert_eq!(rig.haptics.ticks(), 1);
    }

    #[gpui::test]
    fn reopening_remembers_the_tenth_last_ticked(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        rig.edit_theme();
        rig.place_a_dot();
        rig.click("theme-slider");
        assert_eq!(rig.haptics.ticks(), 1);
        rig.edit_theme();
        rig.edit_theme();
        rig.click("theme-thumb");
        rig.opened.window.simulate_keystrokes("right");
        rig.opened.window.run_until_parked();
        assert_eq!(rig.haptics.ticks(), 1, "the same tenth");
    }

    #[gpui::test]
    fn a_see_through_window_s_slider_starts_at_zen_s_floor(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        let see_through = Theme::default().with_vibrancy(Vibrancy::Translucent);
        rig.opened.window.update(|_, cx| see_through.install(cx));
        rig.edit_theme();
        rig.place_a_dot();
        let slider = rig.bounds("theme-slider");
        rig.click_at(point(slider.left() + px(1.0), slider.center().y));
        let opacity = rig.saved("a").opacity();
        assert!((opacity - ZEN_FLOOR).abs() < 1e-9, "{opacity}");
    }

    // PLATFORM: macos asks its colour chooser; elsewhere the picker takes a hex value.
    fn choose_the_colour(rig: &mut Rig) {
        if cfg!(target_os = "macos") {
            rig.click("theme-custom-swatch");
            assert_eq!(rig.colors.asked(), [Rgb::from([0, 0, 0])], "asked");
            return;
        }
        rig.click("theme-custom-hex");
        rig.opened.window.simulate_input(ANSWER_HEX);
        assert_eq!(rig.colors.asked(), [], "no chooser to ask");
    }

    #[gpui::test]
    fn a_chosen_colour_reaches_the_picker(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        rig.edit_theme();
        choose_the_colour(&mut rig);
        rig.click("theme-custom-add");
        let saved = rig.saved("a");
        let added = saved.custom().first().expect("a custom colour").color();
        assert_eq!(added.channels(), ANSWER.map(f64::from));
    }

    #[gpui::test]
    fn closing_the_editor_closes_the_colour_chooser(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        rig.edit_theme();
        assert_eq!(rig.colors.dismissed(), 0, "kept while open");
        rig.edit_theme();
        assert_eq!(rig.colors.dismissed(), 1);
    }

    fn save_colors(
        rig: &mut Rig,
        count: u8,
    ) {
        let mut theme = SpaceTheme::default();
        (0..count)
            .filter_map(|shade| CustomColor::parse(&format!("#{shade:02x}{shade:02x}00"), 1.0))
            .for_each(|color| theme.add_custom(color));
        rig.opened.shell.update(&mut rig.opened.window, |shell, _| {
            let settings = shell.settings_backend().expect("settings");
            store::save_space_theme(&settings, "a", &theme).expect("saved");
        });
    }

    #[gpui::test]
    fn many_custom_colours_scroll_inside_a_card_that_fits_the_window(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        save_colors(&mut rig, 40);
        rig.edit_theme();
        let card = rig.card().expect("opened");
        let (field, list) = (rig.bounds("theme-field"), rig.bounds("theme-custom-list"));
        assert!(card.top() >= px(0.0), "on screen: {card:?}");
        assert!(list.bottom() <= card.bottom(), "inside: {list:?} {card:?}");
        assert_eq!(field.size.height, field.size.width, "the field is whole");
        let last = rig.bounds("theme-custom-row-39");
        let delta = ScrollDelta::Pixels(point(px(0.0), px(-2000.0)));
        rig.opened.window.simulate_event(ScrollEvent {
            position: list.center(),
            delta,
            modifiers: Modifiers::none(),
            touch_phase: TouchPhase::Moved,
            source: ScrollSource::Pointer,
        });
        rig.opened.window.run_until_parked();
        assert!(
            rig.bounds("theme-custom-row-39").top() < last.top(),
            "scrolls"
        );
    }

    fn pair_a_host(rig: &mut Rig) {
        rig.opened
            .shell
            .update_in(&mut rig.opened.window, ShellView::show_pairing);
        rig.opened.window.run_until_parked();
    }

    fn is_open(rig: &Rig) -> bool {
        let open = |shell: &ShellView, _: &gpui::App| shell.theme_popover.is_some();
        rig.opened.shell.read_with(&rig.opened.window, open)
    }

    #[gpui::test]
    fn a_modal_closes_it_with_the_colour_chooser_and_keeps_it_shut(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        rig.edit_theme();
        pair_a_host(&mut rig);
        assert!(!is_open(&rig), "closed, not hidden");
        assert_eq!(rig.colors.dismissed(), 1, "with its chooser");
        rig.edit_theme();
        assert!(!is_open(&rig), "not opened under a modal");
    }

    #[gpui::test]
    fn it_hugs_the_sidebar_s_side(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        let window = rig.opened.window.update(|window, _| window.viewport_size());
        rig.edit_theme();
        let left = rig.card().expect("opened");
        assert_eq!(left.left(), px(10.0), "left dock");
        assert_eq!(left.bottom(), window.height - px(52.0), "above the footer");
        let sidebar = rig
            .opened
            .shell
            .read_with(&rig.opened.window, |shell, _| shell.sidebar.clone());
        sidebar.update(&mut rig.opened.window, |sidebar, cx| {
            sidebar.dock_to(DockSide::Right, cx);
        });
        rig.opened.window.run_until_parked();
        let right = rig.card().expect("still open");
        assert_eq!(right.right(), window.width - px(10.0), "right dock");
    }

    #[gpui::test]
    fn a_drag_previews_and_saves_only_when_released(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        crate::shell::shell_view::tests::register_chat(&mut rig.opened);
        rig.edit_theme();
        rig.place_a_dot();
        let (placed, accent) = (rig.saved("a"), rig.primary());
        let sent = rig.theme_pushes();
        let (from, to) = (
            rig.bounds("theme-primary").center(),
            rig.in_field(60.0, 171.0),
        );
        rig.drag(from, to);
        assert_eq!(rig.saved("a"), placed, "nothing saved while dragging");
        assert_ne!(rig.primary(), accent, "the drag shows at once");
        assert_eq!(rig.theme_pushes(), sent, "web panes wait for the release");
        let previewed = rig.primary();
        rig.opened
            .shell
            .update_in(&mut rig.opened.window, ShellView::on_data_changed);
        assert_eq!(rig.primary(), previewed, "other changes keep the preview");
        rig.let_go(to);
        assert_ne!(rig.saved("a"), placed, "saved on release");
        assert!(rig.theme_pushes() > sent, "web panes follow");
    }

    #[gpui::test]
    fn closing_during_a_drag_keeps_what_was_shown(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        rig.edit_theme();
        rig.place_a_dot();
        let placed = rig.saved("a");
        let (from, to) = (
            rig.bounds("theme-primary").center(),
            rig.in_field(60.0, 171.0),
        );
        rig.drag(from, to);
        rig.edit_theme();
        assert_ne!(rig.saved("a"), placed);
    }

    #[gpui::test]
    fn with_no_space_edit_theme_does_nothing(cx: &mut TestAppContext) {
        let mut rig = rig(cx);
        rig.edit_theme();
        assert_eq!(rig.card(), None);
    }
}
