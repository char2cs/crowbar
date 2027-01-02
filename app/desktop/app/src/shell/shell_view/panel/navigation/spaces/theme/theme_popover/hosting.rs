use std::rc::Rc;

use gpui::{App, Context, Entity, Focusable as _, Window};
use gradient::SpaceTheme;
use sidebar::{Command, DockSide, ProjectId, Sink as _};
use sidebarview::Sidebar;
use themepicker::{PickerEvent, ThemePicker};
use ui::{Portal, ToastKind};

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::panel::navigation::spaces::theme::theme_popover::{
    Close, ThemePopover,
};
use crate::shell::window::notice::notice_key::NoticeKey;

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
        &self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Option<ThemePopover> {
        if self.modal_open(cx) {
            return None;
        }
        let space = self.data.active_project()?;
        let theme = self.stored_theme(&space).read();
        let editor = self.theme_editor(theme, cx);
        let changed = cx.subscribe(&editor.picker, |this, _, event, cx| {
            this.on_edited_theme(event, cx);
        });
        let left = cx.observe_in(
            &self.sidebar,
            window,
            Self::close_theme_popover_of_left_space,
        );
        let back = window.focused(cx);
        window.focus(&editor.picker.focus_handle(cx), cx);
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
        let picker = popover.editor.picker.read(cx);
        self.theme_memory.picker = picker.memory();
        let held = picker.unsaved().cloned();
        if let Some(theme) = held {
            self.keep_theme(&popover.space, &theme, cx);
        }
        let focus = popover.editor.picker.focus_handle(cx);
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
        Some(&popover.editor.picker)
    }

    pub(crate) fn follow_received_theme(
        &self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(popover) = &self.theme_popover else {
            return;
        };
        let received = self.stored_theme(&popover.space).read();
        popover.editor.picker.update(cx, |picker, cx| {
            picker.follow(received, cx);
        });
    }

    fn on_edited_theme(
        &mut self,
        event: &PickerEvent,
        cx: &mut Context<'_, Self>,
    ) {
        let space = self.theme_popover.as_ref().map(|open| open.space.clone());
        match (event, space) {
            (PickerEvent::Previewed(_), Some(_)) => self.apply_space_theme(cx),
            (PickerEvent::Changed(theme), Some(space)) => self.keep_theme(&space, theme, cx),
            _ => {},
        }
    }

    fn send_theme(
        &self,
        space: &str,
        theme: &SpaceTheme,
    ) -> Result<(), sidebar::Error> {
        let theme = store::theme_text(theme)?;
        let project = ProjectId::from(space);
        let commands = self.data.commands(store::Follower::MAIN);
        commands.dispatch(Command::SetSpaceTheme { project, theme })
    }

    fn keep_theme(
        &mut self,
        space: &str,
        theme: &SpaceTheme,
        cx: &mut Context<'_, Self>,
    ) {
        if let Err(error) = self.send_theme(space, theme) {
            let notice = (ToastKind::Error, error.to_string());
            self.show_notice(NoticeKey::Command, notice, cx);
        }
        self.follow_received_theme(cx);
        self.apply_space_theme(cx);
    }
}

#[cfg(test)]
mod tests {

    use gpui::{FocusHandle, ScrollDelta, ScrollEvent, TestAppContext, point, px, size};
    use gradient::SpaceTheme;
    use settings::Value;
    use sidebar::DockSide;

    use ui::{Theme, ThemeMode, Vibrancy};

    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::panel::navigation::spaces::theme::theme_popover::test_support::{
        Rig, coloured, mode_written, refusing, rig, spaces,
    };
    use crate::shell::shell_view::test_support::{view_of, with_changes_panel};

    const ZEN_FLOOR: f64 = 0.3;

    #[gpui::test]
    fn edit_theme_opens_the_editor_and_again_closes_it(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        assert_eq!(rig.card(), None, "closed at first");
        rig.edit_theme();
        assert!(rig.card().is_some(), "opened");
        rig.edit_theme();
        assert_eq!(rig.card(), None, "closed again");
    }

    fn wheel(
        rig: &mut Rig,
        dy: f32,
    ) {
        let height = rig
            .opened
            .window
            .update(|window, _| window.viewport_size().height);
        let left = rig.card().expect("opened").left();
        rig.opened.window.simulate_event(ScrollEvent {
            position: point(left + px(4.0), height - px(60.0)),
            delta: ScrollDelta::Pixels(point(px(0.0), px(dy))),
            ..ScrollEvent::default()
        });
        rig.opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_short_window_scrolls_to_every_part_of_the_editor(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        rig.opened
            .window
            .simulate_resize(size(px(443.0), px(360.0)));
        rig.edit_theme();
        wheel(&mut rig, 2000.0);
        let top = rig.card().expect("opened").top();
        assert!(top >= px(10.0), "the top is reachable: {top:?}");
        wheel(&mut rig, -2000.0);
        let bottom = rig.card().expect("opened").bottom();
        assert!(
            bottom <= px(360.0 - 52.0),
            "the end is reachable: {bottom:?}"
        );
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
    fn a_modal_closes_it_and_keeps_it_shut(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        rig.edit_theme();
        pair_a_host(&mut rig);
        assert!(!is_open(&rig), "closed, not hidden");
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
    fn a_theme_from_another_device_is_drawn_and_shown_in_the_open_editor(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        let plain = rig.primary();
        rig.edit_theme();
        rig.receive("a", &coloured());
        assert_ne!(rig.primary(), plain, "drawn");
        assert!(rig.is_dotted(), "in the editor");
        rig.receive("a", &SpaceTheme::default());
        assert_eq!(rig.primary(), plain, "and back");
        assert!(!rig.is_dotted());
    }

    #[gpui::test]
    fn a_theme_the_computer_refuses_goes_back_with_a_message(cx: &mut TestAppContext) {
        let mut rig = refusing(cx);
        let (plain, said) = (rig.primary(), rig.notices());
        rig.edit_theme();
        rig.place_a_dot();
        assert_ne!(rig.primary(), plain, "shown at once");
        rig.hear_the_refusal();
        assert_eq!(rig.primary(), plain, "drawn as before");
        assert!(!rig.is_dotted(), "the editor too");
        assert_eq!(rig.notices(), said + 1, "with a message");
    }

    #[gpui::test]
    fn a_drag_previews_and_saves_only_when_released(cx: &mut TestAppContext) {
        let mut rig = spaces(cx);
        crate::shell::shell_view::test_support::register_chat(&mut rig.opened);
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
            .update(&mut rig.opened.window, ShellView::on_data_changed);
        assert_eq!(rig.primary(), previewed, "other changes keep the preview");
        rig.let_go(to);
        assert_ne!(rig.saved("a"), placed, "saved on release");
        assert!(rig.theme_pushes() > sent, "web panes follow");
    }

    fn background_of(
        rig: &Rig,
        view: webview::Id,
    ) -> Option<webview::Color> {
        let calls = rig.opened.mock.calls().into_iter().rev();
        let mut painted = calls.filter_map(|call| match call {
            webview::Call::Create { id, background, .. } if id == view => background,
            webview::Call::SetBackground { id, color } if id == view => Some(color),
            _ => None,
        });
        painted.next()
    }

    #[gpui::test]
    fn a_sidebar_panel_s_page_takes_the_dragged_ground_before_the_release(cx: &mut TestAppContext) {
        let (opened, panel) = with_changes_panel(cx);
        let mut rig = Rig {
            opened,
            haptics: std::rc::Rc::default(),
        };
        let view = view_of(&mut rig.opened, &panel);
        rig.edit_theme();
        rig.place_a_dot();
        let (placed, sent) = (background_of(&rig, view), rig.theme_pushes());
        let (from, to) = (
            rig.bounds("theme-primary").center(),
            rig.in_field(60.0, 171.0),
        );
        rig.drag(from, to);
        let dragged = background_of(&rig, view);
        assert_ne!(dragged, placed, "the page follows the drag");
        assert_eq!(rig.theme_pushes(), sent, "its tokens wait for the release");
        rig.let_go(to);
        assert_eq!(background_of(&rig, view), dragged, "and nothing jumps");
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
