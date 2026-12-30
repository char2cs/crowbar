use std::path::PathBuf;

use gpui::{ClipboardItem, Context, Window};
use ideshell::PathAction;
use ui::ToastKind;

use crate::panes::strip::tracking::focus::ide_owner::owner_of_pane;
use crate::panes::surface::kinds::host::pane_spec::PaneSpec;
use crate::shell::inbox::signal::logged::emit;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::drive::commands::pane::pane_commands::ShellView;
use crate::shell::window::notice::notice_key::NoticeKey;

use super::reveal_event::RevealEvent;
use crate::shell::shell_view::drive::commands::global::navigation::reveal_target;

const A_FILE: &str = "a file";
const OTHER_WORKSPACE: &str = "That file belongs to a different workspace";

const OPEN_FILES: ui::FileChoice = ui::FileChoice {
    title: "Open File",
    kind: ui::ChoiceKind::Files,
    filter: None,
};

impl ShellView {
    pub(crate) fn reveal_workspace_path(
        &self,
        (seat, relative): (Seat, &str),
    ) {
        let Some(root) = self.data.workspace_root(self.follower_of(seat)) else {
            return emit(&RevealEvent::NeedsWorkspace);
        };
        let Some(target) = reveal_target::reveal_target(&root, relative) else {
            return emit(&RevealEvent::LeftWorkspace { path: relative });
        };
        if let Err(error) = platform::reveal_in_file_manager(&target) {
            emit(&RevealEvent::Unopened { error: &error });
        }
    }

    pub(crate) fn act_on_path(
        &mut self,
        (action, relative): (PathAction, &str),
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        if PathAction::is_virtual(relative) {
            return Self::act_on_virtual_path(action, relative, cx);
        }
        let seat = self.seat_of_window(window);
        match action {
            PathAction::CopyRelativePath => {
                cx.write_to_clipboard(ClipboardItem::new_string(relative.to_owned()));
            },
            PathAction::CopyPath => self.copy_absolute((seat, relative), cx),
            PathAction::Reveal => self.reveal_workspace_path((seat, relative)),
            PathAction::OpenInTerminal => {
                let folder = relative.rsplit_once('/').map_or("", |(folder, _)| folder);
                self.open_terminal_at((seat, folder), cx);
            },
            _ => {},
        }
    }

    fn act_on_virtual_path(
        action: PathAction,
        path: &str,
        cx: &mut Context<'_, Self>,
    ) {
        let copies = matches!(action, PathAction::CopyPath | PathAction::CopyRelativePath);
        if copies {
            cx.write_to_clipboard(ClipboardItem::new_string(path.to_owned()));
        }
    }

    fn copy_absolute(
        &self,
        (seat, relative): (Seat, &str),
        cx: &mut Context<'_, Self>,
    ) {
        let Some(root) = self.data.workspace_root(self.follower_of(seat)) else {
            tracing::info!("copying a full path needs a workspace on this computer");
            return;
        };
        let full = root.join(relative).to_string_lossy().into_owned();
        cx.write_to_clipboard(ClipboardItem::new_string(full));
    }

    pub(crate) fn open_workspace_file(
        &mut self,
        (seat, path): (Seat, &str),
        cx: &mut Context<'_, Self>,
    ) {
        let Some(chat) = self.owner_for(seat, A_FILE) else {
            return;
        };
        self.open_spec(PaneSpec::editor(&chat, path), cx);
    }

    pub(crate) fn drop_file(
        &mut self,
        (path, listed_by, onto): (&str, &str, &protocol::PaneId),
        cx: &mut Context<'_, Self>,
    ) {
        let Some(chat) = self.chat_dropped_on(onto) else {
            return;
        };
        if !self.state.shares_workspace(listed_by, &chat) {
            let notice = (ToastKind::Error, OTHER_WORKSPACE.to_owned());
            return self.show_notice(NoticeKey::Command, notice, cx);
        }
        if let Some(spec) = dropped_file(&chat, path) {
            self.state.open_spec_onto((spec, onto));
        }
    }

    pub(crate) fn drop_host_files(
        &mut self,
        (paths, onto): (&[PathBuf], &protocol::PaneId),
    ) {
        let Some(chat) = self.chat_dropped_on(onto) else {
            return;
        };
        let files = &self.ports.bytes;
        for path in paths.iter().filter(|path| !files.is_folder(path)) {
            match PaneSpec::host_file(&chat, &path.to_string_lossy()) {
                Ok(spec) => self.state.open_spec_onto((spec, onto)),
                Err(error) => tracing::warn!(%error, "the dropped file could not be described"),
            }
        }
    }

    fn chat_dropped_on(
        &self,
        onto: &protocol::PaneId,
    ) -> Option<String> {
        let chat = owner_of_pane(self.state.layout(), onto);
        if chat.is_none() {
            tracing::info!("a dropped file needs a pane with a chat");
        }
        chat
    }

    pub(crate) fn preview_workspace_file(
        &mut self,
        (seat, path): (Seat, &str),
        cx: &mut Context<'_, Self>,
    ) {
        let Some(chat) = self.owner_for(seat, A_FILE) else {
            return;
        };
        match PaneSpec::editor(&chat, path) {
            Ok(spec) => self.state.preview_spec(spec),
            Err(error) => tracing::warn!(%error, "the file could not be described"),
        }
        self.refresh(cx);
    }

    pub(crate) fn open_file_from_disk(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(chat) = self.owner_for(self.seat_of_window(window), A_FILE) else {
            return;
        };
        let picked = ui::FileChooser::choose(OPEN_FILES, window, cx);
        cx.spawn_in(window, async move |this, cx| {
            let paths = picked.await;
            this.update(cx, |this, cx| this.open_host_files(&chat, &paths, cx))
                .ok()
        })
        .detach();
    }

    fn open_host_files(
        &mut self,
        chat: &str,
        paths: &[PathBuf],
        cx: &mut Context<'_, Self>,
    ) {
        for path in paths {
            let spec = PaneSpec::host_file(chat, &path.to_string_lossy());
            self.following_focus(cx, |this, cx| this.open_spec(spec, cx));
        }
    }
}

fn dropped_file(
    chat: &str,
    path: &str,
) -> Option<PaneSpec> {
    PaneSpec::editor(chat, path)
        .inspect_err(|error| tracing::warn!(%error, "the dropped file could not be described"))
        .ok()
}

#[cfg(test)]
mod tests {
    use std::path::Path;
    use std::sync::Arc;

    use gpui::TestAppContext;
    use layoutview::LayoutEvent;

    use super::*;
    use crate::panes::strip::tracking::focus::open_chats::panes_showing;
    use crate::panes::surface::kinds::core::core_panes::EDITOR;
    use crate::panes::surface::kinds::core::core_panes::THREAD_ID;
    use crate::shell::shell_view::test_support::open_shell;
    use crate::shell::shell_view::test_support::panes_of;
    use crate::system::test_support::answer_choices_with;
    use crate::system::test_support::open_chat_beside;

    #[gpui::test]
    fn open_file_asks_develop_s_chooser_and_opens_every_picked_file(cx: &mut TestAppContext) {
        let asked = answer_choices_with(cx, &["/a/one.md", "/a/two.md"]);
        let mut opened = open_shell(cx);
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, ShellView::open_file_from_disk);
        opened.window.run_until_parked();
        assert_eq!(*asked.borrow(), [OPEN_FILES]);
        let editors = shell.read_with(&opened.window, |shell, _| panes_of(shell, EDITOR).len());
        assert_eq!(editors, 2, "one editor per picked file");
    }

    fn dropped_onto(
        cx: &mut TestAppContext,
        onto: &str,
    ) -> (Vec<String>, usize) {
        let mut opened = open_shell(cx);
        for (chat, workspace) in [("t1", "w1"), ("t2", "w2"), ("t3", "w1")] {
            opened.space.know_workspace((chat, workspace));
        }
        let shell = opened.shell.clone();
        shell.update_in(&mut opened.window, |shell, window, cx| {
            open_chat_beside(&mut shell.state, "t2");
            open_chat_beside(&mut shell.state, "t3");
            shell.refresh(cx);
            let layout = shell.state.layout();
            let onto = panes_showing(layout, &[onto.to_owned()]).remove(0);
            let before = shell.notices.read(cx).len();
            shell.on_layout(&readme_of_t1(onto), window, cx);
            (editor_chats(shell), shell.notices.read(cx).len() - before)
        })
    }

    fn editor_chats(shell: &ShellView) -> Vec<String> {
        let panes = panes_of(shell, EDITOR).into_iter();
        let held = panes.filter_map(|pane| shell.state.layout().pane(&pane));
        let chats = held.filter_map(|instance| instance.params.get(THREAD_ID));
        chats.map(str::to_owned).collect()
    }

    fn readme_of_t1(onto: protocol::PaneId) -> LayoutEvent {
        let (path, chat) = ("README.md".into(), "t1".into());
        LayoutEvent::OpenFile { path, chat, onto }
    }

    type Dropped = (&'static str, &'static [&'static str], usize);

    const DROPS: [Dropped; 3] = [("t1", &["t1"], 0), ("t3", &["t3"], 0), ("t2", &[], 1)];

    #[gpui::test]
    fn files_dropped_from_the_desktop_open_in_the_pane_they_landed_on_but_folders_do_not(
        cx: &mut TestAppContext
    ) {
        let mut opened = open_shell(cx);
        let shell = opened.shell.clone();
        let files = crate::system::test_support::MemoryFiles::default();
        files.seed(Path::new("/Users/me/folder/a.md"), "");
        let chats = shell.update_in(&mut opened.window, |shell, window, cx| {
            shell.ports.bytes = Arc::new(files);
            open_chat_beside(&mut shell.state, "t2");
            shell.refresh(cx);
            let onto = panes_showing(shell.state.layout(), &["t2".to_owned()]).remove(0);
            let paths = vec![
                PathBuf::from("/Users/me/notes.md"),
                PathBuf::from("/Users/me/folder"),
            ];
            shell.on_layout(&LayoutEvent::OpenHostFiles { paths, onto }, window, cx);
            editor_chats(shell)
        });
        assert_eq!(chats, ["t2"], "one editor, in t2's group");
    }

    #[gpui::test]
    fn a_dropped_file_opens_only_in_a_pane_of_the_workspace_that_listed_it(
        cx: &mut TestAppContext
    ) {
        for (onto, editors, said) in DROPS {
            let (opened, notices) = dropped_onto(&mut *cx, onto);
            assert_eq!(opened, editors, "onto {onto}");
            assert_eq!(notices, said, "onto {onto}: said");
        }
    }
}
