use gpui::{Context, WindowId};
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
        window: WindowId,
        cx: &mut Context<'_, Self>,
    ) -> Choices {
        let follow = move |workspace: &mut Self, cx: &mut Context<'_, Self>| {
            workspace.follow_theme(window, cx);
        };
        cx.observe_global::<Themes>(follow).detach();
        wear_in_kit(cx);
        let choices = choices.wearing(Theme::app(cx));
        terminals.apply(choices.terminal.clone(), cx);
        choices.editor.install(cx);
        choices
    }

    fn follow_theme(
        &mut self,
        window: WindowId,
        cx: &mut Context<'_, Self>,
    ) {
        wear_in_kit(cx);
        self.dress(window, cx);
        if self.choices.terminal.font_family != Theme::app(cx).mono_family() {
            self.follow_choices(self.choices.clone(), cx);
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::{App, TestAppContext, Window, rgb};
    use gpui_kit::component::Theme as KitTheme;
    use ui::{Appearance, SpaceLook, SpaceTint, ThemeMode, Vibrancy};

    use super::*;
    use crate::test_support::screen::Screen;

    const BLUE: u32 = 0x0033_6699;

    fn wear(
        family: &'static str,
        cx: &mut App,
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

    type Change = fn(&Window, &mut App);

    fn wear_blue(
        window: &Window,
        cx: &mut App,
    ) {
        let tint = SpaceTint::of(rgb(BLUE), Appearance::Light);
        let own = window.window_handle().window_id();
        Theme::wear(own, SpaceLook::new(tint), cx);
    }

    #[gpui::test]
    fn a_page_has_every_look_while_only_the_chat_is_shown(cx: &mut TestAppContext) {
        let changes: [(&str, Change); 4] = [
            ("the first look", |_, _| {}),
            ("a space", wear_blue),
            ("light", |_, cx| {
                Theme::app(cx).with_mode(ThemeMode::Light).install(cx);
            }),
            ("larger text", |_, cx| {
                Theme::app(cx).with_text_scale(1.5).install(cx);
            }),
        ];
        let mut screen = Screen::on_the_chat(cx);
        screen.place_the_chat(600.0);
        let pages = [screen.chat(), screen.show_dialog(100.0)];
        for page in &pages {
            screen.say_ready(page);
        }
        for (name, change) in changes {
            screen.cx.update(|window, cx| change(window, cx));
            let told = pages.each_ref().map(|page| screen.has_the_look(page));
            assert_eq!(told, [true; 2], "{name}: the chat and a dialog");
        }
    }

    #[gpui::test]
    fn a_page_in_a_tab_has_the_desktop_s_colors_and_the_chat_the_space_s(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("one.md");
        screen.place_the_chat(600.0);
        let (tab, chat) = (screen.shown_page(), screen.chat());
        for page in [&tab, &chat] {
            screen.say_ready(page);
        }
        screen.cx.update(|window, cx| {
            Theme::app(cx).with_vibrancy(Vibrancy::Veiled).install(cx);
            let blue = rgb(BLUE);
            let tint = SpaceTint::of(blue, Appearance::Light).with_solid(blue);
            let look = SpaceLook::new(tint.with_pane_alpha(0.6));
            Theme::wear(window.window_handle().window_id(), look, cx);
        });
        let colors = [ideshell::tokens_of, ideshell::ground_tokens_of];
        assert_eq!(colors.map(|of| screen.wears(&tab, of)), [true, false]);
        assert_eq!(colors.map(|of| screen.wears(&chat, of)), [false, true]);
    }

    #[gpui::test]
    fn the_page_kept_ready_has_the_look_when_it_becomes_a_chat(cx: &mut TestAppContext) {
        let mut screen = Screen::on_the_chat(cx);
        let kept = screen.kept_page();
        screen.say_ready(&kept);
        screen
            .cx
            .update(|_, cx| Theme::app(cx).with_mode(ThemeMode::Dark).install(cx));
        screen.show_thread("t2");
        let chat = screen.chat();
        assert!(screen.has_the_look(&chat));
    }
}
