use gpui::App;
use protocol::PaneId;
use sheet::{Entry, Group, Modifier, Shortcut};

use crate::workspace::Workspace;
use crate::workspace::pane::document::tools::tool::Tool;

const FIND_KEY: &str = "f";

impl Workspace {
    pub(crate) fn tools_of(
        &self,
        pane: &PaneId,
        cx: &App,
    ) -> Vec<Group<Entry>> {
        if !self.editors.has_source(pane) {
            return Vec::new();
        }
        let view = self.editors.view(pane);
        let view = view.as_ref().map(|view| view.read(cx));
        let place = view.map(|view| view.caret(cx));
        let place = place.map(|at| format!("Line {}, Column {}", at.line, at.column));
        let notice = view.and_then(|view| view.document().read(cx).notice());
        let tools = Group {
            title: notice.map(str::to_owned),
            entries: vec![Tool::Find.entry(None), Tool::Line.entry(place)],
        };
        let views = Group {
            title: None,
            entries: self.other_views(pane),
        };
        let groups = [tools, views].into_iter();
        groups.filter(|group| !group.entries.is_empty()).collect()
    }

    fn other_views(
        &self,
        pane: &PaneId,
    ) -> Vec<Entry> {
        let Some((_, path, _)) = self.editors.preview_of(pane) else {
            return Vec::new();
        };
        let rich = editor::Preview::has_rich_view(path.as_str()).then_some(Tool::Rich);
        let views = [Tool::Preview].into_iter().chain(rich);
        views.map(|tool| tool.entry(None)).collect()
    }

    pub(crate) fn find_key(&self) -> Option<Shortcut> {
        let pane = self.shown_pane().filter(|_| self.pages.code.is_some())?;
        self.editors.has_source(&pane).then(|| Shortcut {
            id: Tool::Find.id().to_owned(),
            key: FIND_KEY.to_owned(),
            modifiers: vec![Modifier::Command],
            title: Tool::Find.title().to_owned(),
        })
    }
}

#[cfg(test)]
mod tests {
    use editorview::DocumentRequest;
    use gpui::TestAppContext;
    use sheet::{HeldRow, Modifier};

    use crate::test_support::screen::Screen;

    fn titles(held: &HeldRow) -> Vec<&str> {
        let entries = held.groups.iter().flat_map(|group| &group.entries);
        entries.map(|entry| entry.title.as_str()).collect()
    }

    #[gpui::test]
    fn only_a_file_shown_as_source_offers_its_tools(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        screen.open_file("notes.md");
        let source = screen.held_at("tab a.rs").expect("a tab is held");
        assert_eq!(titles(&source), ["Find in File", "Go to Line…"]);
        let drawn = screen.held_at("tab notes.md").expect("a tab is held");
        assert!(drawn.groups.is_empty(), "its page has its own tools");
        let pane = screen.shown_pane();
        screen.request(DocumentRequest::ShowSource { pane });
        let source = screen.held_at("tab notes.md").expect("a tab is held");
        let views = ["Preview", "View Rich Editor"];
        assert_eq!(titles(&source)[2..], views);
    }

    #[gpui::test]
    fn a_file_that_can_only_be_read_says_why(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        let pane = screen.shown_pane();
        let view = screen.read(|workspace| workspace.editors.view(&pane));
        let view = view.expect("its text is shown");
        let document = view.read_with(screen.cx, |view, _| view.document().clone());
        document.update(screen.cx, |document, _| document.seal());
        let held = screen.held_at("tab a.rs").expect("a tab is held");
        let why = held.groups[0].title.as_deref();
        assert_eq!(why, Some("Read-only: this file is not UTF-8 text"));
    }

    #[gpui::test]
    fn command_f_is_offered_while_source_is_in_sight(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        assert_eq!(screen.shortcuts(), [], "no file is shown");
        screen.open_file("a.rs");
        let offered = screen.shortcuts();
        let [find] = offered.as_slice() else {
            panic!("one key for a file: {offered:?}");
        };
        assert_eq!(find.key, "f");
        assert_eq!(find.modifiers, [Modifier::Command]);
        screen.turn_to_files();
        assert_eq!(screen.shortcuts(), [], "the code is away");
    }
}
