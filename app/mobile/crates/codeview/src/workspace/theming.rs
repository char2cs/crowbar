use gpui::Context;
use terminalview::TerminalPanes;
use ui::{Theme, Themes};

use crate::look::faces::wear_in_kit;
use crate::workspace::Workspace;
use crate::workspace::part::choices::Choices;

impl Workspace {
    pub fn follow_choices(
        &mut self,
        choices: Choices,
        cx: &mut Context<'_, Self>,
    ) {
        self.choices = choices.wearing(Theme::app(cx));
        self.terminals.apply(self.choices.terminal.clone(), cx);
        self.choices.editor.install(cx);
        cx.notify();
    }

    pub(crate) fn dressed(
        choices: Choices,
        terminals: &TerminalPanes,
        cx: &mut Context<'_, Self>,
    ) -> Choices {
        cx.observe_global::<Themes>(Self::follow_theme).detach();
        wear_in_kit(cx);
        let choices = choices.wearing(Theme::app(cx));
        terminals.apply(choices.terminal.clone(), cx);
        choices
    }

    fn follow_theme(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        wear_in_kit(cx);
        if self.choices.terminal.font_family != Theme::app(cx).mono_family() {
            self.follow_choices(self.choices.clone(), cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use gpui_kit::component::Theme as KitTheme;

    use super::*;
    use crate::test_support::screen::Screen;

    fn wear(
        family: &'static str,
        cx: &mut gpui::App,
    ) {
        Theme::app(cx).with_mono_family(family).install(cx);
    }

    #[gpui::test]
    fn every_family_is_the_theme_s_and_follows_it(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for family in [ui::font::MONO_FAMILY, "Another Mono"] {
            screen.cx.update(|_, cx| wear(family, cx));
            screen.settle();
            let kit = screen.cx.update(|_, cx| KitTheme::global(cx).clone());
            assert_eq!(kit.mono_font_family, family);
            assert_eq!(screen.terminal_family(), family);
        }
    }

    #[gpui::test]
    fn a_family_of_the_settings_reaches_no_terminal(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        let mut choices = Choices::default();
        choices.terminal.font_family = "Not On This Phone".to_owned();
        choices.terminal.font_size = 20.0;
        screen.choose(choices);
        assert_eq!(screen.terminal_family(), ui::font::MONO_FAMILY);
    }
}
