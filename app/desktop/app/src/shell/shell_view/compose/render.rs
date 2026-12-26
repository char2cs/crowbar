use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;
use crate::shell::window::frame::traffic_lights;
use gpui::Context;
use gpui::InteractiveElement;
use gpui::IntoElement;
use gpui::MouseButton;
use gpui::ParentElement;
use gpui::Render;
use gpui::Styled;
use gpui::Window;
use gpui::div;
use ui::Theme;

impl Render for ShellView {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        window.set_rem_size(Theme::of(window, cx).rem_size());
        self.readout.paint();
        let header = self.sidebar.read(cx).header_shift(window, cx);
        traffic_lights::follow(window, cx, header);
        let gated = self.gated(cx);
        let arrived = self.first_run.shell_alpha(window, cx);
        let sidebar = (!gated).then(|| {
            div()
                .size_full()
                .opacity(arrived)
                .debug_selector(|| "shell-sidebar".into())
                .child(self.sidebar.clone())
        });
        div()
            .size_full()
            .text_color(Theme::of(window, cx).ink())
            .track_focus(&self.focus)
            .on_key_down(cx.listener(Self::on_key_down))
            .capture_any_mouse_down(cx.listener(Self::on_shell_pressed))
            .on_mouse_up(MouseButton::Left, cx.listener(Self::on_shell_released))
            .on_mouse_up(MouseButton::Right, cx.listener(Self::on_shell_released))
            .relative()
            .child(self.backdrop.clone())
            .child(ui::hear())
            .children(gated.then(|| self.pane_area.frozen.clone()))
            .children(sidebar)
            .children(self.theme_popover_layer(cx))
            .children(self.floating(Seat::Main, cx))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use ui::Theme;

    use super::*;
    use crate::shell::ports::file::preferences_store::PreferencesStore as _;
    use crate::shell::shell_view::test_support::{
        SPACE, open_shell, open_shell_unsettled, open_started_shell, ready, shell_rig, start,
    };

    fn solid_fills_at(
        window: &mut Window,
        (x, y): (f32, f32),
    ) -> Vec<f32> {
        let scale = window.scale_factor();
        let at = gpui::point(gpui::px(x).scale(scale), gpui::px(y).scale(scale));
        window
            .painted_quads()
            .into_iter()
            .filter(|quad| {
                quad.bounds
                    .intersect(&quad.content_mask.bounds)
                    .contains(&at)
            })
            .filter_map(|quad| quad.background.as_solid())
            .map(|fill| fill.a)
            .filter(|alpha| *alpha > 0.0)
            .collect()
    }

    #[gpui::test]
    fn a_see_through_window_paints_nothing_solid_behind_its_sidebar_or_panes(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_started_shell(cx);
        let see_through = Theme::default()
            .with_mode(ui::ThemeMode::Dark)
            .with_vibrancy(ui::Vibrancy::Translucent);
        opened.window.update(|_, cx| see_through.install(cx));
        opened
            .shell
            .update(&mut opened.window, ShellView::apply_space_theme);
        opened.window.run_until_parked();
        let [sidebar, pane] = opened.window.update(|window, _| {
            let size = window.viewport_size();
            let (width, height) = (f32::from(size.width), f32::from(size.height));
            [(4.0, height - 4.0), (width * 0.75, height / 2.0)].map(|at| solid_fills_at(window, at))
        });
        for fills in [sidebar, pane] {
            assert!(!fills.is_empty(), "a wash is there");
            assert!(fills.iter().all(|alpha| *alpha < 1.0), "{fills:?}");
        }
    }

    #[gpui::test]
    fn a_halt_known_before_the_window_opens_covers_its_first_frame(cx: &mut TestAppContext) {
        let parts = shell_rig(cx).parts;
        let (_, window) = cx.add_window_view(move |window, cx| ShellView::new(parts, window, cx));
        assert!(
            window.debug_bounds("startup-why").is_some(),
            "the launch failed before the window"
        );
    }

    #[gpui::test]
    fn the_sidebar_waits_behind_the_starting_screen_and_behind_first_run(cx: &mut TestAppContext) {
        let mut opened = open_shell_unsettled(cx);
        assert_eq!(opened.window.debug_bounds("shell-sidebar"), None, "gated");
        start(&mut opened);
        let sidebar = opened.window.debug_bounds("shell-sidebar");
        assert!(sidebar.is_some(), "started");
        opened.shell.update_in(&mut opened.window, |shell, _, cx| {
            shell.stage_first_run(cx);
        });
        opened.window.run_until_parked();
        assert_eq!(
            opened.window.debug_bounds("shell-sidebar"),
            None,
            "first run"
        );
    }

    #[gpui::test]
    fn the_logo_stays_over_a_ready_daemon_until_the_space_list_arrives(cx: &mut TestAppContext) {
        let mut opened = open_shell_unsettled(cx);
        ready(&mut opened);
        assert!(opened.window.debug_bounds("startup-logo").is_some(), "logo");
        assert_eq!(opened.window.debug_bounds("shell-sidebar"), None, "gated");
        opened.shell.update_in(&mut opened.window, |shell, _, cx| {
            shell.data.list_projects(&[SPACE]);
            shell.update_landing(cx);
        });
        opened.window.run_until_parked();
        assert_eq!(opened.window.debug_bounds("startup-logo"), None, "gone");
        assert!(opened.window.debug_bounds("shell-sidebar").is_some());
    }

    #[gpui::test]
    fn hiding_the_sidebar_is_kept_by_the_shells_own_preferences_store(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell
                    .sidebar
                    .update(cx, |sidebar, cx| sidebar.toggle(window, cx));
            });
        opened.window.run_until_parked();
        let kept = opened.preferences.load().unwrap().panel().visibility();
        assert_eq!(kept, ::sidebar::Visibility::Closed);
    }
}
