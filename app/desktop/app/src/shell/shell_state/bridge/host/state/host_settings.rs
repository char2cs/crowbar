use crate::shell::inbox::signal::logged::emit;
use crate::shell::shell_state::ShellState;

use super::theme_event::ThemeEvent;
use crate::panes::surface::content::setting::pane_breakpoint;
use crate::panes::surface::content::setting::pane_theme;

impl ShellState {
    pub(crate) fn set_keybindings(
        &mut self,
        bindings: Vec<protocol::KeyBinding>,
    ) {
        if let Err(error) = self.host.set_keybindings(bindings) {
            tracing::warn!(%error, "pushing the keybindings to the panes failed");
        }
    }

    pub(crate) fn set_theme(
        &mut self,
        theme: ui::Theme,
    ) {
        let theme = theme.settled();
        let Some(tokens) = tokens_of(theme) else {
            return;
        };
        self.look.theme = Some(tokens);
        self.look.background = Some(pane_theme::surface_color(theme));
        let scheme = pane_theme::color_scheme(theme);
        if let Err(error) = self.host.desktop().draw_widgets_in(scheme) {
            emit(&ThemeEvent::Undrawn { error: &error });
        }
    }

    pub(crate) fn set_sidebar_ground(
        &mut self,
        ground: gpui::Rgba,
    ) {
        self.look.sidebar_background = Some(pane_theme::page_color(ground));
    }

    pub(crate) fn paint_sidebar_ground(
        &mut self,
        window: webview::ParentWindow,
    ) {
        let ground = self.look.sidebar_background;
        if let Err(error) = self.host.paint_sidebar(window, ground) {
            tracing::warn!(%error, "the sidebar pages did not take the ground");
        }
    }

    pub(crate) fn set_window_width(
        &mut self,
        width: f32,
    ) {
        self.look.breakpoints = Some(cleared_by(width));
    }

    pub(crate) fn set_pane_settings(
        &mut self,
        values: protocol::SettingValues,
    ) {
        if let Err(error) = self.host.set_settings(values) {
            tracing::warn!(%error, "sending the settings to panes failed");
        }
    }
}

pub(crate) fn window_look(
    theme: ui::Theme,
    width: f32,
) -> panehost::WindowLook {
    let theme = theme.settled();
    panehost::WindowLook {
        theme: tokens_of(theme),
        background: Some(pane_theme::surface_color(theme)),
        sidebar_background: None,
        breakpoints: Some(cleared_by(width)),
    }
}

fn tokens_of(theme: ui::Theme) -> Option<protocol::ThemeTokens> {
    pane_theme::tokens_of(theme)
        .inspect_err(|error| emit(&ThemeEvent::Undescribed { error }))
        .ok()
}

fn cleared_by(width: f32) -> Vec<protocol::Breakpoint> {
    ui::Breakpoint::cleared_by(width)
        .into_iter()
        .map(pane_breakpoint::wire_breakpoint)
        .collect()
}

#[cfg(test)]
mod tests {
    use crate::system::test_support::{resync, shell_rig, synced_chat};

    #[test]
    fn a_mounted_pane_learns_the_breakpoints_the_window_width_clears() {
        let mut rig = shell_rig();
        let pane = synced_chat(&mut rig);
        let register = protocol::PaneFrame::Register {
            type_id: crate::panes::surface::kinds::core::core_panes::chat_type().unwrap(),
            sdk: protocol::SDK_VERSION,
        };
        let text = protocol::encode(&register).unwrap();
        rig.shell.handle_ipc(panehost::IpcMessage { pane, text });
        rig.shell.set_window_width(1100.0);
        resync(&mut rig);
        let frame = r#"{\"sdk\":1,\"kind\":\"breakpoints\",\"cleared\":[\"sm\",\"md\",\"lg\"]}"#;
        let told = rig.mock.calls().into_iter().any(|call| match call {
            webview::Call::Eval { script, .. } => script.contains(frame),
            _ => false,
        });
        assert!(told, "{:?}", rig.mock.calls());
    }

    #[test]
    fn a_theme_change_recolours_the_live_pane_views() {
        let mut rig = shell_rig();
        synced_chat(&mut rig);
        let theme = ui::Theme::default();
        rig.shell.set_theme(theme);
        resync(&mut rig);
        let painted: Vec<_> = rig
            .mock
            .calls()
            .into_iter()
            .filter_map(|call| match call {
                webview::Call::SetBackground { color, .. } => Some(color),
                _ => None,
            })
            .collect();
        assert_eq!(
            painted,
            vec![crate::panes::surface::content::setting::pane_theme::surface_color(theme)]
        );
    }
}
