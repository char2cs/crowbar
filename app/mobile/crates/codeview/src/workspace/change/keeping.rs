use gpui::Context;
use layout::Command;
use protocol::{PaneId, PaneState};

use crate::workspace::Workspace;
use crate::workspace::part::event::Event;
use crate::workspace::part::trouble::Trouble as _;

impl Workspace {
    pub(crate) fn change_tabs(
        &mut self,
        change: impl FnOnce(&mut Self),
        cx: &mut Context<'_, Self>,
    ) {
        let before = self.layout().clone();
        change(self);
        if self.layout() != &before {
            cx.emit(Event::Changed);
        }
    }

    pub(crate) fn keep_state(
        &mut self,
        (pane, state): (&PaneId, PaneState),
        what: &'static str,
        cx: &mut Context<'_, Self>,
    ) {
        let pane = pane.clone();
        self.keep(vec![Command::SetPaneState { pane, state }], what, cx);
    }

    pub(crate) fn keep(
        &mut self,
        commands: impl IntoIterator<Item = Command>,
        what: &'static str,
        cx: &mut Context<'_, Self>,
    ) {
        let keep = |this: &mut Self| {
            let kept = commands
                .into_iter()
                .map(|command| this.layout.apply(command).or_tell(what));
            kept.for_each(drop::<Option<()>>);
        };
        self.change_tabs(keep, cx);
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::screen::Screen;

    type Step = fn(&mut Screen<'_>);

    const TALLER: &str = r#"{"sdk":1,"kind":"pane.setDock","height":152}"#;
    const KEPT: &str = r#"{"sdk":1,"kind":"pane.setState","state":{"at":3}}"#;

    const STEPS: [(&str, Step, bool); 11] = [
        ("a taller message box", |s| chat_says(s, TALLER), false),
        ("what a page keeps", |s| chat_says(s, KEPT), true),
        ("the same again", |s| chat_says(s, KEPT), false),
        ("another tab", |s| s.open_file("a.rs"), true),
        ("a first letter", |s| s.type_into_file("x"), false),
        ("the text on the disk", |s| s.save(), false),
        ("the tab that is shown", |s| s.press("tab a.rs"), false),
        ("the chat", |s| s.show_thread("t1"), true),
        ("the chat that is shown", |s| s.show_thread("t1"), false),
        ("an address", browse, true),
        ("the address it has", browse_again, false),
    ];

    fn chat_says(
        screen: &mut Screen<'_>,
        said: &str,
    ) {
        let chat = screen.chat();
        screen.page_says(&chat, said);
    }

    fn browse(screen: &mut Screen<'_>) {
        screen.press("new tab");
        screen.press("open browser");
        browse_again(screen);
    }

    fn browse_again(screen: &mut Screen<'_>) {
        let pane = screen.shown_pane();
        screen.browsed_to(&pane, "https://a.test/");
    }

    fn saves(screen: &Screen<'_>) -> usize {
        screen.count(|event| matches!(event, Event::Changed))
    }

    #[gpui::test]
    fn only_what_changes_the_tabs_has_them_saved(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for (name, step, is_saved) in STEPS {
            let before = saves(&screen);
            step(&mut screen);
            assert_eq!(saves(&screen) > before, is_saved, "{name}");
        }
    }
}
