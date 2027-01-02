use editorview::DocumentRequest;
use gpui::{Context, Window};
use protocol::PaneId;

use crate::workspace::Workspace;
use crate::workspace::pane::document::tools::tool::Tool;
use crate::workspace::question::inquiry::Inquiry;

impl Workspace {
    pub(crate) fn held_pane(
        &self,
        row: &str,
    ) -> Option<PaneId> {
        let panes = self.group()?.tabs();
        panes.iter().find(|pane| pane.as_str() == row).cloned()
    }

    pub(crate) fn use_tool(
        &mut self,
        (pane, tool): (PaneId, Tool),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match tool {
            Tool::Find => self.find_in(&pane, window, cx),
            Tool::Line => {
                self.select(&pane, cx);
                self.ask(Inquiry::Line(pane), cx);
            },
            Tool::Preview => self.view_asked(DocumentRequest::Preview { pane }, window, cx),
            Tool::Rich => self.view_asked(DocumentRequest::ShowRich { pane }, window, cx),
        }
    }

    pub(crate) fn find_by_key(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(pane) = self.shown_pane() {
            self.find_in(&pane, window, cx);
        }
    }

    fn find_in(
        &mut self,
        pane: &PaneId,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        self.select(pane, cx);
        if let Some(view) = self.editors.source(pane, window, cx) {
            view.update(cx, |view, cx| view.find(window, cx));
        }
    }

    pub(crate) fn go_to_line(
        &self,
        (pane, typed): (&PaneId, &str),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(view) = self.editors.source(pane, window, cx) {
            view.update(cx, |view, cx| view.go_to(typed, window, cx));
        }
    }
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use editorview::{DocumentRequest, EditorView, FakeDocuments};
    use gpui::{App, TestAppContext};
    use panehost::PaneKind;
    use sheet::Answer;

    use crate::test_support::screen::Screen;

    const LINES: &str = "one\ntwo\nthree\nfour";

    fn pick(
        screen: &mut Screen<'_>,
        tab: &str,
        title: &str,
    ) {
        let held = screen.held_at(tab).expect("a tab is held");
        let mut entries = held.groups.iter().flat_map(|group| &group.entries);
        let entry = entries.find(|entry| entry.title == title);
        let entry = entry.expect("it is offered");
        assert!(entry.icon.is_some(), "{title} has an icon");
        screen.answer(&Answer::PickEntry {
            menu: held.id.clone(),
            entry: entry.id.clone(),
        });
        screen.come_to_rest();
    }

    fn shown<Found>(
        screen: &mut Screen<'_>,
        find: impl FnOnce(&EditorView, &App) -> Found,
    ) -> Found {
        let pane = screen.shown_pane();
        let view = screen.read(|workspace| workspace.editors.view(&pane));
        let view = view.expect("its text is shown");
        view.read_with(screen.cx, find)
    }

    fn is_finding(screen: &mut Screen<'_>) -> bool {
        shown(screen, |view, cx| {
            view.state().read(cx).search_session().open
        })
    }

    #[gpui::test]
    fn the_source_stands_directly_under_the_header(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        let text = screen.cx.debug_bounds("editor-body").unwrap();
        let place = screen.place_of_code();
        assert_eq!(f32::from(text.top()), place.y);
    }

    #[gpui::test]
    fn a_held_tab_finds_in_its_file_even_before_it_was_ever_shown(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        for name in ["a.rs", "b.rs"] {
            screen.open_file(name);
        }
        let documents = Rc::<FakeDocuments>::clone(&screen.documents);
        let kept = (documents, screen.saved());
        drop(screen);
        let mut screen = Screen::started_again(cx, kept);
        assert_eq!(screen.selected().as_deref(), Some("b.rs"));
        pick(&mut screen, "tab a.rs", "Find in File");
        assert_eq!(screen.selected().as_deref(), Some("a.rs"));
        assert!(is_finding(&mut screen));
    }

    #[gpui::test]
    fn a_held_tab_tells_the_place_and_goes_to_another(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.documents.holding("a.rs", LINES);
        screen.open_path("a.rs");
        for (typed, line) in [("3", 3), ("nowhere", 3), ("2:2", 2)] {
            pick(&mut screen, "tab a.rs", "Go to Line…");
            let asked = screen.alert().message.unwrap_or_default();
            assert!(asked.contains("from 1 to 4"), "{asked}");
            screen.answer_alert("Go", Some(typed));
            let caret = shown(&mut screen, EditorView::caret);
            assert_eq!(caret.line, line, "{typed}");
        }
        let held = screen.held_at("tab a.rs").expect("a tab is held");
        let told = held.groups.iter().flat_map(|group| &group.entries);
        let told: Vec<_> = told.filter_map(|entry| entry.detail.as_deref()).collect();
        assert_eq!(told, ["Line 2, Column 2"]);
    }

    #[gpui::test]
    fn a_document_s_other_views_open_from_its_held_tab(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("notes.md");
        let pane = screen.shown_pane();
        screen.request(DocumentRequest::ShowSource { pane: pane.clone() });
        pick(&mut screen, "tab notes.md", "View Rich Editor");
        assert_eq!(screen.kind_of(&pane), Some(PaneKind::Web));
        screen.request(DocumentRequest::ShowSource { pane });
        pick(&mut screen, "tab notes.md", "Preview");
        assert_eq!(screen.tabs().len(), 2);
    }

    #[gpui::test]
    fn command_f_finds_in_the_file_that_is_shown(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        let offered = screen.shortcuts();
        let find = offered.first().expect("a key for the file");
        screen.press_shortcut(&find.id);
        assert!(is_finding(&mut screen));
    }
}
