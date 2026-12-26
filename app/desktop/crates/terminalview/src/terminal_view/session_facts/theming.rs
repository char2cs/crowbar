use gpui::Context;
use terminal::ClientMessage;

use crate::paint_inputs::{hex_text, is_dark, terminal_config, terminal_palette};
use crate::terminal_view::TerminalView;

impl TerminalView {
    pub(crate) fn watch_theme(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let subscription = cx.observe_global::<ui::Themes>(Self::retheme);
        self.subscriptions.push(subscription);
    }

    fn retheme(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let config = terminal_config(&self.settings, cx);
        if *self.terminal.palette() == config.palette {
            return;
        }
        self.terminal.reconfigure(config);
        self.cache.clear();
        self.push_theme(cx);
        cx.notify();
    }

    pub(crate) fn push_theme(
        &self,
        cx: &gpui::App,
    ) {
        let palette = terminal_palette(cx);
        self.send(ClientMessage::Theme {
            background: hex_text(palette.background),
            foreground: hex_text(palette.foreground),
            dark: is_dark(cx),
        });
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, rgba};
    use ui::{Appearance, SpaceLook, SpaceTint, Theme, ThemeMode};

    use super::*;
    use crate::test_support::{Harness, open, sent};

    fn themes_sent(harness: &Harness) -> usize {
        let theme = |message: &ClientMessage| matches!(message, ClientMessage::Theme { .. });
        sent(harness)
            .iter()
            .filter(|message| theme(message))
            .count()
    }

    #[gpui::test]
    fn only_a_theme_that_changes_its_colours_reaches_the_terminal(cx: &mut TestAppContext) {
        let (harness, cx) = open(cx);
        cx.update(|_, cx| Theme::app(cx).with_mode(ThemeMode::Light).install(cx));
        cx.run_until_parked();
        themes_sent(&harness);
        let tint = SpaceTint::of(rgba(0x3366_99ff), Appearance::Dark).with_pane_alpha(0.5);
        cx.update(|window, cx| {
            Theme::wear(window.window_handle().window_id(), SpaceLook::new(tint), cx);
        });
        cx.run_until_parked();
        assert_eq!(themes_sent(&harness), 0, "a tint leaves its colours alone");
        cx.update(|_, cx| Theme::app(cx).with_mode(ThemeMode::Dark).install(cx));
        cx.run_until_parked();
        assert_eq!(themes_sent(&harness), 1, "dark mode does not");
    }
}
