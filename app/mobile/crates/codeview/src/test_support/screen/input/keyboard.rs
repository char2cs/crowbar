use gpui::{
    AppContext as _, Autocapitalize, Context, Entity, EntityInputHandler, TextInputConfiguration,
    Window,
};
use ui::{TextInput, TextInputStyle};

use crate::terminal_page::TerminalPage;
use crate::test_support::screen::Screen;

type Answers = (Option<usize>, TextInputConfiguration);

const STYLES: [TextInputStyle; 3] = [
    TextInputStyle::Touch,
    TextInputStyle::Typed,
    TextInputStyle::Bare,
];

impl Screen<'_> {
    pub(crate) fn fields_say(&mut self) -> Vec<Option<usize>> {
        STYLES.map(|style| self.field_says(style)).to_vec()
    }

    pub(crate) fn file_says(&mut self) -> Option<usize> {
        let state = self.state();
        self.said_by(&state)
    }

    fn field_says(
        &mut self,
        style: TextInputStyle,
    ) -> Option<usize> {
        let field = self.cx.new(|cx| TextInput::new("Search", cx).style(style));
        field.update(self.cx, |field, cx| field.set_text("你好😀", cx));
        self.said_by(&field)
    }

    pub(crate) fn terminal_page(&mut self) -> Entity<TerminalPage> {
        let pane = self.shown_pane();
        let page = self.workspace.read_with(self.cx, |workspace, _| {
            workspace.terminal_pages.get(&pane).cloned()
        });
        page.expect("a terminal is shown")
    }

    pub(crate) fn said_by<T: EntityInputHandler>(
        &mut self,
        field: &Entity<T>,
    ) -> Option<usize> {
        let (length, look) = field.update_in(self.cx, answers);
        assert!(!look.autocorrect && !look.suggestions);
        assert_eq!(look.autocapitalize, Autocapitalize::None);
        length
    }
}

fn answers<T: EntityInputHandler>(
    field: &mut T,
    window: &mut Window,
    cx: &mut Context<'_, T>,
) -> Answers {
    let length = field.text_length_utf16(window, cx);
    (length, field.text_input_configuration(window, cx))
}
