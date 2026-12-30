use editorview::DocumentRequest;
use protocol::PaneId;

use crate::shell::inbox::request::shell_request::ShellRequest;
use crate::shell::shell_state::seat::Seat;
use crate::shell::shell_view::ShellView;
use crate::shell::shell_view::panel::navigation::sidebar::panel::sidebar_action::{
    SidebarAction, action_for,
};

impl ShellView {
    pub(super) fn seat_of_request(
        &self,
        request: &ShellRequest,
    ) -> Seat {
        match request {
            ShellRequest::Sidebar(seat, command) => sidebar_seat(*seat, command),
            ShellRequest::Command(seat, _) | ShellRequest::Contextual(seat, _) => *seat,
            ShellRequest::Terminal { pane, .. }
            | ShellRequest::TerminalSession { pane, .. }
            | ShellRequest::Browse { pane, .. }
            | ShellRequest::Link { pane, .. }
            | ShellRequest::IdeMenuChoice { chat: pane, .. }
            | ShellRequest::ReloadDiscarding(pane) => self.seat_of_pane(pane),
            ShellRequest::Document(request) => {
                document_pane(request).map_or(Seat::Main, |pane| self.seat_of_pane(pane))
            },
            ShellRequest::Closing(_)
            | ShellRequest::ResumeClosing
            | ShellRequest::NameNextUntitled => self.closing_seat(),
            ShellRequest::Startup(_)
            | ShellRequest::SelectProject(_)
            | ShellRequest::DataChanged
            | ShellRequest::Outcome(_)
            | ShellRequest::KeymapChanged
            | ShellRequest::PaneSettingsChanged
            | ShellRequest::AppearanceChanged
            | ShellRequest::SettingsWebviewMoved
            | ShellRequest::ExtensionSettings(_)
            | ShellRequest::Agent(_)
            | ShellRequest::FirstRun(_) => Seat::Main,
        }
    }

    pub(crate) fn closing_seat(&self) -> Seat {
        let pending = self.closes.current();
        let dirty = pending.and_then(|pending| pending.dirty().first());
        dirty.map_or(Seat::Main, |pane| self.seat_of_pane(pane))
    }
}

fn sidebar_seat(
    seat: Seat,
    command: &sidebar::Command,
) -> Seat {
    action_for(command).map_or(Seat::Main, |action| action_seat(seat, &action))
}

const fn action_seat(
    seat: Seat,
    action: &SidebarAction,
) -> Seat {
    match action {
        SidebarAction::OpenFile(_)
        | SidebarAction::PreviewFile(_)
        | SidebarAction::Reveal(_)
        | SidebarAction::SetFileTreeFlag { .. }
        | SidebarAction::RowItem
        | SidebarAction::Unserved => seat,
        SidebarAction::Open(..)
        | SidebarAction::OpenSettings
        | SidebarAction::EditTheme
        | SidebarAction::ReopenClosedTab
        | SidebarAction::SetSidebarSide(_)
        | SidebarAction::OpenHosts
        | SidebarAction::AddHost
        | SidebarAction::EnterFolder(_)
        | SidebarAction::OwnerDirectory(_)
        | SidebarAction::ChooseSpaceFolder(_)
        | SidebarAction::NewThread(_) => Seat::Main,
    }
}

const fn document_pane(request: &DocumentRequest) -> Option<&PaneId> {
    match request {
        DocumentRequest::Read { pane, .. }
        | DocumentRequest::Retry { pane }
        | DocumentRequest::Dirty { pane, .. }
        | DocumentRequest::Save { pane }
        | DocumentRequest::SaveGone { pane }
        | DocumentRequest::StillGone { pane }
        | DocumentRequest::SaveAsFree { pane, .. }
        | DocumentRequest::SaveAsTaken { pane, .. }
        | DocumentRequest::SaveAsFailed { pane, .. }
        | DocumentRequest::RereadFailed { pane, .. }
        | DocumentRequest::SaveConflicted { pane }
        | DocumentRequest::Paused { pane }
        | DocumentRequest::Saved { pane, .. }
        | DocumentRequest::SavedAs { pane, .. }
        | DocumentRequest::DiskRead { pane, .. }
        | DocumentRequest::Reloaded { pane, .. }
        | DocumentRequest::DiskMissing { pane, .. }
        | DocumentRequest::CompareFailed { pane }
        | DocumentRequest::PageEdited { pane, .. }
        | DocumentRequest::ShowSource { pane }
        | DocumentRequest::ShowRich { pane }
        | DocumentRequest::Preview { pane }
        | DocumentRequest::Definition { pane, .. }
        | DocumentRequest::DefinitionOutside { pane, .. }
        | DocumentRequest::SaveAbandoned { pane }
        | DocumentRequest::SaveFailed { pane, .. } => Some(pane),
        DocumentRequest::Said(_) => None,
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use keymap::ShellCommand;

    use super::*;
    use crate::shell::shell_view::pips::test_support::{float, tab_of, tabs, with_two_tabs};

    #[gpui::test]
    fn a_request_lands_in_the_window_of_the_pane_or_seat_it_names(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let [floated, docked] = [tabs(&opened)[0], tabs(&opened)[1]];
        let _pip = float(&mut opened, floated);
        let first = |tab| tab_of(&opened, tab).expect("a tab").pane_ids()[0].clone();
        let [inside, outside] = [first(floated), first(docked)];
        let pinned = Seat::Pinned(floated);
        let file = || sidebar::Command::OpenFile("a.rs".into());
        let save = |pane: &PaneId| DocumentRequest::Save { pane: pane.clone() };
        let cases = [
            (ShellRequest::Sidebar(pinned, file()), pinned),
            (
                ShellRequest::Sidebar(pinned, sidebar::Command::OpenSettings),
                Seat::Main,
            ),
            (
                ShellRequest::Command(pinned, ShellCommand::NewTerminal),
                pinned,
            ),
            (ShellRequest::Document(save(&inside)), pinned),
            (ShellRequest::Document(save(&outside)), Seat::Main),
            (
                ShellRequest::Document(DocumentRequest::SaveAbandoned {
                    pane: inside.clone(),
                }),
                pinned,
            ),
            (ShellRequest::DataChanged, Seat::Main),
            (ShellRequest::ResumeClosing, Seat::Main),
        ];
        let located = opened.shell.read_with(&opened.window, |shell, _| {
            let requests = cases
                .iter()
                .map(|(request, _)| shell.seat_of_request(request));
            requests.collect::<Vec<_>>()
        });
        let wanted: Vec<Seat> = cases.iter().map(|(_, seat)| *seat).collect();
        assert_eq!(located, wanted);
    }

    #[gpui::test]
    fn a_file_opened_from_a_floating_sidebar_opens_in_that_window_s_tab(cx: &mut TestAppContext) {
        let mut opened = with_two_tabs(cx);
        let floated = tabs(&opened)[0];
        let pip = float(&mut opened, floated);
        let before = tab_of(&opened, floated).expect("a tab").pane_ids().len();
        let file = sidebar::Command::OpenFile("README.md".into());
        let request = ShellRequest::Sidebar(Seat::Pinned(floated), file);
        opened.shell.update(&mut opened.window, |shell, _| {
            shell.requests.try_send(request).expect("queued");
        });
        pip.run_until_parked();
        let after = tab_of(&opened, floated).expect("a tab").pane_ids().len();
        assert_eq!(after, before + 1, "the file joined the floating tab");
    }
}
