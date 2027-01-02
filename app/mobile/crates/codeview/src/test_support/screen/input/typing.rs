use std::time::Duration;

use editorview::DocumentRequest;
use gpui::{
    ClipboardItem, Entity, EntityInputHandler as _, Pixels, Point, TouchDragEvent, TouchPhase,
    point, px,
};
use gpui_kit::component::input::EditorState;
use protocol::PaneId;

use crate::test_support::screen::Screen;

const ARRIVAL: Duration = Duration::from_millis(300);

impl Screen<'_> {
    pub(crate) fn open_file(
        &mut self,
        name: &str,
    ) {
        self.documents.holding(name, "saved");
        self.open_path(name);
    }

    pub(crate) fn open_path(
        &mut self,
        path: &str,
    ) {
        self.begin_to_open(path);
        self.let_pass(ARRIVAL);
    }

    pub(crate) fn begin_to_open(
        &mut self,
        path: &str,
    ) {
        self.workspace
            .update(self.cx, |workspace, cx| workspace.open_file(path, cx));
        self.settle();
    }

    pub(crate) fn type_into_file(
        &mut self,
        text: &str,
    ) {
        let pane = self.shown_pane();
        self.workspace.update_in(self.cx, |workspace, window, cx| {
            workspace.editors.focus(&pane, window, cx);
        });
        self.type_text(text);
    }

    pub(crate) fn type_text(
        &mut self,
        text: &str,
    ) {
        self.cx.simulate_input(text);
        self.settle();
    }

    pub(crate) fn compose_in_the_terminal(
        &mut self,
        text: &str,
    ) {
        let pane = self.shown_pane();
        let view = self
            .workspace
            .update(self.cx, |workspace, cx| workspace.terminals.view(&pane, cx));
        let view = view.expect("a terminal is shown");
        view.update_in(self.cx, |view, window, cx| {
            view.replace_and_mark_text_in_range(None, text, None, window, cx);
        });
        self.settle();
    }

    pub(crate) fn keys(
        &mut self,
        keys: &str,
    ) {
        self.cx.simulate_keystrokes(keys);
        self.settle();
    }

    pub(crate) fn is_marked(
        &mut self,
        name: &str,
    ) -> bool {
        self.words_of(&format!("tab {name}")).ends_with("not saved")
    }

    pub(crate) fn is_shown_unsaved(&self) -> bool {
        let workspace = &self.workspace;
        workspace.read_with(self.cx, |workspace, _| workspace.is_shown_unsaved())
    }

    pub(crate) fn text_of(
        &mut self,
        name: &str,
    ) -> String {
        let pane = self.pane_named(name);
        self.text_in(&pane)
    }

    fn text_in(
        &self,
        pane: &PaneId,
    ) -> String {
        let document = self.workspace.read_with(self.cx, |workspace, cx| {
            workspace.editors.document_of(pane, cx)
        });
        let document = document.expect("the file is open");
        document.read_with(self.cx, editorview::Document::text)
    }

    pub(crate) fn change_on_disk(
        &mut self,
        path: &str,
        text: &str,
    ) {
        self.documents.holding(path, text);
        self.hear(store::Outcome::FileChanged {
            thread: "t1".to_owned(),
            path: path.to_owned(),
        });
    }

    pub(crate) fn hear(
        &mut self,
        outcome: store::Outcome,
    ) {
        self.workspace
            .update(self.cx, |workspace, cx| workspace.hear(outcome, cx));
        self.settle();
    }

    pub(crate) fn save(&mut self) {
        self.workspace.update_in(self.cx, |workspace, window, cx| {
            workspace.save_shown(window, cx);
        });
        self.settle();
    }

    pub(crate) fn leave(&self) {
        self.workspace
            .read_with(self.cx, crate::workspace::Workspace::keep_unsaved);
    }

    pub(crate) fn shown_text(&mut self) -> String {
        let pane = self.shown_pane();
        self.text_in(&pane)
    }

    pub(crate) fn written(&self) -> Option<String> {
        self.documents.writes().pop().map(|(_, text)| text)
    }

    pub(crate) fn go_offline(&self) {
        self.doubles.offline.replace(vec!["t1".to_owned()]);
    }

    pub(crate) fn stay_away(&mut self) {
        self.doubles.connecting.set(false);
        self.change();
    }

    pub(crate) fn come_back(&mut self) {
        for thread in self.doubles.offline.take() {
            self.documents.loading(&thread);
        }
        self.change();
    }

    pub(crate) fn change(&mut self) {
        self.workspace
            .update(self.cx, crate::workspace::Workspace::data_changed);
        self.settle();
    }

    pub(crate) fn request(
        &mut self,
        request: DocumentRequest,
    ) {
        self.workspace.update_in(self.cx, |workspace, window, cx| {
            workspace.document_asked(request, window, cx);
        });
        self.settle();
    }

    pub(crate) fn let_the_keyboard_go(&mut self) {
        self.cx.update(gpui::Window::blur);
        self.settle();
    }

    pub(crate) fn is_typing(&mut self) -> bool {
        let pane = self.shown_pane();
        self.workspace.update_in(self.cx, |workspace, window, cx| {
            workspace.editors.holds_keyboard(&pane, window, cx)
        })
    }

    pub(crate) fn hold_word(
        &mut self,
        word: &str,
    ) {
        let at = self.middle_of_word(word);
        self.long_press(at);
    }

    pub(crate) fn drag_from_below(
        &mut self,
        below: f32,
        word: &str,
    ) {
        let state = self.state();
        let shown = state.read_with(self.cx, |state, _| state.touch_selection());
        let end = shown.expect("something is selected").end();
        let start_position = point(end.center().x, end.bottom() + px(below));
        let onto = point(self.middle_of_word(word).x, start_position.y);
        let steps = [
            (TouchPhase::Started, start_position),
            (TouchPhase::Moved, onto),
            (TouchPhase::Ended, onto),
        ];
        for (phase, position) in steps {
            let drag = drag(phase, (start_position, position));
            self.cx.simulate_event(drag);
        }
        self.settle();
    }

    pub(crate) fn selected_text(&mut self) -> String {
        let state = self.state();
        state.read_with(self.cx, |state, _| state.selected_text().to_string())
    }

    pub(crate) fn clipboard(&mut self) -> Option<String> {
        let held = self.cx.read_from_clipboard().and_then(|item| item.text());
        held.filter(|text| !text.is_empty())
    }

    pub(crate) fn empty_clipboard(&mut self) {
        self.cx
            .write_to_clipboard(ClipboardItem::new_string(String::new()));
    }

    pub(in crate::test_support::screen) fn pane_named(
        &mut self,
        name: &str,
    ) -> PaneId {
        let pane = self.workspace.read_with(self.cx, |workspace, _| {
            let mut tabs = workspace.group()?.tabs().iter();
            let is_it = |pane: &&PaneId| workspace.name_of(pane).as_deref() == Some(name);
            tabs.find(is_it).cloned()
        });
        pane.unwrap_or_else(|| panic!("{name} has no tab"))
    }

    pub(in crate::test_support::screen) fn state(&mut self) -> Entity<EditorState> {
        let pane = self.shown_pane();
        let view = self
            .workspace
            .read_with(self.cx, |workspace, _| workspace.editors.view(&pane));
        let view = view.expect("a file is shown");
        view.read_with(self.cx, |view, _| view.state().clone())
    }

    fn middle_of_word(
        &mut self,
        word: &str,
    ) -> Point<Pixels> {
        let state = self.state();
        let bounds = state.update_in(self.cx, |state, window, cx| {
            let text = state.value().to_string();
            let start = text.find(word).expect("the word is there");
            let within = state.text_bounds().expect("the text is drawn");
            state.bounds_for_range(start..start + word.len(), within, window, cx)
        });
        bounds.expect("the word is seen").center()
    }
}

const fn drag(
    phase: TouchPhase,
    (start_position, position): (Point<Pixels>, Point<Pixels>),
) -> TouchDragEvent {
    TouchDragEvent {
        phase,
        start_position,
        position,
    }
}
