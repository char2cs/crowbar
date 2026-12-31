pub(crate) mod chords;
pub(crate) mod key_row;
pub(crate) mod said;
mod touching;

use gpui::{
    App, Context, Entity, EventEmitter, FocusHandle, Focusable, InteractiveElement as _,
    IntoElement, ParentElement as _, Render, StatefulInteractiveElement as _, Styled as _,
    Subscription, Window, div, px,
};
use sheet::Shortcut;
use terminalview::{HeldControl, TerminalView};
use ui::{PartRole, ReadPart, Readable as _};

use crate::terminal_page::chords::chords;
use crate::terminal_page::said::Said;

const NAME: &str = "terminal";
const WORDS: &str = "Terminal";
const MARGIN: (f32, f32) = (16.0, 10.0);

pub(crate) struct TerminalPage {
    view: Entity<TerminalView>,
    control: HeldControl,
    _heard: Vec<Subscription>,
}

impl EventEmitter<Said> for TerminalPage {}

ui::opaque_debug!(TerminalPage);

impl TerminalPage {
    pub(crate) fn new(
        view: Entity<TerminalView>,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let focus = view.focus_handle(cx);
        let heard = vec![
            cx.on_focus(&focus, window, |this, _, cx| this.offer_keys(cx)),
            cx.on_blur(&focus, window, |_, _, cx| cx.emit(Said::Left)),
            cx.observe(&view, |this, view, cx| {
                this.follow_control(view.read(cx).held_control(), cx);
            }),
        ];
        Self {
            view,
            control: HeldControl::Up,
            _heard: heard,
        }
    }

    pub(crate) fn chords(
        &self,
        cx: &App,
    ) -> Vec<Shortcut> {
        if self.view.read(cx).is_composing() {
            return Vec::new();
        }
        chords()
    }

    pub(crate) fn claim_size(
        &self,
        cx: &App,
    ) {
        self.view.read(cx).claim_size();
    }
}

impl Focusable for TerminalPage {
    fn focus_handle(
        &self,
        cx: &App,
    ) -> FocusHandle {
        self.view.focus_handle(cx)
    }
}

impl Render for TerminalPage {
    fn render(
        &mut self,
        _: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        let (across, along) = MARGIN;
        div()
            .id(NAME)
            .relative()
            .size_full()
            .px(px(across))
            .py(px(along))
            .on_click(cx.listener(|this, event: &gpui::ClickEvent, window, cx| {
                this.tapped(event.position(), window, cx);
            }))
            .child(self.view.clone())
            .child(Self::held(cx))
            .readable(ReadPart::new(NAME, WORDS, PartRole::Text))
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_terminal_takes_the_phone_s_size_each_time_it_is_shown(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open terminal");
        let daemon = screen.connect_terminal();
        let first = daemon.sizes();
        assert!(!first.is_empty(), "the phone's columns");
        screen.settle();
        assert!(daemon.sizes().is_empty(), "nothing more while it stays");
        screen.turn_away(stage::Page::Code);
        assert!(daemon.sizes().is_empty(), "the desktop can take it now");
        screen.turn_to_code();
        assert_eq!(daemon.sizes().last(), first.last(), "it is taken again");
    }

    #[gpui::test]
    fn a_shown_terminal_takes_its_size_back_after_the_app_was_away(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open terminal");
        let daemon = screen.connect_terminal();
        let first = daemon.sizes();
        screen.return_to_the_app();
        assert_eq!(daemon.sizes().last(), first.last());
        screen.session_told(ptysession::Report::Reattaching);
        assert_eq!(daemon.sizes().last(), first.last(), "over the new stream");
        screen.turn_away(stage::Page::Code);
        screen.return_to_the_app();
        screen.session_told(ptysession::Report::Reattaching);
        assert!(daemon.sizes().is_empty(), "it is not shown");
    }
    #[gpui::test]
    fn what_is_typed_while_the_computer_is_away_is_never_sent(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.press("open terminal");
        let daemon = screen.connect_terminal();
        screen.press("terminal");
        screen.type_text("a");
        screen.go_offline();
        screen.type_text("rm");
        screen.press_keys(&["escape"]);
        assert_eq!(daemon.typed(), "a");
        screen.come_back();
        screen.type_text("b");
        assert_eq!(daemon.typed(), "b");
    }
}
