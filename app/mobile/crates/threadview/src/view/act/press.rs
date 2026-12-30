use gpui::Context;
use sidebar::{Command, HostId, ProjectId, RowId};

use crate::view::View;
use crate::view::event::Event;

impl View {
    pub fn start_thread(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(space) = self.shelf.active() else {
            return;
        };
        let command = match self.standing_in() {
            Some(row) => Command::Thread(row.clone()),
            None => Command::NewThread(space.id.clone()),
        };
        cx.emit(Event::NewThread { command });
    }

    pub(crate) fn press_row(
        &mut self,
        (space, id): (&ProjectId, &RowId),
        cx: &mut Context<'_, Self>,
    ) {
        let Some(row) = self.shelf.row(space, id) else {
            return;
        };
        let is_free = self.carried.is_none();
        match (row.greyed, row.view.is_some(), row.is_container()) {
            (false, false, true) => self.open_rows(id, cx),
            (false, true, _) if is_free => cx.emit(Event::OpenPage {
                space: space.clone(),
                row: id.clone(),
            }),
            (false, false, false) if is_free => cx.emit(Event::OpenThread {
                space: space.clone(),
                row: id.clone(),
            }),
            _ => {},
        }
    }

    pub(crate) fn open_rows(
        &mut self,
        row: &RowId,
        cx: &mut Context<'_, Self>,
    ) {
        self.path.truncate(usize::from(self.stand.level));
        if self.path.last() == Some(row) {
            return;
        }
        self.path.push(row.clone());
        let level = self.stand.level.saturating_add(1);
        if let Some(spot) = self.spot(level) {
            self.scrolls.remove(&spot);
        }
        cx.emit(Event::OpenLevel { level });
        cx.notify();
    }

    pub(crate) fn go_back(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(level) = self.stand.level.checked_sub(1) else {
            return;
        };
        cx.emit(Event::OpenLevel { level });
    }

    pub(crate) fn open_space(
        &mut self,
        space: &ProjectId,
        cx: &mut Context<'_, Self>,
    ) {
        let is_shown = self.shelf.active().is_some_and(|one| &one.id == space);
        if is_shown {
            return;
        }
        self.send(Command::SelectProject(space.clone()), cx);
    }

    pub(crate) fn open_found(
        &mut self,
        ((host, space), row): ((&HostId, &ProjectId), Option<&RowId>),
        cx: &mut Context<'_, Self>,
    ) {
        self.shut_search(cx);
        let is_elsewhere = self
            .shelf
            .computer()
            .host()
            .is_none_or(|shown| &shown.id != host);
        if is_elsewhere {
            self.send(Command::SelectHost(host.clone()), cx);
        }
        self.open_space(space, cx);
        let Some(row) = row else {
            return;
        };
        cx.emit(Event::OpenThread {
            space: space.clone(),
            row: row.clone(),
        });
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use super::*;
    use crate::test_support::rows::{home, repository};
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    #[gpui::test]
    fn a_row_with_a_page_opens_it_and_its_count_opens_the_rows(cx: &mut TestAppContext) {
        let mut rows = home();
        rows.iter_mut()
            .filter(|row| row.id.as_str() == "ideas")
            .for_each(|row| row.view = Some("board".to_owned()));
        let mut screen = Screen::open(cx, Shell::new(vec![(project("here", "home"), rows)]));
        screen.press("row home ideas");
        let opened = Event::OpenPage {
            space: ProjectId::from("home"),
            row: RowId::from("ideas"),
        };
        assert_eq!(screen.last(), Some(opened));
        screen.press("inside ideas");
        assert_eq!(screen.last(), Some(Event::OpenLevel { level: 1 }));
        assert_eq!(screen.ids("row"), ["home game", "home map"]);
    }

    #[gpui::test]
    fn a_row_that_is_not_there_yet_does_not_open(cx: &mut TestAppContext) {
        let mut row = repository("new", "new");
        row.greyed = true;
        let mut screen = Screen::open(cx, Shell::new(vec![(project("here", "home"), vec![row])]));
        screen.press("row home new");
        assert_eq!(screen.last(), None);
    }

    #[gpui::test]
    fn another_space_is_chosen_and_the_shown_one_is_not_chosen_again(cx: &mut TestAppContext) {
        let spaces = ["home", "work"].map(|name| (project("here", name), home()));
        let mut screen = Screen::open(cx, Shell::new(spaces.to_vec()));
        screen.press("space home");
        assert_eq!(*screen.shell.sent.borrow(), []);
        screen.press("space work");
        let chosen = Command::SelectProject(ProjectId::from("work"));
        assert_eq!(*screen.shell.sent.borrow(), [chosen]);
    }
}
