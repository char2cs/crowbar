use gpui::{Context, Window};
use sidebar::{Command, Host, HostChoice as _, HostId, HostKind, Sink as _};

use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::drive::events::notice::first_run::space_name::space_name;
use crate::shell::shell_view::panel::navigation::sidebar::folder::folder_import::{
    IMPORT_FOLDER, first_path,
};

impl ShellView {
    pub(super) fn choose_first_folder(
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        let picked = ui::FileChooser::choose(IMPORT_FOLDER, window, cx);
        cx.spawn_in(window, async move |this, cx| {
            let path = first_path(&picked.await)?;
            this.update(cx, |this, cx| this.first_folder_chosen(path, cx))
                .ok()
        })
        .detach();
    }

    fn first_folder_chosen(
        &mut self,
        path: String,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some(oobe) = self.first_run.view() {
            oobe.update(cx, |oobe, cx| oobe.set_folder(chosen_folder(path), cx));
        }
    }

    pub(super) fn create_first_space(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let shown = self.first_run.view();
        let Some(folder) = shown.and_then(|oobe| oobe.read(cx).folder().cloned()) else {
            return;
        };
        let theme = self.first_run.picked_theme(cx).unwrap_or_default();
        let sent =
            store::theme_text(&theme).and_then(|theme| self.create_local_space(folder, theme));
        if let Err(error) = &sent {
            self.tell_first_run(&error.to_string(), cx);
        }
        self.report_unadded(sent, cx);
    }

    fn create_local_space(
        &self,
        folder: oobe::ChosenFolder,
        theme: String,
    ) -> Result<(), sidebar::Error> {
        let Some(host) = self.local_host_id() else {
            return Ok(());
        };
        let command = Command::CreateThemedSpace {
            name: folder.name,
            folder: folder.path,
            host,
            theme,
        };
        self.data.commands(store::Follower::MAIN).dispatch(command)
    }

    fn local_host_id(&self) -> Option<HostId> {
        local_host(self.data.view(store::Follower::MAIN).hosts())
    }
}

fn local_host(hosts: Vec<Host>) -> Option<HostId> {
    hosts
        .into_iter()
        .find(|host| host.kind == HostKind::Local)
        .map(|host| host.id)
}

fn chosen_folder(path: String) -> oobe::ChosenFolder {
    let name = space_name(&path).unwrap_or_else(|| path.clone());
    oobe::ChosenFolder { path, name }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::HostState;

    use super::*;
    use crate::shell::shell_view::test_support::open_shell;
    use crate::system::test_support::answer_choices_with;

    fn host(
        id: &str,
        kind: HostKind,
    ) -> Host {
        Host {
            id: HostId::from(id),
            name: id.to_owned(),
            kind,
            state: HostState::Unknown,
            endpoint: None,
        }
    }

    #[gpui::test]
    fn the_first_run_folder_comes_from_the_native_picker(cx: &mut TestAppContext) {
        let asked = answer_choices_with(cx, &["/work/acme"]);
        let mut opened = open_shell(cx);
        let view = opened.shell.update_in(&mut opened.window, |shell, _, cx| {
            shell.data.sync_projects();
            shell.update_landing(cx);
            shell.first_run.view().cloned().expect("first run")
        });
        view.update(&mut opened.window, |_, cx| {
            cx.emit(oobe::Event::ChooseFolder);
        });
        opened.window.run_until_parked();
        let folder = view.read_with(&opened.window, |view, _| view.folder().cloned());
        let acme = oobe::ChosenFolder {
            path: "/work/acme".into(),
            name: "acme".into(),
        };
        assert_eq!(folder, Some(acme));
        assert_eq!(*asked.borrow(), [IMPORT_FOLDER]);
        let dialog = opened
            .shell
            .read_with(&opened.window, |shell, _| shell.folder_import.is_some());
        assert!(!dialog, "no dialog between the button and the picker");
    }

    #[test]
    fn a_chosen_folder_is_named_after_itself_or_else_its_path() {
        const CASES: [(&str, &str); 2] = [("/work/acme/", "acme"), ("/", "/")];
        for (path, name) in CASES {
            assert_eq!(chosen_folder(path.to_owned()).name, name, "{path}");
        }
    }

    #[test]
    fn the_first_space_goes_to_this_computers_own_daemon() {
        let hosts = vec![host("box", HostKind::Remote), host("here", HostKind::Local)];
        assert_eq!(local_host(hosts), Some(HostId::from("here")));
        assert_eq!(local_host(vec![host("box", HostKind::Remote)]), None);
        assert_eq!(local_host(Vec::new()), None);
    }
}
