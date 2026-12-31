use std::rc::Rc;

use sidebar::{Command, Intent, ProjectId, ProjectTree, Row, RowId, ScopeSync};
use ui::IconName;

use crate::look::Look;
use crate::page::Page;
use crate::page::line::Line;
use crate::page::outline::{NO_THREADS, Outline};
use crate::page::place::Place;
use crate::view::View;
use crate::view::draw::rowset::plain::note_height;
use crate::view::spot::Spot;

const TRY_AGAIN: (&str, IconName) = ("Try again", IconName::ArrowClockwise);
const CANCEL: (&str, IconName) = ("Cancel", IconName::X);
const DISMISS: (&str, IconName) = ("Dismiss", IconName::X);
const NEW_SPACE: (&str, IconName) = ("New space", IconName::Plus);
const TURN_ON: &str = "Turn the computer on, or check that Crowbar is running there.";
const NO_SPACES: &str = "A space holds repositories and threads.";
const EMPTY_SPACE: &str = "Start a thread or add a repository.";
const NOWHERE: &str = "nowhere";
const LOADING: usize = 6;

impl View {
    pub(crate) fn page(
        &mut self,
        spot: &Spot,
        width: f32,
        look: &Look,
    ) -> Rc<Page> {
        let held = self.pages.get(spot);
        if let Some(page) = held.filter(|page| page.is_at((look.scale, width))) {
            return Rc::clone(page);
        }
        let tree = self.shelf.tree(&spot.space);
        let lines = self.lines(spot, &tree);
        let page = Rc::new(laid((tree, lines), width, look));
        self.pages.insert(spot.clone(), Rc::clone(&page));
        page
    }

    pub(crate) fn without_spaces(
        &self,
        width: f32,
        look: &Look,
    ) -> (Spot, Rc<Page>) {
        let spot = Spot {
            space: ProjectId::from(NOWHERE),
            place: Place::Home,
        };
        let lines = match (
            self.shelf.computer().is_offline(),
            self.shelf.computer().awaits_spaces(),
        ) {
            (true, _) => self.offline(),
            (false, true) => vec![Line::Loading; LOADING],
            (false, false) => vec![
                Line::Note(NO_SPACES.to_owned()),
                press("new-space", NEW_SPACE, Intent::StartCreateSpace),
            ],
        };
        (spot, Rc::new(laid((Rc::default(), lines), width, look)))
    }

    fn lines(
        &self,
        spot: &Spot,
        tree: &ProjectTree,
    ) -> Vec<Line> {
        let tray = self.tree.removals().tray();
        let rows = Outline::lines(&tree.rows, &spot.place, tray);
        let Place::Inside(id) = &spot.place else {
            let told = self.told(&spot.space, tree);
            let is_bare = rows.is_empty() && told.is_empty();
            return match (is_bare, tree.sync) {
                (true, ScopeSync::Pending) => vec![Line::Loading; LOADING],
                (true, ScopeSync::Ready) => vec![Line::Note(EMPTY_SPACE.to_owned())],
                (false, _) => told.into_iter().chain(rows).collect(),
            };
        };
        let title = self.title(&spot.space, id, &tree.rows);
        if title.is_none() && tree.sync == ScopeSync::Pending {
            return vec![Line::Loading; LOADING];
        }
        let empty = rows.is_empty().then(|| Line::Note(NO_THREADS.to_owned()));
        title.into_iter().chain(rows).chain(empty).collect()
    }

    fn title(
        &self,
        space: &ProjectId,
        id: &RowId,
        rows: &[Row],
    ) -> Option<Line> {
        let at = rows.iter().position(|row| &row.id == id)?;
        let row = rows.get(at)?;
        let above = rows.iter().take(at).rev().scan(row.depth, |depth, one| {
            let holds = one.depth < *depth;
            *depth = one.depth.min(*depth);
            Some(holds.then_some(one.label.as_str()))
        });
        let mut route: Vec<&str> = above.flatten().collect();
        let name = self.shelf.name_of(space);
        route.push(&name);
        route.reverse();
        Some(Line::Title {
            name: row.shown_label().to_owned(),
            route: route.join("/"),
        })
    }

    fn told(
        &self,
        space: &ProjectId,
        tree: &ProjectTree,
    ) -> Vec<Line> {
        let host = self
            .shelf
            .computer()
            .host()
            .filter(|_| self.shelf.computer().is_offline());
        let away = host.map(|host| {
            let again = Command::RetryHost(host.id.clone());
            let note = format!("{} can't be reached.", host.name);
            [
                Line::Note(note),
                press("retry-host", TRY_AGAIN, Intent::Send(again)),
            ]
        });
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

    fn offline(&self) -> Vec<Line> {
        let Some(host) = self.shelf.computer().host() else {
            return Vec::new();
        };
        vec![
            Line::Title {
                name: host.name.clone(),
                route: "Offline".to_owned(),
            },
            Line::Note(TURN_ON.to_owned()),
            press(
                "retry-host",
                TRY_AGAIN,
                Intent::Send(Command::RetryHost(host.id.clone())),
            ),
        ]
    }
}

fn laid(
    (tree, lines): (Rc<ProjectTree>, Vec<Line>),
    width: f32,
    look: &Look,
) -> Page {
    let measured = |text: &str| note_height(text, width, look);
    let heights = lines.iter().map(|line| line.height(measured));
    let heights = heights.map(|height| height * look.scale).collect();
    Page::new(tree, (lines, heights), (look.scale, width))
}

fn press(
    id: &'static str,
    (label, icon): (&'static str, IconName),
    intent: Intent,
) -> Line {
    Line::Press {
        id,
        label,
        icon,
        intent: Box::new(intent),
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use sidebar::{HostState, Notice};

    use super::*;
    use crate::test_support::rows::home;
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    fn notes(screen: &mut Screen<'_>) -> Vec<String> {
        let shown = screen.elements().into_iter();
        shown
            .filter(|element| element.id.starts_with("note "))
            .map(|element| element.label.into())
            .collect()
    }

    #[gpui::test]
    fn a_space_that_is_read_says_nothing_and_keeps_what_it_had(cx: &mut TestAppContext) {
        let cases = [
            (ScopeSync::Pending, Vec::new(), vec![]),
            (ScopeSync::Ready, Vec::new(), vec![EMPTY_SPACE]),
            (ScopeSync::Pending, home(), vec![]),
        ];
        let mut screen = Screen::at_home(cx);
        for (sync, rows, wanted) in cases {
            screen.shell.reads(sync, &rows);
            screen.refresh();
            assert_eq!(notes(&mut screen), wanted, "{sync:?}");
            assert_eq!(screen.ids("row").is_empty(), rows.is_empty());
        }
    }

    #[gpui::test]
    fn a_list_that_could_not_be_read_can_be_read_again(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        for (_, tree) in screen.shell.spaces.borrow_mut().iter_mut() {
            tree.notice = Some(Notice::Project);
        }
        screen.refresh();
        assert_eq!(notes(&mut screen).len(), 1);
        screen.press("press retry-list");
        let again = Command::RetryChats(ProjectId::from("home"));
        assert_eq!(*screen.shell.sent.borrow(), [again]);
    }

    #[gpui::test]
    fn a_computer_that_is_off_is_named_even_with_nothing_read(cx: &mut TestAppContext) {
        let shell = Shell::new(vec![(project("here", "home"), Vec::new())]);
        shell.spaces.borrow_mut().clear();
        shell.is(HostState::Down);
        let mut screen = Screen::open(cx, shell);
        assert_eq!(screen.element("title").label, "here");
        assert_eq!(notes(&mut screen), [TURN_ON]);
    }
}
