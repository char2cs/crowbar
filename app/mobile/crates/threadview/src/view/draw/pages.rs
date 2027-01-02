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
            return match (tree.sync, told.is_empty(), rows.is_empty()) {
                (ScopeSync::Pending, true, _) => vec![Line::Loading; LOADING],
                (ScopeSync::Pending, false, _) => told,
                (ScopeSync::Ready, true, true) => vec![Line::Note(EMPTY_SPACE.to_owned())],
                (ScopeSync::Ready, ..) => told.into_iter().chain(rows).collect(),
            };
        };
        if tree.sync == ScopeSync::Pending {
            return vec![Line::Loading; LOADING];
        }
        let title = self.title(&spot.space, id, &tree.rows);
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
    fn a_list_is_shown_once_it_is_whole(cx: &mut TestAppContext) {
        let cases = [
            (ScopeSync::Pending, Vec::new(), vec![]),
            (ScopeSync::Pending, home(), vec![]),
            (ScopeSync::Ready, Vec::new(), vec![EMPTY_SPACE]),
            (ScopeSync::Ready, home(), vec![]),
        ];
        let mut screen = Screen::at_home(cx);
        for (sync, rows, wanted) in cases {
            screen.shell.reads(sync, &rows);
            screen.refresh();
            assert_eq!(screen.notes(), wanted, "{sync:?}");
            let is_listed = sync == ScopeSync::Ready && !rows.is_empty();
            assert_eq!(!screen.ids("row").is_empty(), is_listed, "{sync:?}");
        }
    }

    #[gpui::test]
    fn the_first_picture_builds_the_rows_in_view_however_many_there_are(cx: &mut TestAppContext) {
        let crowd = |count: usize| -> Vec<Row> {
            let ids = (0..count).map(|at| format!("t{at}"));
            ids.map(|id| thread(&id, 0, &id)).collect()
        };
        let mut screen = Screen::at_home(cx);
        let built = [100, 1000].map(|count| {
            screen.shell.reads(ScopeSync::Ready, &crowd(count));
            screen.refresh();
            screen.ids("row").len()
        });
        assert_eq!(built[0], built[1]);
        assert!((1..40).contains(&built[1]), "{built:?}");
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
