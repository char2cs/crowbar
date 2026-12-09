use gpui::{Context, Window};
use keymap::ShellCommand;
use layout::{Command, EditorView, PaneGroup, Tab};
use layoutview::LayoutEvent;
use protocol::PaneId;
use settings::{Key, Read, Value};
use sidebar::Mode;

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::sidebar::sidebar_surface::surface_of;

pub(crate) const SIDEBAR_FOLLOWS_FOCUS: &str = "sidebarFollowsFocus";

type FocusedSection = Option<(PaneId, Option<Mode>)>;

impl ShellView {
    pub(crate) fn following_focus(
        &mut self,
        cx: &mut Context<'_, Self>,
        act: impl FnOnce(&mut Self, &mut Context<'_, Self>),
    ) {
        let before = self.focused_section();
        act(self, cx);
        let after = self.focused_section();
        if after != before {
            self.show_section(after.and_then(|(_, section)| section), cx);
        }
    }

    pub(crate) fn on_tabs(
        &mut self,
        event: &viewtabs::Event,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            viewtabs::Event::Apply(commands) if commands.iter().any(closes) => {
                self.perform_tabs(event, window, cx);
            },
            _ => self.following_focus(cx, |this, cx| this.perform_tabs(event, window, cx)),
        }
    }

    pub(crate) fn on_layout(
        &mut self,
        event: &LayoutEvent,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            LayoutEvent::Framed => self.sync(cx),
            LayoutEvent::Apply(command) if closes(command) => {
                self.perform_layout(event, window, cx);
            },
            _ => self.following_focus(cx, |this, cx| this.perform_layout(event, window, cx)),
        }
    }

    pub(crate) fn run_shell_command(
        &mut self,
        command: ShellCommand,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match command {
            ShellCommand::ToggleEditor
            | ShellCommand::CloseTab
            | ShellCommand::ToggleConsole
            | ShellCommand::DismissNewThread => self.perform_command(command, window, cx),
            _ => self.following_focus(cx, |this, cx| this.perform_command(command, window, cx)),
        }
    }

    fn focused_section(&self) -> FocusedSection {
        let tab = self.state.docked_showing()?;
        let pane = tab.focused()?;
        Some((pane.clone(), self.section_of(tab, pane)))
    }

    fn section_of(
        &self,
        tab: &Tab,
        pane: &PaneId,
    ) -> Option<Mode> {
        let on_menu = |group: &PaneGroup| group.shows_ide_menu() && !group.chat_selected();
        if tab.group_of(pane).is_some_and(on_menu) {
            return None;
        }
        let instance = self.state.layout().pane(pane)?;
        surface_of(instance.type_id.as_str())
    }

    fn show_section(
        &mut self,
        section: Option<Mode>,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(mode) = section else {
            return;
        };
        let stored = self
            .settings_backend()
            .and_then(|backend| backend.get(&Key::new(SIDEBAR_FOLLOWS_FOCUS)));
        if follows(stored) {
            self.sidebar
                .update(cx, |sidebar, cx| sidebar.set_mode(mode, cx));
        }
    }
}

fn closes(command: &Command) -> bool {
    matches!(
        command,
        Command::ClosePane { .. }
            | Command::ClosePanes { .. }
            | Command::CloseTab { .. }
            | Command::Discard { .. }
            | Command::SetEditorView {
                view: EditorView::Closed,
                ..
            }
            | Command::PlaceIde {
                view: EditorView::Closed,
                ..
            }
    )
}

fn follows(stored: Option<Value>) -> bool {
    stored.and_then(|value| value.as_bool()).unwrap_or(true)
}

#[cfg(test)]
mod tests {
    use std::rc::Rc;

    use gpui::{Modifiers, TestAppContext};
    use protocol::PaneId;
    use sidebar::Mode;

    use super::*;
    use crate::panes::kinds::core_panes::{CHAT, EDITOR, REVIEW, TERMINAL};
    use crate::panes::tracking::open_chats::panes_showing;
    use crate::shell::inbox::shell_request::ShellRequest;
    use crate::shell::shell_state::host::seat::Seat;
    use crate::shell::shell_view::test_support::{OTHER, listed, panes_of, run, switch_to};
    use crate::shell::shell_view::tests::{Opened, SPACE, open_shell_over};
    use crate::test_support::FakeDocuments;

    const A: &str = "src/a.ts";
    const B: &str = "src/b.ts";

    #[test]
    fn the_sidebar_follows_focus_unless_a_stored_false_says_not_to() {
        let cases = [
            (Some(Value::Bool(true)), true),
            (Some(Value::Bool(false)), false),
            (None, true),
        ];
        for (stored, expected) in cases {
            assert_eq!(follows(stored.clone()), expected, "{stored:?}");
        }
    }

    #[test]
    fn closing_the_ide_closes_however_it_was_asked() {
        let cases = [(EditorView::Closed, true), (EditorView::Open, false)];
        for (view, expected) in cases {
            assert_eq!(asked_to(view), [expected; 2], "{view:?}");
        }
    }

    fn asked_to(view: EditorView) -> [bool; 2] {
        let pane = PaneId::new("c").expect("id");
        let edge = layout::Edge::Top;
        let set = Command::SetEditorView {
            pane: pane.clone(),
            view,
        };
        let placed = Command::PlaceIde { pane, edge, view };
        [closes(&set), closes(&placed)]
    }

    #[derive(Debug, Clone, Copy)]
    enum Step {
        Pick(ShellCommand),
        Run(ShellCommand),
        OpenFile(&'static str),
        Sidebar(fn() -> sidebar::Command),
        Press(&'static str),
        PageSays(&'static str, &'static str),
        Switch(&'static str),
        Cover(&'static str),
    }

    fn open(cx: &mut TestAppContext) -> Opened {
        let documents = Rc::new(FakeDocuments::default());
        documents.holding(A, "a");
        documents.holding(B, "b");
        documents.loading("t1");
        let mut opened = open_shell_over(cx, &documents);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.data.list_projects(&[SPACE, OTHER]);
            shell.data.list_repo_chat((SPACE, "t1"), "repo");
            shell.refresh(cx);
        });
        opened.window.run_until_parked();
        opened
    }

    fn mode(opened: &Opened) -> Mode {
        let read = |shell: &ShellView, cx: &gpui::App| shell.sidebar.read(cx).preferences().mode;
        opened.shell.read_with(&opened.window, read)
    }

    fn shows(
        shell: &ShellView,
        pane: &PaneId,
        wanted: &str,
    ) -> bool {
        let Some(instance) = shell.state.layout().pane(pane) else {
            return false;
        };
        let path = instance.state.as_value().get("path");
        path.and_then(serde_json::Value::as_str) == Some(wanted)
    }

    fn found_in(
        shell: &ShellView,
        wanted: &str,
    ) -> Option<PaneId> {
        if !wanted.starts_with("src/") {
            return panes_of(shell, wanted).into_iter().next();
        }
        let mut editors = panes_of(shell, EDITOR).into_iter();
        editors.find(|pane| shows(shell, pane, wanted))
    }

    fn pane_of(
        opened: &Opened,
        wanted: &str,
    ) -> PaneId {
        let found = opened
            .shell
            .read_with(&opened.window, |shell, _| found_in(shell, wanted));
        found.expect(wanted)
    }

    fn ask(
        opened: &mut Opened,
        command: sidebar::Command,
    ) {
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, _| {
            shell
                .requests
                .try_send(ShellRequest::Sidebar(Seat::Main, command))
                .expect("queued");
        });
        opened.window.run_until_parked();
    }

    fn press(
        opened: &mut Opened,
        wanted: &str,
    ) {
        let selector = format!("pane-part-{}", pane_of(opened, wanted)).leak();
        let part = opened.window.debug_bounds(selector).expect(selector);
        opened
            .window
            .simulate_click(part.center(), Modifiers::none());
        opened.window.run_until_parked();
    }

    fn page_says(
        opened: &mut Opened,
        (wanted, kind): (&str, &str),
    ) {
        let pane = pane_of(opened, wanted);
        let text = format!(r#"{{"sdk":1,"kind":"{kind}"}}"#);
        let message = panehost::IpcMessage { pane, text };
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_ipc(message, window, cx);
        });
        opened.window.run_until_parked();
    }

    fn cover(
        opened: &mut Opened,
        wanted: &str,
    ) {
        let pane = pane_of(opened, wanted);
        let view = EditorView::Cover;
        let event = LayoutEvent::Apply(Command::SetEditorView { pane, view });
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.on_layout(&event, window, cx);
        });
        opened.window.run_until_parked();
    }

    fn take(
        opened: &mut Opened,
        step: Step,
    ) {
        match step {
            Step::Pick(command) | Step::Run(command) => run(opened, command),
            Step::OpenFile(path) => ask(opened, sidebar::Command::OpenFile(path.to_owned())),
            Step::Sidebar(command) => ask(opened, command()),
            Step::Press(wanted) => press(opened, wanted),
            Step::PageSays(wanted, kind) => page_says(opened, (wanted, kind)),
            Step::Switch(space) => switch_to(opened, space),
            Step::Cover(wanted) => cover(opened, wanted),
        }
    }

    fn walk(
        opened: &mut Opened,
        steps: &[(Step, Mode)],
    ) {
        for (at, (step, expected)) in steps.iter().enumerate() {
            take(opened, *step);
            assert_eq!(mode(opened), *expected, "step {at}: {step:?}");
        }
    }

    fn review_of_a() -> sidebar::Command {
        sidebar::Command::OpenReview { path: A.to_owned() }
    }

    use Mode::{Changes, Chats, Files};
    use ShellCommand::{SidebarChats, SidebarFiles, SidebarGit};

    #[gpui::test]
    fn opening_and_pressing_a_pane_shows_the_section_it_belongs_to(cx: &mut TestAppContext) {
        let steps = [
            (Step::OpenFile(A), Files),
            (Step::Pick(SidebarChats), Chats),
            (Step::Press(A), Chats),
            (Step::Pick(SidebarGit), Changes),
            (Step::Press(CHAT), Chats),
            (Step::Press(A), Files),
            (Step::Pick(SidebarChats), Chats),
            (Step::OpenFile(B), Files),
            (Step::Run(ShellCommand::FocusPaneLeft), Files),
            (Step::Sidebar(review_of_a), Changes),
            (Step::Press(CHAT), Chats),
            (Step::Run(ShellCommand::NewFile), Files),
            (Step::Pick(SidebarGit), Changes),
            (Step::Run(ShellCommand::NewTerminal), Changes),
            (Step::Press(TERMINAL), Changes),
            (Step::Run(ShellCommand::OpenReview), Changes),
        ];
        let mut opened = open(cx);
        opened
            .window
            .update(|_, cx| cx.set_global(ui::Motion::reduced()));
        walk(&mut opened, &steps);
    }

    #[gpui::test]
    fn covering_the_chat_with_the_ide_shows_the_section_of_the_file_it_focuses(
        cx: &mut TestAppContext
    ) {
        let steps = [
            (Step::OpenFile(A), Files),
            (Step::Press(CHAT), Chats),
            (Step::Cover(A), Files),
        ];
        walk(&mut open(cx), &steps);
    }

    #[gpui::test]
    fn a_press_reported_by_a_web_page_counts_only_when_it_moves_focus(cx: &mut TestAppContext) {
        let steps = [
            (Step::Run(ShellCommand::OpenReview), Changes),
            (Step::Pick(SidebarChats), Chats),
            (Step::PageSays(REVIEW, "shell.focus"), Chats),
            (Step::Pick(SidebarFiles), Files),
            (Step::PageSays(CHAT, "shell.focus"), Chats),
            (Step::PageSays(REVIEW, "shell.focus"), Changes),
        ];
        walk(&mut open(cx), &steps);
    }

    #[gpui::test]
    fn focus_that_moves_by_itself_leaves_the_sidebar_alone(cx: &mut TestAppContext) {
        let steps = [
            (Step::OpenFile(A), Files),
            (Step::OpenFile(B), Files),
            (Step::Pick(SidebarChats), Chats),
            (Step::Run(ShellCommand::CloseTab), Chats),
            (Step::Run(ShellCommand::CloseTab), Chats),
            (Step::Pick(SidebarGit), Changes),
            (Step::Switch(OTHER), Changes),
            (Step::Switch(SPACE), Changes),
            (Step::OpenFile(A), Files),
            (Step::Pick(SidebarGit), Changes),
            (Step::Run(ShellCommand::ToggleEditor), Changes),
            (Step::Run(ShellCommand::ToggleEditor), Files),
        ];
        walk(&mut open(cx), &steps);
    }

    #[gpui::test]
    fn a_stored_false_keeps_the_sidebar_where_it_is(cx: &mut TestAppContext) {
        let mut opened = open(cx);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            shell.write_setting((SIDEBAR_FOLLOWS_FOCUS, Value::Bool(false)), cx);
        });
        let steps = [
            (Step::OpenFile(A), Chats),
            (Step::Press(CHAT), Chats),
            (Step::Press(A), Chats),
        ];
        walk(&mut opened, &steps);
    }

    fn lit(opened: &mut Opened) -> Vec<f32> {
        let shell = opened.shell.clone();
        let width = shell.read_with(&opened.window, |shell, cx| {
            shell.sidebar.read(cx).preferences().width
        });
        opened.window.update(|window, cx| {
            let chrome = ui::Theme::of(window, cx).palette(ui::Surface::Chrome);
            let fill = Some(chrome.sidebar_selected());
            let scale = window.scale_factor();
            let (edge, tall) = (width * scale, 36.0 * scale);
            let quads = window.painted_quads().into_iter();
            let mut rows: Vec<f32> = quads
                .filter(|quad| quad.background.as_solid() == fill && quad.bounds.right().0 <= edge)
                .filter(|quad| (quad.bounds.size.height.0 - tall).abs() < f32::EPSILON)
                .map(|quad| quad.bounds.origin.y.0)
                .collect();
            rows.dedup();
            rows
        })
    }

    fn focus(
        opened: &mut Opened,
        chat: &str,
    ) -> Vec<f32> {
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            let pane = panes_showing(shell.state.layout(), &[chat.to_owned()]).remove(0);
            shell.apply_guarded(vec![Command::FocusPane { pane }], cx);
        });
        opened.window.run_until_parked();
        lit(opened)
    }

    fn list_three(data: &store::Store) {
        for chat in ["t1", "t2", "t3"] {
            data.list_chat((SPACE, chat), chat);
        }
        data.sync_projects();
    }

    fn three_chats_two_split(cx: &mut TestAppContext) -> Opened {
        let mut opened = listed(cx);
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            list_three(&shell.data);
            crate::test_support::open_chat(&mut shell.state, "t3");
            crate::test_support::open_chat_beside(&mut shell.state, "t2");
            shell.refresh(cx);
        });
        opened.window.run_until_parked();
        opened
    }

    #[gpui::test]
    fn only_the_chat_of_the_focused_pane_is_lit_however_many_have_a_tab(cx: &mut TestAppContext) {
        let mut opened = three_chats_two_split(cx);
        let seen = ["t1", "t2", "t3", "t1"].map(|chat| focus(&mut opened, chat));
        assert!(seen.iter().all(|rows| rows.len() == 1), "{seen:?}");
        assert_eq!(seen[0], seen[3], "the same row again");
        assert!(seen[0] != seen[1] && seen[1] != seen[2], "{seen:?}");
    }

    #[gpui::test]
    fn a_pane_of_the_chats_ide_keeps_it_lit_and_a_pane_with_no_chat_lights_none(
        cx: &mut TestAppContext
    ) {
        let mut opened = three_chats_two_split(cx);
        let chat = focus(&mut opened, "t2");
        for command in [ShellCommand::NewTerminal, ShellCommand::ToggleConsole] {
            run(&mut opened, command);
            assert_eq!(lit(&mut opened), chat, "{command:?}");
        }
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, ShellView::show_settings);
        opened.window.run_until_parked();
        assert_eq!(lit(&mut opened), Vec::<f32>::new(), "settings has no chat");
    }
}
