use gpui::Context;
use keymap::{ExtensionCommand, Opens};
use layout::Command;
use panehost::Offer;
use protocol::{PaneId, Params};
use sidebar::{ExtensionPanel, Mode};
use store::extensions::{ActionTarget, When};

use crate::panes::strip::tracking::focus::focused_chat::chat_of_tab;
use crate::panes::strip::tracking::focus::tab_context::tab_context;
use crate::shell::shell_view::ShellView;

impl ShellView {
    pub(crate) fn run_extension_command(
        &mut self,
        command: &ExtensionCommand,
        cx: &mut Context<'_, Self>,
    ) {
        self.following_focus(cx, |this, cx| this.perform_extension_command(command, cx));
    }

    pub(crate) fn run_named_from(
        &mut self,
        sender: &PaneId,
        (name, params): (&str, Params),
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let opens = self.state.host().ide_tab_opened_by(name);
        let declared = self.keymap.extension_command(name).cloned();
        if opens.is_none() && declared.is_none() {
            return false;
        }
        let pane = sender.clone();
        self.apply_guarded(vec![Command::FocusPane { pane }], cx);
        match (opens, declared) {
            (Some(tab), _) => self.open_tab_from(sender, (&tab, params), cx),
            (None, Some(declared)) => self.run_extension_command(&declared, cx),
            (None, None) => {},
        }
        true
    }

    fn perform_extension_command(
        &mut self,
        command: &ExtensionCommand,
        cx: &mut Context<'_, Self>,
    ) {
        let covered_by_a_card = self.new_thread.is_some() || self.pane_modal.is_some();
        if self.gated(cx) || covered_by_a_card {
            return;
        }
        if command.opens.is_some() && !self.offered_here(command) {
            tracing::info!(command = %command.id, "the command is not offered here");
            return;
        }
        match &command.opens {
            Some(Opens::IdeTab(_)) => {
                self.open_extension_command(&command.id, Params::default(), cx);
            },
            Some(Opens::Sidebar(panel)) => self.show_sidebar_panel(&command.extension, panel, cx),
            None => self.post_extension_action(command),
        }
    }

    fn offered_here(
        &self,
        command: &ExtensionCommand,
    ) -> bool {
        let layout = self.state.layout();
        let shown = self.state.showing();
        let focused = shown.and_then(|shown| chat_of_tab(layout, shown));
        let followed = focused.filter(|chat| self.data.chat_project(chat).is_some());
        let owned = followed
            .as_deref()
            .and_then(|chat| self.data.chat_owned_folder(chat));
        let folder = self
            .viewed_folder()
            .or_else(|| owned.as_ref().map(|owned| owned.folder.clone()));
        let target = ActionTarget {
            space: Some(self.space_of_seat(self.state.seat())),
            thread: followed,
            folder,
        };
        let stands_under = owned.as_ref().map(|owned| owned.extension.as_str());
        self.declared_when(command)
            .admits(&target, stands_under, &command.extension)
    }

    fn viewed_folder(&self) -> Option<String> {
        let shown = self.state.showing();
        let context = tab_context(self.state.layout(), shown, shown?.focused()?)?;
        (context.offer == Offer::Folder).then_some(context.value)
    }

    fn declared_when(
        &self,
        command: &ExtensionCommand,
    ) -> When {
        let space = self.space_of_seat(self.state.seat());
        let Some(host) = self.host_of_space(&space) else {
            return When::default();
        };
        let entries = self.ports.extensions.on(&host).entries();
        let declared = entries
            .into_iter()
            .filter(|entry| entry.id == command.extension)
            .flat_map(|entry| entry.commands)
            .find(|declared| declared.id == command.id);
        declared.map_or_else(When::default, |declared| declared.when)
    }

    fn show_sidebar_panel(
        &self,
        extension: &str,
        panel: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let mode = Mode::Extension(ExtensionPanel::new(extension, panel));
        self.sidebar_of(self.state.seat())
            .update(cx, |sidebar, cx| sidebar.choose_mode(mode, cx));
    }

    fn post_extension_action(
        &self,
        command: &ExtensionCommand,
    ) {
        let seat = self.state.seat();
        let window = (self.follower_of(seat), &*self.space_of_seat(seat));
        if self
            .data
            .run_extension_command(&command.extension, &command.id, window)
        {
            return;
        }
        tracing::info!(command = %command.id, "no surface to run the command from");
    }
}

#[cfg(test)]
mod tests {
    use daemonapi::FakeDaemon;
    use gpui::TestAppContext;
    use keymap::ExtensionCommand;
    use protocol::Params;

    use crate::panes::strip::tracking::focus::focused_chat::focused_chat;
    use crate::panes::surface::kinds::core::core_panes::CHAT;
    use crate::panes::surface::kinds::core::core_panes::{FOLDER_ID, folder_type};
    use crate::shell::shell_view::pips::test_support::popped;
    use crate::shell::shell_view::test_support::{
        Opened, SPACE, open_shell, open_shell_to, panes_of, review_command, run_extension,
    };
    use crate::system::test_support::{GIT_REVIEW, local};

    const CASES: [(&str, bool, usize); 4] = [
        ("folder", true, 0),
        ("thread", true, 1),
        ("thread", false, 0),
        ("space", false, 1),
    ];

    fn count(
        opened: &Opened,
        kind: &str,
    ) -> usize {
        opened
            .shell
            .read_with(&opened.window, |shell, _| panes_of(shell, kind).len())
    }

    #[gpui::test]
    fn an_ide_tab_command_opens_its_tab_once_and_a_command_with_no_core_target_opens_nothing(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_shell(cx);
        let plain = ExtensionCommand {
            opens: None,
            id: "git.sync".to_owned(),
            ..review_command()
        };
        run_extension(&mut opened, &plain);
        assert_eq!(count(&opened, GIT_REVIEW), 0, "an action opens no tab");
        for _ in 0..2 {
            run_extension(&mut opened, &review_command());
        }
        assert_eq!(count(&opened, GIT_REVIEW), 1, "one review tab");
        assert_eq!(count(&opened, CHAT), 1, "the chat stays");
    }

    fn declaring(
        cx: &mut TestAppContext,
        when: &str,
    ) -> Opened {
        let daemon = FakeDaemon::shared();
        let contributed = format!(
            r#"{{"extensions":[{{"id":"git","name":"Git","commands":[{{"id":"git.openReview","when":["{when}"],"opens":{{"ideTab":"review"}}}}]}}]}}"#
        );
        daemon.ok("GET", "/v1/extensions/contributions", &contributed);
        daemon.ok(
            "GET",
            "/v1/extensions",
            r#"{"extensions":[],"safeMode":{"active":false,"blamed":[]}}"#,
        );
        daemon.ok("GET", "/v1/permissions", "[]");
        daemon.ok("GET", "/v1/settings", "[]");
        let (mut opened, extensions) = open_shell_to(cx, &daemon);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.data.list_projects(&[SPACE]);
        });
        let followed = extensions.on(&local());
        opened.streams.block_on(followed.connect()).unwrap();
        opened.window.run_until_parked();
        opened
    }

    fn hold_the_chat(opened: &mut Opened) {
        opened.shell.update(&mut opened.window, |shell, _| {
            let chat = focused_chat(shell.state.layout(), &shell.state.space()).unwrap();
            shell.data.list_chat((SPACE, &chat), "a chat");
        });
    }

    fn view_a_folder(opened: &mut Opened) {
        opened.shell.update(&mut opened.window, |shell, _| {
            let params = Params::default()
                .with(FOLDER_ID, "f1")
                .and_then(|params| params.with("extension", "git"))
                .and_then(|params| params.with("view", "board"))
                .unwrap();
            shell.state.open_view(folder_type().unwrap(), params);
        });
        opened.window.run_until_parked();
    }

    #[gpui::test]
    fn a_folder_view_is_a_folder_for_a_command_that_opens_something(cx: &mut TestAppContext) {
        let mut opened = declaring(cx, "folder");
        view_a_folder(&mut opened);
        let offered = opened.shell.read_with(&opened.window, |shell, _| {
            shell.offered_here(&review_command())
        });
        assert!(offered);
    }

    #[gpui::test]
    fn a_command_that_opens_something_runs_only_where_its_own_when_holds(cx: &mut TestAppContext) {
        for (when, held, reviews) in CASES {
            let mut opened = declaring(cx, when);
            held.then(|| hold_the_chat(&mut opened));
            run_extension(&mut opened, &review_command());
            assert_eq!(count(&opened, GIT_REVIEW), reviews, "{when}");
        }
    }

    const ACTION: &str = "/v1/ext/git/action";
    const SHORTCUT: &str = r#"{"extensions":[{"id":"git","name":"Git","commands":[{"id":"git.sync","when":["thread"],"keybinding":"mod+9"}]}]}"#;

    #[gpui::test]
    fn a_shortcut_runs_against_the_thread_of_the_window_it_was_pressed_in(cx: &mut TestAppContext) {
        let mut popped = popped(cx, SHORTCUT);
        popped.daemon.ok("POST", ACTION, r#"{"value":"{}"}"#);
        popped.use_window();
        popped.pip.simulate_keystrokes("secondary-9");
        popped.drive();
        popped.use_main_window();
        popped.opened.window.simulate_keystrokes("secondary-9");
        popped.drive();
        let posted = popped.posted();
        let threads: Vec<&str> = posted
            .iter()
            .filter_map(|body| body["threadId"].as_str())
            .collect();
        assert_eq!(threads, ["t2", "t1"]);
    }
}
