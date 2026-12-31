use gpui::Context;
use sheet::{Alert, Request};
use sidebar::{Command, Intent, ProjectId, RowId, SpaceIcon};
use slotview::SpaceAction;

use crate::ask::asked::Asked;
use crate::ask::purpose::Purpose;
use crate::view::View;
use crate::view::event::Event;

const RENAME: &str = "Rename";
const NEW_FOLDER: (&str, &str) = ("New folder", "Create");

impl View {
    pub(crate) fn perform(
        &mut self,
        intent: Intent,
        cx: &mut Context<'_, Self>,
    ) {
        match intent {
            Intent::StartRename(row) => self.ask_row_name(row, cx),
            Intent::RequestRemoval(row) => self.request_removal(&row, cx),
            Intent::Keep(row) => self.keep(&row, cx),
            Intent::RequestProjectRemoval(space) => self.ask_deletion(space, cx),
            Intent::RenameSpace(space) => self.ask_space_name(space, cx),
            Intent::ChangeSpaceIcon(space) => self.ask_icon(space, cx),
            Intent::NewFolderIn(space) => self.ask_folder_name((space, None), cx),
            Intent::OwnerActionIn(space, action) => self.run_space_action(space, &action, cx),
            Intent::StartCreateSpace => self.browse_for(Purpose::Space, cx),
            Intent::Ask(question) => self.put(Asked::question(question), cx),
            Intent::SendOnceConfirmed(asked) => {
                let (confirm, command) = *asked;
                self.put(Asked::confirm(&confirm, command), cx);
            },
            Intent::Send(command) => self.send_picked(command, cx),
            other => tracing::warn!(?other, "a phone has no such thing"),
        }
    }

    fn send_picked(
        &mut self,
        command: Command,
        cx: &mut Context<'_, Self>,
    ) {
        match command {
            Command::Thread(_) | Command::NewThread(_) => cx.emit(Event::NewThread { command }),
            Command::OpenHostSettings(host) => cx.emit(Event::PairAgain { host }),
            Command::CreateFolder(within) => self.ask_folder_here(within, cx),
            command => self.run_or_send(command, cx),
        }
    }

    pub(crate) fn put(
        &mut self,
        (asked, alert): (Asked, Alert),
        cx: &mut Context<'_, Self>,
    ) {
        self.asked = Some((asked, alert.clone()));
        Self::ask(Request::Alert(alert), cx);
    }

    fn put_named(
        &mut self,
        asked: Asked,
        (words, name): ((&str, &str), &str),
        cx: &mut Context<'_, Self>,
    ) {
        let alert = asked.named(words, name);
        self.put((asked, alert), cx);
    }

    fn ask_row_name(
        &mut self,
        id: RowId,
        cx: &mut Context<'_, Self>,
    ) {
        let name = self.shelf.listed(&id).map(|(_, row)| row.label);
        let words = (RENAME, RENAME);
        self.put_named(Asked::RowName(id), (words, &name.unwrap_or_default()), cx);
    }

    fn ask_space_name(
        &mut self,
        space: ProjectId,
        cx: &mut Context<'_, Self>,
    ) {
        let name = self.shelf.name_of(&space);
        let words = ("Rename space", RENAME);
        self.put_named(Asked::SpaceName(space), (words, &name), cx);
    }

    fn ask_folder_here(
        &mut self,
        within: Option<RowId>,
        cx: &mut Context<'_, Self>,
    ) {
        let shown = self.shelf.active().map(|space| space.id.clone());
        let holder = within.as_ref().and_then(|row| self.shelf.listed(row));
        let space = holder.map(|(space, _)| space);
        if let Some(space) = space.or(shown) {
            self.ask_folder_name((space, within), cx);
        }
    }

    fn ask_folder_name(
        &mut self,
        (space, within): (ProjectId, Option<RowId>),
        cx: &mut Context<'_, Self>,
    ) {
        self.put_named(Asked::FolderName { space, within }, (NEW_FOLDER, ""), cx);
    }

    fn ask_icon(
        &mut self,
        space: ProjectId,
        cx: &mut Context<'_, Self>,
    ) {
        let now = match self.shelf.data().space_icon(&space) {
            SpaceIcon::Emoji(text) => text,
            SpaceIcon::Default | SpaceIcon::Image(_) => String::new(),
        };
        let words = ("Change icon", "Change");
        self.put_named(Asked::Icon(space), (words, &now), cx);
    }

    fn ask_deletion(
        &mut self,
        space: ProjectId,
        cx: &mut Context<'_, Self>,
    ) {
        let name = self.shelf.name_of(&space);
        self.tree.request_project_removal(space, &name);
        if let Some(confirmation) = self.tree.accept_removal() {
            self.put(Asked::deletion(&confirmation), cx);
        }
    }

    fn run_space_action(
        &mut self,
        space: ProjectId,
        item: &SpaceAction,
        cx: &mut Context<'_, Self>,
    ) {
        let (extension, action) = (item.action.extension.clone(), item.action.id.clone());
        let Some((title, submit)) = item.directory_prompt() else {
            return self.send(bare_action(space, (extension, action)), cx);
        };
        let purpose = Purpose::Owner {
            space,
            folder: None,
            extension,
            action,
            title: title.to_owned(),
            submit: submit.to_owned(),
        };
        self.browse_for(purpose, cx);
    }
}

fn bare_action(
    space: ProjectId,
    (extension, action): (String, String),
) -> Command {
    Command::OwnerAction {
        space,
        folder: None,
        extension,
        action,
        values: Box::new(sidebar::OwnerValues::bare()),
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sheet::Tick;

    use super::*;
    use crate::ask::asked::GO;
    use crate::test_support::screen::Screen;

    fn perform(
        screen: &mut Screen<'_>,
        intent: Intent,
    ) {
        screen
            .view
            .update(screen.cx, |view, cx| view.perform(intent, cx));
        screen.cx.run_until_parked();
    }

    #[gpui::test]
    fn what_needs_a_word_asks_and_does_nothing_when_called_off(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let space = ProjectId::from("home");
        let cases = [
            (
                Intent::StartRename(RowId::from("locks")),
                "Rename",
                "Lock files",
            ),
            (Intent::RenameSpace(space.clone()), "Rename space", "home"),
            (Intent::NewFolderIn(space.clone()), "New folder", ""),
            (Intent::ChangeSpaceIcon(space), "Change icon", ""),
        ];
        for (intent, title, text) in cases {
            perform(&mut screen, intent);
            let alert = screen.alert();
            assert_eq!(alert.title, title);
            assert_eq!(alert.field.map(|field| field.text).as_deref(), Some(text));
            screen.say("cancel", Some("Other"));
        }
        assert_eq!(*screen.shell.sent.borrow(), []);
    }

    #[gpui::test]
    fn a_space_is_deleted_only_once_the_person_agrees(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let space = ProjectId::from("home");
        perform(&mut screen, Intent::RequestProjectRemoval(space.clone()));
        assert_eq!(
            (screen.shell.sent.borrow().len(), screen.ticks()),
            (0, vec![])
        );
        screen.say(GO, None);
        assert_eq!(*screen.shell.sent.borrow(), [Command::DeleteProject(space)]);
        assert_eq!(screen.ticks(), [Tick::Success]);
    }

    #[gpui::test]
    fn a_thread_that_is_picked_in_a_menu_is_started_by_the_phone(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let command = Command::Thread(RowId::from("ideas"));
        perform(&mut screen, Intent::Send(command.clone()));
        assert_eq!(screen.last(), Some(Event::NewThread { command }));
        assert_eq!(*screen.shell.sent.borrow(), []);
    }
}
