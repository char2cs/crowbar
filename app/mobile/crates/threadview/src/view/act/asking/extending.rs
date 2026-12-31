use gpui::Context;
use protocol::ModalResult;
use serde_json::Value;
use sidebar::{Command, Error, ExtensionPanel, RowId};
use store::Outcome;
use store::extensions::{Closing, ModalOpening, ModalRun, RowOpening, Waiting};

use crate::view::View;
use crate::view::event::Event;

impl View {
    pub fn dialog_closed(
        &mut self,
        result: Option<ModalResult>,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(run) = self.dialog.take() else {
            return;
        };
        let extension = run.extension.clone();
        match run.closing(result, daemonapi::Uuid::random().to_string()) {
            Closing::Restore(row) => self.keep(&row, cx),
            Closing::Post {
                command,
                space,
                then,
            } => {
                let is_sent = self.send_result(command, cx);
                let then = then.filter(|_| is_sent);
                Self::follow_up((extension, space), then, cx);
            },
        }
    }

    fn follow_up(
        (extension, space): (String, Option<String>),
        then: Option<Value>,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(then) = then else {
            return;
        };
        cx.emit(Event::FollowUp {
            extension,
            space,
            then,
        });
    }

    pub fn row_kept(
        &mut self,
        row: &RowId,
        cx: &mut Context<'_, Self>,
    ) {
        self.dialogs.take(row);
        self.keep(row, cx);
    }

    pub(crate) fn run_or_send(
        &mut self,
        command: Command,
        cx: &mut Context<'_, Self>,
    ) {
        let Command::RunRowAction {
            row,
            extension,
            action,
        } = &command
        else {
            return self.send(command, cx);
        };
        let opening = match self.extensions.row_opening((row, extension, action)) {
            Ok(opening) => opening,
            Err(error) => {
                let title = Some(format!("Failed to run {action}"));
                return self.refuse(title, error.to_string(), cx);
            },
        };
        let held = Command::RunHeldRowAction {
            row: row.clone(),
            extension: extension.clone(),
            action: action.clone(),
        };
        match opening {
            RowOpening::Call => return self.send(command, cx),
            RowOpening::Held => return self.hold_then(row, &held, cx),
            RowOpening::Modal(opening) => return self.open_or_wait(row, *opening, cx),
            _ => {},
        }
        if let Some(outcome) = leads_to(opening, extension) {
            cx.emit(Event::Follow(Box::new(outcome)));
        }
    }

    fn open_or_wait(
        &mut self,
        row: &RowId,
        opening: ModalOpening,
        cx: &mut Context<'_, Self>,
    ) {
        if opening.when.is_none() {
            return self.open_dialog(row, opening, cx);
        }
        let waiting = Waiting {
            row: row.clone(),
            opening,
        };
        let held = waiting.held_command();
        self.dialogs.wait(waiting);
        self.hold_then(row, &held, cx);
    }

    pub(crate) fn open_dialog(
        &mut self,
        row: &RowId,
        opening: ModalOpening,
        cx: &mut Context<'_, Self>,
    ) {
        if self.dialog.is_some() {
            return self.keep(row, cx);
        }
        if let Some((_, listed)) = self.shelf.listed(row) {
            self.tree.await_removal_modal(&listed, self.clock.now());
        }
        self.dialog = Some(ModalRun::of(row, &opening));
        cx.emit(Event::OpenDialog(Box::new(opening)));
        self.changed(cx);
    }

    pub(crate) fn close_gone_dialog(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let gone = self.dialog.as_ref().and_then(|run| {
            let dialog = (run.host_id.as_str(), run.extension.as_str());
            Some((run.row.clone(), self.extensions.dialog_gone(dialog)?))
        });
        let Some((row, reason)) = gone else {
            return;
        };
        self.dialog = None;
        cx.emit(Event::CloseDialog);
        self.bring_back(&row, reason, cx);
    }

    fn send_result(
        &mut self,
        command: Command,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let Command::CloseModal(close) = &command else {
            return false;
        };
        let row = close.row.clone();
        self.tree.hide_removal(&row);
        let sent = self.commands.dispatch(command);
        let is_sent = sent.is_ok();
        if let Err(error) = sent {
            self.bring_back(&row, reason_of(error), cx);
        }
        self.changed(cx);
        is_sent
    }
}

fn leads_to(
    opening: RowOpening,
    extension: &str,
) -> Option<Outcome> {
    match opening {
        RowOpening::NewThread(draft) => Some(Outcome::OpenDraft(draft)),
        RowOpening::IdeTab(tab) => Some(Outcome::OpenIdeTab {
            extension: extension.to_owned(),
            tab,
            params: Vec::new(),
        }),
        RowOpening::Sidebar(panel) => {
            Some(Outcome::ShowPanel(ExtensionPanel::new(extension, panel)))
        },
        RowOpening::Call | RowOpening::Modal(_) | RowOpening::Held => None,
    }
}

pub(crate) fn reason_of(error: Error) -> String {
    match error {
        Error::Refused { reason } => reason,
        other => other.to_string(),
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use serde_json::json;
    use sheet::Tick;
    use sidebar::{ModalClose, RemovalTray};
    use store::DraftThread;
    use store::extensions::ModalDecl;
    use store::footer::Mode;

    use super::*;
    use crate::test_support::screen::Screen;

    const ROW: &str = "locks";
    const RISK: &str = "work-at-risk: 2 files";

    fn action() -> Command {
        Command::RunRowAction {
            row: RowId::from(ROW),
            extension: "git".to_owned(),
            action: "git.discard".to_owned(),
        }
    }

    fn held() -> Command {
        Command::RunHeldRowAction {
            row: RowId::from(ROW),
            extension: "git".to_owned(),
            action: "git.discard".to_owned(),
        }
    }

    fn dialog(when: Option<&str>) -> ModalOpening {
        ModalOpening {
            host_id: "here".to_owned(),
            host: None,
            extension: "git".to_owned(),
            extension_name: "Git".to_owned(),
            action: "git.discard".to_owned(),
            modal: ModalDecl {
                id: "discard".to_owned(),
                title: "Discard".to_owned(),
                entry: "ui/discard.html".to_owned(),
                size: "small".to_owned(),
                params: Vec::new(),
            },
            on_close: Some("git.discarded".to_owned()),
            when: when.map(str::to_owned),
            params: vec![("folder".to_owned(), ROW.to_owned())],
            space: Some("home".to_owned()),
        }
    }

    fn run(
        screen: &mut Screen<'_>,
        opening: RowOpening,
    ) {
        screen.shell.opens.replace(opening);
        screen
            .view
            .update(screen.cx, |view, cx| view.run_or_send(action(), cx));
        screen.draw();
    }

    fn opened(cx: &mut TestAppContext) -> Screen<'_> {
        let mut screen = Screen::at_home(cx);
        run(&mut screen, RowOpening::Modal(Box::new(dialog(None))));
        screen
    }

    fn is_listed(screen: &mut Screen<'_>) -> bool {
        screen.ids("row").contains(&format!("home {ROW}"))
    }

    fn close(
        screen: &mut Screen<'_>,
        result: Option<ModalResult>,
    ) {
        screen
            .view
            .update(screen.cx, |view, cx| view.dialog_closed(result, cx));
        screen.draw();
    }

    fn refuse(
        screen: &mut Screen<'_>,
        reason: &str,
    ) {
        let (row, reason) = (RowId::from(ROW), reason.to_owned());
        screen
            .view
            .update(screen.cx, |view, cx| view.removal_refused(&row, reason, cx));
        screen.draw();
    }

    #[gpui::test]
    fn an_action_runs_or_leads_to_a_place_the_phone_opens(cx: &mut TestAppContext) {
        let draft = DraftThread {
            id: String::new(),
            space: "home".to_owned(),
            folder: "ideas".to_owned(),
            parent: String::new(),
            mode: Mode::Import,
        };
        let tab = Outcome::OpenIdeTab {
            extension: "git".to_owned(),
            tab: "review".to_owned(),
            params: Vec::new(),
        };
        let panel = Outcome::ShowPanel(ExtensionPanel::new("git", "changes"));
        let cases = [
            (
                RowOpening::NewThread(draft.clone()),
                Outcome::OpenDraft(draft),
            ),
            (RowOpening::IdeTab("review".to_owned()), tab),
            (RowOpening::Sidebar("changes".to_owned()), panel),
        ];
        let mut screen = Screen::at_home(cx);
        for (opening, outcome) in cases {
            run(&mut screen, opening);
            assert_eq!(screen.last(), Some(Event::Follow(Box::new(outcome))));
        }
        assert_eq!(*screen.shell.sent.borrow(), []);
        run(&mut screen, RowOpening::Call);
        assert_eq!(*screen.shell.sent.borrow(), [action()]);
    }

    #[gpui::test]
    fn a_dialog_that_is_called_off_brings_the_row_back(cx: &mut TestAppContext) {
        let mut screen = opened(cx);
        let asked = Event::OpenDialog(Box::new(dialog(None)));
        assert_eq!(screen.last(), Some(asked));
        assert!(!is_listed(&mut screen));
        screen.wait(RemovalTray::DRAIN);
        close(&mut screen, None);
        assert!(is_listed(&mut screen));
        assert_eq!(*screen.shell.sent.borrow(), []);
    }

    #[gpui::test]
    fn what_a_dialog_says_is_sent_and_what_follows_is_told(cx: &mut TestAppContext) {
        let mut screen = opened(cx);
        let then = json!({"kind": "open-thread", "thread": "map"});
        let result = ModalResult {
            value: Some(json!({"branch": true})),
            then: Some(then.clone()),
            ..ModalResult::default()
        };
        close(&mut screen, Some(result));
        let sent = screen.shell.sent.borrow().first().cloned();
        let Some(Command::CloseModal(close)) = sent else {
            panic!("nothing is sent");
        };
        let ModalClose { action, values, .. } = *close;
        assert_eq!(action, "git.discarded");
        assert_eq!(values, Some(json!({"branch": true})));
        let follow_up = Event::FollowUp {
            extension: "git".to_owned(),
            space: Some("home".to_owned()),
            then,
        };
        assert_eq!(screen.last(), Some(follow_up));
    }

    #[gpui::test]
    fn a_dialog_whose_answer_is_refused_brings_the_row_back(cx: &mut TestAppContext) {
        let mut screen = opened(cx);
        let refusal = Some("The computer is busy".to_owned());
        screen.shell.refusal.replace(refusal);
        let then = Some(json!({"kind": "open-thread", "thread": "map"}));
        let result = ModalResult {
            then,
            ..ModalResult::default()
        };
        close(&mut screen, Some(result));
        assert!(is_listed(&mut screen));
        assert!(!matches!(screen.last(), Some(Event::FollowUp { .. })));
    }

    #[gpui::test]
    fn a_dialog_goes_when_its_extension_is_gone(cx: &mut TestAppContext) {
        let mut screen = opened(cx);
        screen.refresh();
        assert_ne!(screen.last(), Some(Event::CloseDialog));
        screen.shell.gone.replace(Some("Git crashed".to_owned()));
        screen.refresh();
        assert_eq!(screen.last(), Some(Event::CloseDialog));
        assert!(is_listed(&mut screen));
    }

    #[gpui::test]
    fn a_dialog_that_waits_opens_only_when_the_removal_is_refused_for_it(cx: &mut TestAppContext) {
        for (reason, opens) in [(RISK, true), ("The computer is busy", false)] {
            let mut screen = Screen::at_home(cx);
            let waits = dialog(Some("work-at-risk"));
            run(&mut screen, RowOpening::Modal(Box::new(waits.clone())));
            screen.wait(RemovalTray::DRAIN);
            assert_eq!(*screen.shell.sent.borrow(), [held()]);
            refuse(&mut screen, reason);
            let asked = Event::OpenDialog(Box::new(waits));
            assert_eq!(screen.last() == Some(asked), opens, "{reason}");
            assert_eq!(is_listed(&mut screen), !opens, "{reason}");
        }
    }

    #[gpui::test]
    fn an_action_that_waits_can_still_be_kept(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        run(&mut screen, RowOpening::Held);
        assert_eq!(screen.ticks(), [Tick::Success]);
        screen.press("keep locks");
        screen.wait(RemovalTray::DRAIN);
        assert_eq!(*screen.shell.sent.borrow(), []);
        assert!(is_listed(&mut screen));
    }
}
