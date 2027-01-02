mod away;
mod told;

use std::rc::Rc;

use sidebar::{Intent, ProjectId, ProjectTree, Row, RowId, ScopeSync};
use ui::IconName;

use crate::look::Look;
use crate::page::Page;
use crate::page::line::Line;
use crate::page::outline::Outline;
use crate::page::place::Place;
use crate::view::View;
use crate::view::draw::rowset::plain::note_height;
use crate::view::draw::rowset::tall;
use crate::view::spot::Spot;

const NO_THREADS: &str = "No threads yet.";
const NEW_SPACE: (&str, IconName) = ("New space", IconName::Plus);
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
        let away = self.away_with_nothing_read();
        let lines = match (away, self.shelf.computer().awaits_spaces()) {
            (Some(away), _) => away,
            (None, true) => vec![Line::Loading; LOADING],
            (None, false) => vec![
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
        let is_heading = |line: &Line| matches!(line, Line::Heading { .. });
        let empty = rows
            .iter()
            .all(is_heading)
            .then(|| Line::Note(NO_THREADS.to_owned()));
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
}

fn laid(
    (tree, lines): (Rc<ProjectTree>, Vec<Line>),
    width: f32,
    look: &Look,
) -> Page {
    let measured = |text: &str| note_height(text, width, look);
    let heights = lines.iter().map(|line| {
        let tall = tall::height(line, &tree, (width, look));
        tall(line.height(measured))
    });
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

    use super::*;
    use crate::test_support::rows::{branch, home, repository, thread};
    use crate::test_support::screen::Screen;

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
            assert_eq!(screen.notes(), wanted, "{sync:?}");
            assert_eq!(screen.ids("row").is_empty(), rows.is_empty());
        }
    }

    type Case = (Vec<Row>, &'static [&'static str]);

    #[gpui::test]
    fn only_a_page_with_nothing_but_branches_says_there_are_no_threads(cx: &mut TestAppContext) {
        let empty = vec![
            repository("crowbar", "crowbar"),
            branch("main", "main"),
            branch("returns", "feature/returns"),
        ];
        let beneath = thread("refunds", 2, "Partial refunds");
        let beside = thread("refunds", 1, "Partial refunds");
        let held = |row| empty.iter().cloned().chain([row]).collect();
        let cases: [Case; 3] = [
            (empty.clone(), &[NO_THREADS]),
            (held(beneath), &[]),
            (held(beside), &[]),
        ];
        let mut screen = Screen::at_home(cx);
        screen.press("row home crowbar");
        screen.stand_at(1);
        for (rows, wanted) in cases {
            screen.shell.put("home", &rows);
            screen.refresh();
            assert_eq!(screen.notes(), wanted, "{rows:?}");
        }
    }
}
