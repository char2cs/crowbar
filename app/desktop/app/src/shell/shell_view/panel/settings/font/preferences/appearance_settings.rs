use gpui::Context;
use settings::{Change, Follow as _, Key, LookChoice, Read as _};
use ui::{Preferred, Theme};

use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::inbox::signal::logged;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::compose::assembly::wiring::tabs::tab_strip::TAB_LIST_SCOPE;
use crate::shell::shell_view::panel::navigation::sidebar::panel::sidebar_position::SIDEBAR_POSITION;
use crate::shell::shell_view::panel::settings::font::preferences::editor_preferences::{
    self, editor_settings,
};
use crate::shell::shell_view::panel::settings::font::preferences::terminal_preferences::{
    KEYS, terminal_settings,
};
use crate::shell::shell_view::panel::settings::tab::readout::BUILD_READOUT;

fn is_appearance(key: &Key) -> bool {
    [SIDEBAR_POSITION, TAB_LIST_SCOPE, BUILD_READOUT].contains(&key.as_str())
        || LookChoice::KEYS.contains(&key.as_str())
        || KEYS.contains(&key.as_str())
        || editor_preferences::KEYS.contains(&key.as_str())
}

fn notify_when_appearance_moves(
    requests: &async_channel::Sender<ShellRequest>,
    change: &Change,
) {
    let moved = matches!(change, Change::Setting(key, _) if is_appearance(key));
    if moved && requests.try_send(ShellRequest::AppearanceChanged).is_err() {
        logged::emit(
            &crate::shell::shell_view::panel::settings::pane::change_unseen_event::ChangeUnseenEvent::Appearance,
        );
    }
}

impl ShellView {
    pub(crate) fn follow_system_appearance(
        &mut self,
        appearance: gpui::WindowAppearance,
        cx: &mut Context<'_, Self>,
    ) {
        let system = ui::Appearance::from(appearance);
        Theme::app(cx).with_system(system).install(cx);
        self.apply_appearance(cx);
    }

    pub(crate) fn watch_appearance(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(backend) = self.settings_backend() else {
            return;
        };
        let requests = self.requests.clone();
        self.watches.appearance =
            Some(backend.subscribe(std::rc::Rc::new(move |change: &Change| {
                notify_when_appearance_moves(&requests, change);
            })));
        self.apply_appearance(cx);
    }

    pub(crate) fn apply_appearance(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(backend) = self.settings_backend() else {
            return;
        };
        let chosen = LookChoice::read(&backend);
        let preferred = Preferred {
            mode: chosen.mode.as_deref(),
            size: chosen.size,
            families: chosen.families.each_ref().map(Option::as_deref),
        };
        let theme = Theme::app(cx).preferring(preferred, &mut self.theme_memory.families);
        theme.install(cx);
        let terminal = terminal_settings(|key| backend.get(&Key::new(key)));
        self.source.native().terminals().apply(terminal, cx);
        editor_settings(|key| backend.get(&Key::new(key))).install(cx);
        self.apply_sidebar_position(cx);
        self.apply_readout(cx);
        self.separate_per_space();
        self.refresh(cx);
        self.apply_space_theme(cx);
    }
}

#[cfg(test)]
mod tests {
    use settings::Value;
    use ui::ThemeMode;

    use super::*;

    fn shown_after(
        opened: &mut crate::shell::shell_view::test_support::Opened,
        reported: gpui::WindowAppearance,
    ) -> ui::Appearance {
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.follow_system_appearance(reported, cx);
            Theme::app(cx).appearance()
        })
    }

    #[gpui::test]
    fn system_mode_follows_the_colour_scheme_the_window_reports(cx: &mut gpui::TestAppContext) {
        let mut opened = crate::shell::shell_view::test_support::open_shell(cx);
        let schemes = [
            (gpui::WindowAppearance::Dark, ui::Appearance::Dark),
            (gpui::WindowAppearance::Light, ui::Appearance::Light),
        ];
        for (reported, shown) in schemes {
            assert_eq!(shown_after(&mut opened, reported), shown, "{reported:?}");
        }
    }

    fn placed(cx: &mut gpui::TestAppContext) -> crate::shell::shell_view::test_support::Opened {
        let mut opened = crate::shell::shell_view::test_support::open_shell(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            shell.pane_area.placement = Some((
                webview::ParentWindow::X11(9),
                crate::shell::shell_view::test_support::PLACED,
            ));
            shell.sync(cx);
        });
        opened
    }

    fn last_widget_scheme(
        opened: &crate::shell::shell_view::test_support::Opened
    ) -> Option<webview::ColorScheme> {
        opened
            .mock
            .calls()
            .into_iter()
            .filter_map(|call| match call {
                webview::Call::DrawWidgetsIn { scheme } => Some(scheme),
                _ => None,
            })
            .next_back()
    }

    #[gpui::test]
    fn the_desktop_s_widgets_draw_in_the_shown_scheme_once_the_window_is_placed(
        cx: &mut gpui::TestAppContext
    ) {
        let mut opened = placed(cx);
        let shown = opened.shell.update(&mut opened.window, |shell, cx| {
            Theme::in_window(shell.pane_area.window.window_id(), cx)
        });
        assert_eq!(
            last_widget_scheme(&opened),
            Some(ideshell::color_scheme(shown))
        );
    }

    #[gpui::test]
    fn the_desktop_s_widgets_follow_a_desktop_colour_scheme_change_in_system_mode(
        cx: &mut gpui::TestAppContext
    ) {
        let mut opened = placed(cx);
        let schemes = [
            (gpui::WindowAppearance::Light, webview::ColorScheme::Light),
            (gpui::WindowAppearance::Dark, webview::ColorScheme::Dark),
        ];
        for (reported, drawn) in schemes {
            shown_after(&mut opened, reported);
            assert_eq!(last_widget_scheme(&opened), Some(drawn), "{reported:?}");
        }
    }

    #[gpui::test]
    fn the_desktop_s_widgets_follow_the_theme_mode_the_user_picks(cx: &mut gpui::TestAppContext) {
        let mut opened = placed(cx);
        opened.shell.update(&mut opened.window, |shell, cx| {
            Theme::app(cx).with_mode(ThemeMode::Light).install(cx);
            shell.refresh(cx);
        });
        assert_eq!(
            last_widget_scheme(&opened),
            Some(webview::ColorScheme::Light)
        );
    }

    fn native_text_and_row_after(
        opened: &mut crate::shell::shell_view::test_support::Opened,
        points: f64,
    ) -> (f32, f32) {
        use settings::Write as _;

        opened.shell.update(&mut opened.window, |shell, _| {
            let backend = shell.settings_backend().expect("settings");
            let stored = backend.set(&Key::new("uiFontSize"), Value::Number(points));
            stored.expect("stored");
        });
        opened.window.run_until_parked();
        let foot = format!(
            "foot-new-thread-{}",
            crate::shell::shell_view::test_support::SPACE
        );
        let row = opened.window.debug_bounds(foot.leak()).expect("the foot");
        let text = opened
            .window
            .update(|window, _| f32::from(window.rem_size()));
        (text, f32::from(row.size.height).round())
    }

    #[gpui::test]
    fn the_ui_font_size_reaches_native_text_and_the_rows_holding_it(cx: &mut gpui::TestAppContext) {
        let mut opened = crate::shell::shell_view::test_support::listed(cx);
        assert_eq!(native_text_and_row_after(&mut opened, 15.0), (16.0, 36.0));
        let (text, row) = native_text_and_row_after(&mut opened, 24.0);
        assert!((text - 25.6).abs() < 1e-3, "{text}");
        assert_eq!(row, 58.0);
    }
}
