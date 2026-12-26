use std::path::PathBuf;
use std::rc::Rc;

use folderimport::ImportEvent;
use folderpicker::PickerEvent;
use gpui::{AppContext as _, Context, Entity, Window};
use serde_json::json;
use sidebar::{Requests as _, Sink as _};
use store::FolderChoice;

use crate::shell::inbox::signal::data_signal;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::panel::navigation::sidebar::file::directory_ask::DirectoryAsk;
use crate::shell::window::notice::notice_key::NoticeKey;

pub(crate) const IMPORT_FOLDER: ui::FileChoice = ui::FileChoice {
    title: "Select Folder",
    kind: ui::ChoiceKind::Folder,
    filter: None,
};

impl ShellView {
    pub(crate) fn show_folder_import(
        &mut self,
        ask: DirectoryAsk,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.folder_import.is_some() {
            return;
        }
        let view = self.data.view(store::Follower::MAIN);
        let adding: folderimport::Adding = Rc::new(move |folder| view.adding(folder));
        let dialog = cx.new(|cx| {
            folderimport::View::new(
                adding,
                folderimport::Prompt::new(&ask.title, &ask.submit),
                window,
                cx,
            )
        });
        let subscription = cx.subscribe_in(&dialog, window, move |this, _, event, window, cx| {
            this.on_folder_import((&ask, event), window, cx);
        });
        self.subscriptions.push(subscription);
        self.folder_import = Some(dialog);
        cx.notify();
    }

    fn on_folder_import(
        &mut self,
        (ask, event): (&DirectoryAsk, &ImportEvent),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        match event {
            ImportEvent::Add { folder, name } => {
                self.folder_import = None;
                self.run_owner_action(ask, json!({"path": folder, "name": name}), cx);
                cx.notify();
            },
            ImportEvent::Close => {
                self.folder_import = None;
                cx.notify();
            },
            ImportEvent::Browse => self.browse_import_folder(window, cx),
        }
    }

    fn run_owner_action(
        &mut self,
        ask: &DirectoryAsk,
        values: serde_json::Value,
        cx: &mut Context<'_, Self>,
    ) {
        let command = sidebar::Command::OwnerAction {
            space: ask.space.clone(),
            folder: ask.folder.clone(),
            extension: ask.extension.clone(),
            action: ask.action.clone(),
            values: Box::new(sidebar::OwnerValues::Given(values)),
        };
        let sent = self.data.commands(store::Follower::MAIN).dispatch(command);
        self.report_unadded(sent, cx);
    }

    fn browse_import_folder(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if self.data.folder_choice() == FolderChoice::OnHost {
            self.show_remote_folders(cx);
            return;
        }
        let picked = ui::FileChooser::choose(IMPORT_FOLDER, window, cx);
        cx.spawn_in(window, async move |this, cx| {
            let path = first_path(&picked.await)?;
            this.update(cx, |this, cx| this.import_folder_chosen(&path, cx))
                .ok()
        })
        .detach();
    }

    fn import_folder_chosen(
        &mut self,
        path: &str,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(dialog) = &self.folder_import {
            dialog.update(cx, |dialog, cx| dialog.set_folder(path, cx));
        }
    }

    pub(crate) fn report_unadded(
        &mut self,
        sent: Result<(), sidebar::Error>,
        cx: &mut Context<'_, Self>,
    ) {
        let Err(error) = sent else {
            return;
        };
        tracing::warn!(%error, "the folder was not added");
        let notice = (ui::ToastKind::Error, error.to_string());
        self.show_notice(NoticeKey::Command, notice, cx);
    }

    pub(crate) fn folder_added(
        &mut self,
        folder: &str,
        cx: &mut Context<'_, Self>,
    ) {
        self.sidebar
            .update(cx, |sidebar, cx| sidebar.space_added(folder, cx));
        if let Some(dialog) = &self.folder_import {
            dialog.update(cx, |dialog, cx| dialog.added(folder, cx));
        }
    }

    fn show_remote_folders(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        if self.remote_folders.is_some() {
            return;
        }
        let (signal, _) = data_signal::callbacks(&self.requests, &self.data_queued);
        let opened = self
            .data
            .folder_browse(signal)
            .inspect_err(|error| tracing::warn!(%error, "the folder picker could not open"));
        let Ok(browse) = opened else {
            return;
        };
        let picker = cx.new(|_| folderpicker::View::new(browse));
        self.subscriptions
            .push(cx.subscribe(&picker, Self::on_remote_folder));
        self.remote_folders = Some(picker);
        cx.notify();
    }

    fn on_remote_folder(
        &mut self,
        _: Entity<folderpicker::View>,
        event: &PickerEvent,
        cx: &mut Context<'_, Self>,
    ) {
        self.remote_folders = None;
        cx.notify();
        if let PickerEvent::Chosen(path) = event {
            self.import_folder_chosen(path, cx);
        }
    }
}

pub(crate) fn first_path(paths: &[PathBuf]) -> Option<String> {
    paths
        .first()
        .map(|path| path.to_string_lossy().into_owned())
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::Command;

    use super::*;
    use crate::shell::shell_view::test_support::open_shell;
    use crate::system::test_support::answer_choices_with;

    fn ask() -> DirectoryAsk {
        DirectoryAsk {
            space: sidebar::ProjectId::from("p"),
            folder: None,
            extension: "git".into(),
            action: "git.add-repo".into(),
            title: "Add repository".into(),
            submit: "Add repository".into(),
        }
    }

    fn asking() -> Command {
        Command::OwnerAction {
            space: sidebar::ProjectId::from("p"),
            folder: None,
            extension: "git".into(),
            action: "git.add-repo".into(),
            values: Box::new(sidebar::OwnerValues::Directory {
                title: "Add repository".into(),
                submit: "Add repository".into(),
            }),
        }
    }

    fn dialog_open(opened: &mut crate::shell::shell_view::test_support::Opened) -> bool {
        opened.window.run_until_parked();
        opened
            .shell
            .update(&mut opened.window, |shell, _| shell.folder_import.is_some())
    }

    #[gpui::test]
    fn import_a_repo_opens_develop_s_add_repository_dialog_not_the_chooser(
        cx: &mut TestAppContext
    ) {
        let asked = answer_choices_with(cx, &["/srv/app"]);
        let mut opened = open_shell(cx);
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell.on_sidebar_command(&asking(), window, cx);
            });
        assert!(
            dialog_open(&mut opened),
            "Import a repo asks in a dialog first"
        );
        assert!(asked.borrow().is_empty(), "no chooser before Browse");
        let dialog = opened
            .shell
            .update(&mut opened.window, |shell, _| shell.folder_import.clone());
        let dialog = dialog.unwrap();
        opened.window.update(|_, cx| {
            dialog.update(cx, |_, cx| cx.emit(ImportEvent::Browse));
        });
        opened.window.run_until_parked();
        assert_eq!(*asked.borrow(), [IMPORT_FOLDER]);
    }

    #[gpui::test]
    fn the_added_folder_closes_the_dialog_that_asked_for_it(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell.show_folder_import(ask(), window, cx);
                shell.import_folder_chosen("/srv/app", cx);
                shell.folder_added("/srv/app", cx);
            });
        assert!(
            !dialog_open(&mut opened),
            "the space exists, the dialog closes"
        );
    }

    #[gpui::test]
    fn adding_a_folder_hands_it_to_the_owner_and_closes_the_dialog(cx: &mut TestAppContext) {
        let mut opened = open_shell(cx);
        opened
            .shell
            .update_in(&mut opened.window, |shell, window, cx| {
                shell.show_folder_import(ask(), window, cx);
            });
        let dialog = opened
            .shell
            .update(&mut opened.window, |shell, _| shell.folder_import.clone())
            .unwrap();
        let add = ImportEvent::Add {
            folder: "/srv/app".into(),
            name: String::new(),
        };
        opened
            .window
            .update(|_, cx| dialog.update(cx, |_, cx| cx.emit(add)));
        assert!(!dialog_open(&mut opened), "the owner has the folder");
    }

    type FirstPath = (&'static [&'static str], Option<&'static str>);

    const FIRST_PATHS: [FirstPath; 2] = [(&["/a/one", "/a/two"], Some("/a/one")), (&[], None)];

    #[test]
    fn the_first_picked_path_is_the_one_kept_and_an_empty_pick_keeps_nothing() {
        for (picked, first) in FIRST_PATHS {
            let picked: Vec<PathBuf> = picked.iter().map(PathBuf::from).collect();
            assert_eq!(first_path(&picked).as_deref(), first, "{picked:?}");
        }
    }
}
