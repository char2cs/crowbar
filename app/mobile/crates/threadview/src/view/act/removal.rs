use gpui::Context;
use sidebar::{Command, Deadline, Error, RowId, taken_title};
use ui::{ToastContent, ToastKind};

use crate::view::View;
use crate::view::event::Event;

impl View {
    pub fn removal_refused(
        &mut self,
        row: &RowId,
        reason: String,
        cx: &mut Context<'_, Self>,
    ) {
        let hold = self.tree.removals().tray().get(row);
        let title = hold.map(sidebar::Hold::refusal_title);
        self.tree.keep(row);
        self.refuse(title, reason, cx);
        self.changed(cx);
    }

    pub fn also_removed(
        &mut self,
        titles: &[String],
        cx: &mut Context<'_, Self>,
    ) {
        let content = ToastContent::new(ToastKind::Info, titles.join(", "));
        self.toast(content.titled(taken_title(titles)), cx);
    }

    pub(crate) fn request_removal(
        &mut self,
        id: &RowId,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(tree) = self.active_tree() else {
            return;
        };
        let Some(row) = tree.rows.iter().find(|row| &row.id == id) else {
            return;
        };
        self.tree.request_removal(row, self.clock.now());
        self.wait_for_removals(cx);
        cx.emit(Event::Held {
            rows: tree.taken_with(row),
        });
        self.changed(cx);
    }

    pub(crate) fn keep(
        &mut self,
        row: &RowId,
        cx: &mut Context<'_, Self>,
    ) {
        self.tree.keep(row);
        self.changed(cx);
    }

    pub(crate) fn is_draining(&self) -> bool {
        self.tree.removals().tray().next_deadline().is_some()
    }

    pub(crate) fn is_leaving(
        &self,
        row: &RowId,
    ) -> bool {
        let hold = self.tree.removals().tray().get(row);
        hold.is_some_and(|hold| hold.deadline != Deadline::Committed)
    }

    fn wait_for_removals(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(deadline) = self.tree.removals().tray().next_deadline() else {
            return;
        };
        let wait = deadline.saturating_duration_since(self.clock.now());
        cx.spawn(async move |this, cx| {
            cx.background_executor().timer(wait).await;
            this.update(cx, Self::remove_due)
                .unwrap_or_else(|error| tracing::debug!(%error, "closed before a removal"));
        })
        .detach();
    }

    fn remove_due(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        for row in self.tree.take_due_removals(self.clock.now()) {
            let sent = self.commands.dispatch(Command::CommitRemoval(row.clone()));
            self.removal_sent(&row, sent, cx);
        }
        self.wait_for_removals(cx);
        self.changed(cx);
    }

    fn removal_sent(
        &mut self,
        row: &RowId,
        sent: Result<(), Error>,
        cx: &mut Context<'_, Self>,
    ) {
        match sent {
            Ok(()) => {},
            Err(Error::Refused { reason }) => self.removal_refused(row, reason, cx),
            Err(error) => self.removal_refused(row, error.to_string(), cx),
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::RemovalTray;

    use super::*;
    use crate::test_support::screen::Screen;

    fn removing(cx: &mut TestAppContext) -> Screen<'_> {
        let mut screen = Screen::at_home(cx);
        let row = RowId::from("locks");
        screen
            .view
            .update(screen.cx, |view, cx| view.request_removal(&row, cx));
        screen.draw();
        screen
    }

    fn wait(screen: &mut Screen<'_>) {
        screen.cx.executor().advance_clock(RemovalTray::DRAIN);
        screen.draw();
    }

    #[gpui::test]
    fn a_removed_row_can_be_kept_until_its_time_is_over(cx: &mut TestAppContext) {
        let mut screen = removing(cx);
        assert_eq!(screen.ids("row"), ["home crowbar", "home ideas"]);
        screen.press("keep locks");
        wait(&mut screen);
        assert_eq!(*screen.shell.sent.borrow(), []);
        assert_eq!(screen.ids("row").len(), 3);
    }

    #[gpui::test]
    fn a_removal_that_is_refused_brings_the_row_back(cx: &mut TestAppContext) {
        let mut screen = removing(cx);
        screen
            .shell
            .refusal
            .replace(Some("It has changes".to_owned()));
        wait(&mut screen);
        let sent = Command::CommitRemoval(RowId::from("locks"));
        assert_eq!(*screen.shell.sent.borrow(), [sent]);
        assert_eq!(screen.ids("row").len(), 3);
        let said = screen
            .toasts
            .read_with(screen.cx, |toasts, _| toasts.shown());
        assert_eq!(said, [("error", "It has changes".to_owned())]);
    }
}
