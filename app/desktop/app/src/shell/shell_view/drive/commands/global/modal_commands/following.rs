use gpui::{Context, Window};
use serde_json::Value;

use crate::panes::strip::tracking::focus::focused_chat::{chat_pane, focused_chat};
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(super) fn run_modal_then(
        &mut self,
        asked: (&str, Option<&str>),
        then: Option<Value>,
        (window, cx): (&mut Window, &mut Context<'_, Self>),
    ) {
        let Some(then) = then else {
            return;
        };
        let layout = self.state.layout();
        let chat = focused_chat(layout, &self.state.space());
        let pane = chat.as_ref().and_then(|chat| chat_pane(layout, chat));
        let pane = pane.as_ref().map(protocol::PaneId::as_str);
        let Some(outcome) = self.data.follow_dialog(asked, pane, &then) else {
            return;
        };
        let origin = store::Origin {
            window: store::Follower::MAIN,
            thread: chat,
        };
        self.run_asked_from(&origin, outcome, (window, cx));
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use protocol::ModalResult;
    use serde_json::json;

    use crate::panes::strip::tracking::focus::open_chats::chat_panes;
    use crate::shell::dialogs::modal::modal_runner::test_support::opening;
    use crate::shell::shell_view::ShellView;
    use crate::shell::shell_view::drive::commands::global::modal_commands::tests::{
        click_item, in_a_chat, open, open_pane, page, page_says, records, seeded, sidebar_mode,
        toasts,
    };
    use crate::shell::shell_view::pips::test_support::float;
    use crate::shell::shell_view::test_support::{
        Opened, SPACE, listed, panes_of, register_chat, tab_of,
    };
    use crate::system::test_support::{DW_BOARD, GIT_REVIEW};

    fn close_with(
        opened: &mut Opened,
        then: serde_json::Value,
    ) {
        seeded(opened, &records("enabled", "running"));
        click_item(opened, "git.discard");
        let result = ModalResult {
            then: Some(then),
            ..ModalResult::default()
        };
        page_says(opened, (&page(), Some(result)));
    }

    fn new_thread_open(opened: &Opened) -> bool {
        opened
            .shell
            .read_with(&opened.window, |shell, _| shell.new_thread.is_some())
    }

    fn reviews(opened: &Opened) -> usize {
        let count = |shell: &ShellView, _: &gpui::App| panes_of(shell, GIT_REVIEW).len();
        opened.shell.read_with(&opened.window, count)
    }

    #[gpui::test]
    fn a_result_that_follows_with_an_ide_tab_opens_it_after_the_post(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        close_with(
            &mut opened,
            json!({"kind": "open-ide-tab", "tab": "review"}),
        );
        assert_eq!(reviews(&opened), 1);
        assert_eq!(open_pane(&opened), None, "never a modal");
        assert!(!new_thread_open(&opened));
    }

    #[gpui::test]
    fn a_result_that_follows_with_a_new_thread_opens_the_new_thread_modal(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        let then = json!({"kind": "open-new-thread", "parent": "f", "mode": "import"});
        close_with(&mut opened, then);
        assert!(new_thread_open(&opened));
        assert_eq!(open_pane(&opened), None, "never an extension modal");
        assert_eq!(reviews(&opened), 0);
    }

    fn chats(
        opened: &Opened,
        chat: &str,
    ) -> usize {
        opened.shell.read_with(&opened.window, |shell, _| {
            let layout = shell.state.layout();
            let shown = chat_panes(layout).into_iter();
            shown.filter(|(_, held)| held == chat).count()
        })
    }

    fn boards(opened: &Opened) -> usize {
        opened
            .shell
            .read_with(&opened.window, |shell, _| panes_of(shell, DW_BOARD).len())
    }

    fn attached(opened: &Opened) -> bool {
        let calls = opened.mock.calls().into_iter();
        let mut scripts = calls.filter_map(|call| match call {
            webview::Call::Eval { script, .. } => Some(script),
            _ => None,
        });
        scripts.any(|script| script.contains("slot.composer.attach"))
    }

    fn on_a_panel(opened: &mut Opened) {
        let panel = sidebar::ExtensionPanel::new("git", "changes");
        let shell = opened.shell.clone();
        shell.update(&mut opened.window, |shell, cx| {
            let mode = sidebar::Mode::Extension(panel);
            shell
                .sidebar
                .update(cx, |sidebar, cx| sidebar.choose_mode(mode, cx));
        });
    }

    fn revealed(opened: &Opened) -> bool {
        sidebar_mode(opened) == sidebar::Mode::Chats
    }

    fn paneled(opened: &Opened) -> bool {
        let panel = sidebar::ExtensionPanel::new("git", "changes");
        sidebar_mode(opened) == sidebar::Mode::Extension(panel)
    }

    fn threaded(opened: &Opened) -> bool {
        chats(opened, "t2") == 1
    }

    fn entered(opened: &Opened) -> bool {
        boards(opened) == 1
    }

    fn tabbed(opened: &Opened) -> bool {
        reviews(opened) == 1
    }

    type Case = (&'static str, fn(&Opened) -> bool);

    const CASES: [Case; 7] = [
        (r#"{"kind":"reveal-folder","folder":"f"}"#, revealed),
        (r#"{"kind":"show-panel","panel":"changes"}"#, paneled),
        (r#"{"kind":"open-thread","thread":"t2"}"#, threaded),
        (r#"{"kind":"enter-folder","folder":"f1"}"#, entered),
        (
            r#"{"kind":"attach","attachmentType":"drawing","blob":"b"}"#,
            attached,
        ),
        (r#"{"kind":"open-ide-tab","tab":"review"}"#, tabbed),
        (
            r#"{"kind":"open-new-thread","parent":"f","mode":"import"}"#,
            new_thread_open,
        ),
    ];

    fn offering(
        cx: &mut TestAppContext,
        then: &str,
    ) -> Opened {
        let mut opened = in_a_chat(cx);
        register_chat(&mut opened);
        if then.contains("reveal-folder") {
            on_a_panel(&mut opened);
        }
        opened.space.show_view(("f1", board()));
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_chat((SPACE, "t2"), "t2");
        });
        opened
    }

    #[gpui::test]
    fn every_follow_up_of_a_dialog_is_run(cx: &mut TestAppContext) {
        for (then, happened) in CASES {
            let mut opened = offering(&mut *cx, then);
            assert!(!happened(&opened), "not before the dialog closes: {then}");
            let before = toasts(&opened);
            close_with(&mut opened, serde_json::from_str(then).unwrap());
            assert!(happened(&opened), "{then}");
            assert_eq!(toasts(&opened), before, "{then}");
            assert_eq!(open_pane(&opened), None, "{then}");
        }
    }

    #[gpui::test]
    fn a_dialog_s_follow_up_stays_in_the_main_window_after_the_user_moved_on(
        cx: &mut TestAppContext
    ) {
        let (then, happened) = CASES[1];
        let mut opened = offering(cx, then);
        opened.shell.update(&mut opened.window, |shell, cx| {
            crate::system::test_support::open_chat(&mut shell.state, "t2");
            shell.refresh(cx);
        });
        let tab = tab_of(&mut opened, "t2");
        let mut pip = float(&mut opened, tab);
        seeded(&mut opened, &records("enabled", "running"));
        click_item(&mut opened, "git.discard");
        pip.update(|window, _| window.activate_window());
        pip.run_until_parked();
        let result = ModalResult {
            then: Some(serde_json::from_str(then).unwrap()),
            ..ModalResult::default()
        };
        page_says(&mut opened, (&page(), Some(result)));
        assert!(happened(&opened), "{then}");
    }

    #[gpui::test]
    fn a_follow_up_the_shell_does_not_know_does_nothing_and_says_nothing(cx: &mut TestAppContext) {
        let cases = [
            json!({"kind": "unheard-of"}),
            json!({"kind": "open-new-thread", "parent": "f", "mode": "clone"}),
        ];
        for then in cases {
            let mut opened = listed(cx);
            seeded(&mut opened, &records("enabled", "running"));
            let before = toasts(&opened);
            close_with(&mut opened, then.clone());
            assert_eq!(toasts(&opened), before, "{then}");
            assert_eq!(open_pane(&opened), None, "{then}");
            assert!(!new_thread_open(&opened), "{then}");
        }
    }

    fn board() -> store::extensions::ViewTarget {
        store::extensions::ViewTarget {
            extension: "dw".into(),
            name: "Deterministic Workflows".into(),
            view: "board".into(),
            on: true,
        }
    }

    #[gpui::test]
    fn a_follow_up_runs_only_when_an_on_close_post_was_made(cx: &mut TestAppContext) {
        let mut opened = listed(cx);
        open(&mut opened, &opening(None, None));
        let before = toasts(&opened);
        let result = ModalResult {
            then: Some(json!({"kind": "open-new-thread", "parent": "f", "mode": "import"})),
            ..ModalResult::default()
        };
        page_says(&mut opened, (&page(), Some(result)));
        assert_eq!(open_pane(&opened), None);
        assert_eq!(
            (toasts(&opened) - before, new_thread_open(&opened)),
            (0, false)
        );
    }
}
