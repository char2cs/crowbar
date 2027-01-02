mod busy;
pub(crate) mod card;
mod closed;

use std::rc::Rc;

use sheet::{Running, RunningRow, RunningSpace};
use sidebar::{ProjectId, Row};

use crate::look::Look;
use crate::look::face::Face;
use crate::look::thing::Thing;
use crate::look::tile::told;
use crate::look::turns::Turns;
use crate::view::View;
use crate::view::draw::running::busy::{Busy, elsewhere};
use crate::view::draw::running::closed::Closed;

const HEADING: &str = "Working";
const SEARCH: &str = "Search working threads";
const NEW_THREAD: &str = "New thread";
const NOTHING: &str = "Nothing is running.";

impl View {
    #[must_use]
    pub fn running(&self) -> Option<Rc<Running>> {
        self.has_a_card().then(|| self.card.told()).flatten()
    }

    #[must_use]
    pub fn is_card_raised(&self) -> bool {
        self.card.raised && self.has_a_card()
    }

    #[must_use]
    pub fn room_of_the_card(&self) -> f32 {
        let is_seen = self.has_a_card() && self.share_of_the_lists() > 0.0;
        let room = is_seen.then(|| self.card.room());
        room.unwrap_or_default()
    }

    pub(crate) fn has_a_card(&self) -> bool {
        self.shelf.active().is_some()
    }

    pub(crate) fn keep_the_card(
        &mut self,
        look: &Look,
        height: f32,
    ) {
        let turns = &look.turns;
        if !self.card.is_drawn_in(turns.turn(), look.scale) {
            self.draw_the_card(look, height);
        }
        if self.card.turns() {
            turns.keep_turning();
        }
    }

    fn draw_the_card(
        &mut self,
        look: &Look,
        height: f32,
    ) {
        let turns = &look.turns;
        let host = self.shelf.computer().host().map(|host| host.id.clone());
        let shown = self.shelf.active().map(|space| space.id.clone());
        let Some((host, shown)) = host.zip(shown) else {
            return;
        };
        let (here, others) = self.busy(&shown);
        let count = here.threads.len();
        let faces = here.threads.iter().map(|(row, _)| Face::of(row));
        let closed = Closed {
            width: self.width(),
            height,
        };
        let most = closed.shown(&faces.collect::<Vec<_>>(), look);
        let over = count.checked_sub(most).filter(|over| *over > 0);
        let over = over.map(|over| format!("{over} more running"));
        let others: Vec<_> = others.iter().collect();
        let quiet = || (count == 0).then(|| elsewhere(&others)).flatten();
        let all = std::iter::once(&here).chain(others.iter().copied());
        let spaces = all.clone().map(|busy| self.listed(busy, turns));
        let spaces: Vec<_> = spaces.filter(|space| !space.rows.is_empty()).collect();
        let rows = here.threads.iter().take(most);
        let rows = rows.map(|(row, _)| row_told((&shown, row), turns));
        let more = over.or_else(quiet);
        let running = Running {
            heading: heading(count, more.as_deref()),
            computer: host.as_str().to_owned(),
            space: shown.as_str().to_owned(),
            rows: rows.collect(),
            more,
            empty: spaces.is_empty().then(|| self.empty_words()).flatten(),
            spaces,
            search: SEARCH.to_owned(),
            new_thread: NEW_THREAD.to_owned(),
            text: Face::told_sizes(look),
        };
        self.card.draw((turning(all, turns), look.scale), running);
    }

    fn busy(
        &mut self,
        shown: &ProjectId,
    ) -> (Busy, Vec<Busy>) {
        let spaces = self.shelf.spaces().to_vec();
        let tray = self.tree.removals().tray();
        let is_away = self.shelf.computer().is_offline();
        let busy = spaces.iter().map(|space| {
            let known = (!is_away).then(|| self.shelf.tree(&space.id));
            Busy::of(space, &known.unwrap_or_default(), tray)
        });
        let (mut here, others): (Vec<_>, Vec<_>) = busy.partition(|busy| &busy.space.id == shown);
        (here.remove(0), others)
    }

    fn listed(
        &self,
        busy: &Busy,
        turns: &Turns,
    ) -> RunningSpace {
        let space = &busy.space;
        let rows = busy.matching(&self.card.sought);
        RunningSpace {
            id: space.id.as_str().to_owned(),
            name: space.name.clone(),
            tile: told(&space.mark),
            rows: rows.map(|row| row_told((&space.id, row), turns)).collect(),
        }
    }

    fn empty_words(&self) -> Option<String> {
        if self.shelf.computer().is_offline() {
            return None;
        }
        let sought = self.card.sought.trim();
        if sought.is_empty() {
            return Some(NOTHING.to_owned());
        }
        Some(format!("No working thread matches “{sought}”."))
    }
}

fn row_told(
    (space, row): (&ProjectId, &Row),
    turns: &Turns,
) -> RunningRow {
    let thing = Thing::Row(space.clone(), row.id.clone());
    Face::of(row).told(thing.id(), turns)
}

fn turning<'a>(
    all: impl Iterator<Item = &'a Busy>,
    turns: &Turns,
) -> Option<usize> {
    let mut threads = all.flat_map(|busy| &busy.threads);
    let turns_over = threads.any(|(row, _)| row.subtitle.is_rotating());
    turns_over.then(|| turns.turn())
}

fn heading(
    count: usize,
    more: Option<&str>,
) -> Option<String> {
    (count > 0 || more.is_some()).then(|| HEADING.to_owned())
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, point, px};
    use sheet::Answer;
    use sidebar::{HostState, RemovalTray, RowId};
    use stage::Gesture;
    use ui::Rotation;

    use super::*;
    use crate::test_support::rows::{home, subtitle, waiting, working};
    use crate::test_support::screen::{HEIGHT, Screen};
    use crate::test_support::shell::{Shell, project};
    use crate::view::event::Event;

    fn with_spaces(cx: &mut TestAppContext) -> Screen<'_> {
        let spaces = ["home", "Quiver", "Asynx"];
        let spaces = spaces.map(|name| (project("here", name), home()));
        Screen::open(cx, Shell::new(spaces.to_vec()))
    }

    fn told(screen: &Screen<'_>) -> Rc<Running> {
        let running = screen.view.read_with(screen.cx, |view, _| view.running());
        running.expect("a card")
    }

    fn ids(rows: &[RunningRow]) -> Vec<&str> {
        rows.iter().map(|row| row.id.as_str()).collect()
    }

    fn groups(running: &Running) -> Vec<(&str, usize)> {
        let spaces = running.spaces.iter();
        spaces
            .map(|space| (space.name.as_str(), space.rows.len()))
            .collect()
    }

    #[gpui::test]
    fn the_closed_card_has_three_of_this_space_and_those_that_wait_first(cx: &mut TestAppContext) {
        let mut screen = with_spaces(cx);
        assert_eq!((told(&screen).rows.len(), &told(&screen).more), (0, &None));
        assert_eq!(told(&screen).empty.as_deref(), Some("Nothing is running."));
        assert_eq!(told(&screen).heading, None);
        let rows = working(home(), &["drafts", "stops", "dark", "map"]);
        screen.shell.put("home", &waiting(rows, &["dark"]));
        screen.shell.put("Quiver", &working(home(), &["map"]));
        screen.refresh();
        let running = told(&screen);
        let wanted = ["row home dark", "row home drafts", "row home stops"];
        assert_eq!(ids(&running.rows), wanted);
        assert_eq!(running.more.as_deref(), Some("1 more running"));
        assert_eq!(groups(&running), [("home", 4), ("Quiver", 1)]);
        assert_eq!(running.empty, None);
        assert_eq!(running.heading.as_deref(), Some("Working"));
    }

    #[gpui::test]
    fn when_only_others_are_busy_one_row_says_where(cx: &mut TestAppContext) {
        let mut screen = with_spaces(cx);
        screen
            .shell
            .put("Quiver", &working(home(), &["map", "game"]));
        screen.shell.put("Asynx", &waiting(home(), &["map"]));
        screen.refresh();
        let running = told(&screen);
        assert_eq!(running.rows, []);
        assert_eq!(running.more.as_deref(), Some("3 in Quiver and Asynx"));
        assert_eq!(running.heading.as_deref(), Some("Working"));
    }

    fn seek(
        screen: &mut Screen<'_>,
        text: &str,
    ) {
        let text = text.to_owned();
        screen.answer(&Answer::SeekRunning { text });
        screen.draw();
    }

    #[gpui::test]
    fn the_search_changes_the_groups_and_not_the_closed_card(cx: &mut TestAppContext) {
        let mut screen = with_spaces(cx);
        for space in ["home", "Asynx"] {
            screen.shell.put(space, &working(home(), &["map", "dark"]));
        }
        screen.refresh();
        let closed = told(&screen).rows.clone();
        seek(&mut screen, "later");
        assert_eq!(groups(&told(&screen)), [("home", 1), ("Asynx", 1)]);
        seek(&mut screen, " x ");
        assert_eq!(groups(&told(&screen)), [("Asynx", 2)]);
        seek(&mut screen, "tide");
        let running = told(&screen);
        let words = "No working thread matches “tide”.";
        assert_eq!(running.empty.as_deref(), Some(words));
        assert_eq!(running.rows, closed);
        seek(&mut screen, "");
        assert_eq!(groups(&told(&screen)), [("home", 2), ("Asynx", 2)]);
    }

    #[gpui::test]
    fn it_is_told_anew_only_when_something_changed(cx: &mut TestAppContext) {
        let mut screen = with_spaces(cx);
        let mut rows = working(home(), &["locks"]);
        screen.shell.put("home", &rows);
        screen.refresh();
        let first = told(&screen);
        screen.wait(Rotation::SWAP_EVERY);
        assert!(Rc::ptr_eq(&first, &told(&screen)), "no line turns");
        for row in &mut rows {
            row.subtitle = subtitle(&["one", "two"]);
        }
        screen.shell.put("home", &rows);
        screen.refresh();
        let line = |screen: &Screen<'_>| told(screen).rows[0].detail[0].text.clone();
        let before = line(&screen);
        screen.draw();
        assert_eq!(line(&screen), before);
        screen.wait(Rotation::SWAP_EVERY);
        assert_ne!(line(&screen), before, "the line turns as in the tree");
    }

    #[gpui::test]
    fn a_thread_on_its_way_out_is_not_listed_until_it_is_kept(cx: &mut TestAppContext) {
        let mut screen = with_spaces(cx);
        screen
            .shell
            .put("home", &working(home(), &["drafts", "stops", "map"]));
        screen.refresh();
        let id = RowId::from("drafts");
        screen
            .view
            .update(screen.cx, |view, cx| view.request_removal(&id, cx));
        screen.draw();
        let left = ["row home map"];
        assert_eq!(ids(&told(&screen).rows), left, "what is in it goes too");
        screen.view.update(screen.cx, |view, cx| view.keep(&id, cx));
        screen.draw();
        assert_eq!(told(&screen).rows.len(), 3);
        screen
            .view
            .update(screen.cx, |view, cx| view.request_removal(&id, cx));
        screen.wait(RemovalTray::DRAIN);
        assert_eq!(ids(&told(&screen).rows), left);
    }

    #[gpui::test]
    fn a_row_of_any_space_is_opened(cx: &mut TestAppContext) {
        let mut screen = with_spaces(cx);
        let row = "row Quiver map".to_owned();
        screen.answer(&Answer::OpenRunning { row });
        let opened = Event::OpenThread {
            space: ProjectId::from("Quiver"),
            row: RowId::from("map"),
        };
        assert_eq!(screen.last(), Some(opened));
    }

    #[gpui::test]
    fn an_offline_computer_claims_no_rows_and_keeps_the_button(cx: &mut TestAppContext) {
        let mut screen = with_spaces(cx);
        screen.shell.put("home", &working(home(), &["map"]));
        screen.shell.put("Quiver", &working(home(), &["map"]));
        for (state, claimed) in [
            (HostState::Down, 0),
            (HostState::NotAvailable, 0),
            (HostState::Probing, 1),
            (HostState::Up, 1),
        ] {
            screen.shell.is(state);
            screen.refresh();
            let running = told(&screen);
            assert_eq!(running.new_thread, "New thread", "{state:?}");
            assert_eq!(running.rows.len(), claimed, "{state:?}");
            assert_eq!(running.spaces.len(), 2 * claimed, "{state:?}");
            assert_eq!(running.heading.is_some(), claimed > 0, "{state:?}");
            assert_eq!((&running.more, &running.empty), (&None, &None), "{state:?}");
        }
    }

    #[gpui::test]
    fn the_last_row_of_a_list_can_be_scrolled_above_the_card(cx: &mut TestAppContext) {
        let rows = (0..40).map(|at| {
            let id = format!("t{at}");
            crate::test_support::rows::thread(&id, 0, "Sync")
        });
        let shell = Shell::new(vec![(project("here", "home"), rows.collect())]);
        let mut screen = Screen::open(cx, shell);
        for height in [90.0, 300.0] {
            let raised = false;
            screen.answer(&Answer::RunningStands { height, raised });
            screen.draw();
            screen.scroll_to_the_end();
            let end = screen.element("row home t39").frame.bottom();
            let card = px(HEIGHT - height - 10.0);
            assert!(end <= card && end > card - px(30.0), "{end} over {card}");
        }
    }

    #[gpui::test]
    fn it_takes_no_room_while_one_searches(cx: &mut TestAppContext) {
        let mut screen = with_spaces(cx);
        let room = |screen: &Screen<'_>| {
            let view = &screen.view;
            view.read_with(screen.cx, |view, _| view.room_of_the_card())
        };
        assert!((room(&screen) - 100.0).abs() < f32::EPSILON);
        screen.swipe(Gesture::Search, point(px(0.0), px(180.0)));
        assert!(room(&screen) <= 0.0);
    }

    fn set_text(
        screen: &mut Screen<'_>,
        scale: f32,
    ) {
        screen
            .cx
            .update(|window, _| window.set_rem_size(px(16.0 * scale)));
        screen.refresh();
    }

    #[gpui::test]
    fn the_card_says_the_sizes_the_tree_draws_with(cx: &mut TestAppContext) {
        let mut screen = with_spaces(cx);
        let usual = told(&screen).text;
        let sizes = [usual.name, usual.mono_name, usual.name_line, usual.detail];
        assert_eq!(sizes, [17.0, 15.5, 22.0, 13.5]);
        let sizes = [
            usual.mono_detail,
            usual.detail_line,
            usual.spinner,
            usual.gap,
        ];
        assert_eq!(sizes, [12.0, 18.0, 17.0, 12.0]);
        assert_eq!(
            (usual.scale, usual.parts_gap, usual.huge),
            (1.0, 5.0, false)
        );
        set_text(&mut screen, 3.0);
        let large = told(&screen).text;
        assert_eq!((large.scale, large.name, large.huge), (3.0, 51.0, true));
        assert_eq!(large.spinner, 25.5, "a picture grows only so far");
    }

    #[gpui::test]
    fn at_large_text_the_closed_card_has_fewer_rows(cx: &mut TestAppContext) {
        let mut screen = with_spaces(cx);
        let rows = working(home(), &["drafts", "stops", "dark", "map"]);
        screen.shell.put("home", &rows);
        screen.refresh();
        for (scale, shown) in [(1.0, 3), (3.1, 1), (1.0, 3)] {
            set_text(&mut screen, scale);
            let running = told(&screen);
            assert_eq!(running.rows.len(), shown, "{scale}");
            let more = format!("{} more running", 4 - shown);
            assert_eq!(running.more, Some(more), "{scale}");
        }
    }
}
