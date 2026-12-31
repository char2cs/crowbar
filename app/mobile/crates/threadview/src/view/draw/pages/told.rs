use sidebar::{Command, Intent, ProjectId, ProjectTree, RowId};
use ui::IconName;

use crate::page::line::Line;
use crate::view::View;
use crate::view::draw::pages::press;

pub(super) const TRY_AGAIN: (&str, IconName) = ("Try again", IconName::ArrowClockwise);
const CANCEL: (&str, IconName) = ("Cancel", IconName::X);
const DISMISS: (&str, IconName) = ("Dismiss", IconName::X);

impl View {
    pub(super) fn told(
        &self,
        space: &ProjectId,
        tree: &ProjectTree,
    ) -> Vec<Line> {
        let away = self.away_from_the_computer();
        let unread = tree.notice.as_ref().map(|notice| {
            let again = Command::RetryChats(space.clone());
            [
                Line::Note(notice.text()),
                press("retry-list", TRY_AGAIN, Intent::Send(again)),
            ]
        });
        let runs = tree.operation.as_ref().map(|held| {
            let dismiss = || Command::Dismiss(RowId::from(held.id.as_str()));
            let offers = [
                held.retry()
                    .map(|id| ("retry", TRY_AGAIN, Command::RetryOperation(id))),
                held.cancel()
                    .map(|id| ("cancel", CANCEL, Command::CancelOperation(id))),
                held.failed().map(|_| ("dismiss", DISMISS, dismiss())),
            ];
            let offers = offers.into_iter().flatten();
            std::iter::once(Line::Note(held.text()))
                .chain(offers.map(|(id, face, command)| press(id, face, Intent::Send(command))))
        });
        away.into_iter()
            .flatten()
            .chain(unread.into_iter().flatten())
            .chain(runs.into_iter().flatten())
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;
    use sidebar::Notice;

    use super::*;
    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_list_that_could_not_be_read_can_be_read_again(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        for (_, tree) in screen.shell.spaces.borrow_mut().iter_mut() {
            tree.notice = Some(Notice::Project);
        }
        screen.refresh();
        assert_eq!(screen.notes().len(), 1);
        screen.press("press retry-list");
        let again = Command::RetryChats(ProjectId::from("home"));
        assert_eq!(*screen.shell.sent.borrow(), [again]);
    }
}
