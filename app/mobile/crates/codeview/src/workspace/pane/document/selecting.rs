use gpui::{Context, Focusable as _, Window};
use gpui_kit::base::TouchSelectionSnapshot;
use gpui_kit::component::input::{Copy, Cut, EditorState, Paste};
use protocol::PaneId;

use crate::look::frame::frame_of;
use crate::workspace::Workspace;
use crate::workspace::question::edit::Edit;
use crate::workspace::question::inquiry::Inquiry;

impl Workspace {
    pub(crate) fn follow_selection(
        &mut self,
        (pane, shown): (&PaneId, Option<&TouchSelectionSnapshot>),
        cx: &mut Context<'_, Self>,
    ) {
        let open = shown.filter(|shown| shown.is_menu_open());
        let Some((shown, around)) = open.and_then(|shown| Some((shown, shown.bounds()?))) else {
            return self.questions.forget_edits();
        };
        if self.questions.offers_edits() {
            return;
        }
        let offered = self.edits_of((pane, shown), cx);
        let inquiry = Inquiry::EditFile {
            pane: pane.clone(),
            offered,
            around: frame_of(around),
        };
        self.ask(inquiry, cx);
    }

    pub(crate) fn close_edit_menu(
        &self,
        pane: &PaneId,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(view) = self.editors.view(pane) {
            let state = view.read(cx).state().clone();
            state.update(cx, EditorState::close_edit_menu);
        }
    }

    pub(crate) fn edit_file(
        &self,
        (pane, edit): (&PaneId, Option<Edit>),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let (Some(view), Some(edit)) = (self.editors.view(pane), edit) else {
            return;
        };
        let state = view.read(cx).state().clone();
        if edit == Edit::SelectAll {
            self.close_edit_menu(pane, cx);
            return state.update(cx, |state, cx| state.select_all_from_edit_menu(window, cx));
        }
        let focus = state.focus_handle(cx);
        match edit {
            Edit::Cut => focus.dispatch_action(&Cut, window, cx),
            Edit::Paste => focus.dispatch_action(&Paste, window, cx),
            Edit::Copy | Edit::SelectAll => focus.dispatch_action(&Copy, window, cx),
        }
        self.close_edit_menu(pane, cx);
    }

    fn edits_of(
        &self,
        (pane, shown): (&PaneId, &TouchSelectionSnapshot),
        cx: &Context<'_, Self>,
    ) -> Vec<Edit> {
        let view = self.editors.view(pane);
        let is_editable = view.is_some_and(|view| view.read(cx).state().read(cx).is_editable());
        let offers = [
            (Edit::Cut, is_editable && !shown.is_empty()),
            (Edit::Copy, !shown.is_empty()),
            (Edit::Paste, is_editable),
            (Edit::SelectAll, true),
        ];
        let offers = offers.into_iter().filter(|(_, is_offered)| *is_offered);
        offers.map(|(edit, _)| edit).collect()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn the_menu_over_a_selection_does_what_it_says(cx: &mut TestAppContext) {
        let cases = [
            ("copy", "one two", Some("one"), "one"),
            ("cut", " two", Some("one"), ""),
            ("select-all", "one two", None, "one two"),
        ];
        for (entry, text, copied, selected) in cases {
            let mut screen = Screen::open(cx);
            screen.documents.holding("words.txt", "one two");
            screen.open_path("words.txt");
            screen.empty_clipboard();
            screen.hold_word("one");
            screen.pick(entry);
            assert_eq!(screen.text_of("words.txt"), text, "{entry}");
            assert_eq!(screen.clipboard().as_deref(), copied, "{entry}");
            assert_eq!(screen.selected_text(), selected, "{entry}");
        }
    }
}
