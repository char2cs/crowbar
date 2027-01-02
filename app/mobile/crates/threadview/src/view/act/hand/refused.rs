use gpui::Context;
use sidebar::{Command, Row, RowId};
use ui::Motion;

use crate::view::View;
use crate::view::act::send::words;
use crate::view::carry::parting::{Parting, Standing};
use crate::view::event::Event;

impl View {
    pub fn turned_down(
        &mut self,
        (title, reason): (String, String),
        cx: &mut Context<'_, Self>,
    ) -> bool {
        self.refresh(cx);
        let flying = self.dropped.as_mut().filter(|parting| parting.returns);
        let returning = self.landing.as_mut().filter(|parting| parting.returns);
        if let Some(parting) = returning.or(flying) {
            let first = parting.problem.take();
            let both = first.into_iter().chain([(title, reason)]);
            both.for_each(|(title, reason)| cx.emit(Event::Problem { title, reason }));
            return true;
        }
        self.send_back(Some((title, reason)), cx)
    }

    pub fn unanswered(
        &mut self,
        row: &RowId,
        cx: &mut Context<'_, Self>,
    ) {
        self.refresh(cx);
        let mut waits = self.dropped.iter();
        if waits.any(|dropped| &dropped.row == row && !dropped.returns) {
            self.send_back(None, cx);
        }
        self.accepted(row);
    }

    fn send_back(
        &mut self,
        problem: Option<(String, String)>,
        cx: &mut Context<'_, Self>,
    ) -> bool {
        let Some(mut dropped) = self.dropped.take() else {
            return false;
        };
        let tree = self.shelf.tree(&dropped.space);
        let is_back = standing(&tree.rows, &dropped.row) == dropped.from;
        if is_back {
            dropped.returns = true;
            dropped.problem = problem;
        }
        self.dropped = Some(dropped);
        if is_back && self.landing.is_none() {
            self.turn_around(cx);
        }
        is_back
    }

    pub fn accepted(
        &mut self,
        row: &RowId,
    ) {
        self.dropped
            .take_if(|dropped| &dropped.row == row && !dropped.returns);
    }

    pub(crate) fn hand_over(
        &mut self,
        command: Command,
        cx: &mut Context<'_, Self>,
    ) {
        let sent = self.commands.dispatch(command);
        self.dropped = self.landing.clone().filter(|_| sent.is_ok());
        if let (Err(error), Some(landing)) = (sent, self.landing.as_mut()) {
            landing.unsaid = Some(words(error));
        }
        self.refresh(cx);
    }

    pub(crate) fn turn_around(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let refused = self.dropped.take_if(|dropped| dropped.returns);
        let Some(mut parting) = refused else {
            return;
        };
        parting.turn_around(self.clock.now(), Motion::of(cx));
        self.landing = Some(parting);
        cx.notify();
    }

    pub(crate) fn finish_return(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        let is_back = |parting: &mut Parting| parting.returns && !parting.is_moving(now, motion);
        if let Some(parting) = self.landing.take_if(is_back) {
            self.say_what_is_left(parting, cx);
            cx.notify();
        }
    }

    pub(crate) fn put_away(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let left = [self.landing.take(), self.dropped.take()];
        for parting in left.into_iter().flatten() {
            self.say_what_is_left(parting, cx);
        }
    }

    fn say_what_is_left(
        &mut self,
        parting: Parting,
        cx: &mut Context<'_, Self>,
    ) {
        if let Some((title, reason)) = parting.unsaid {
            self.refuse(title, reason, cx);
        }
        if let Some((title, reason)) = parting.problem {
            cx.emit(Event::Problem { title, reason });
        }
    }
}

pub(crate) fn standing(
    rows: &[Row],
    id: &RowId,
) -> Standing {
    let Some(at) = rows.iter().position(|row| &row.id == id) else {
        return Standing::default();
    };
    let depth = rows.get(at).map_or(0, |row| row.depth);
    let above = || rows.iter().take(at).rev();
    let holder = above().find(|row| row.depth < depth);
    let before = above().take_while(|row| row.depth >= depth);
    let beside = before.filter(|row| row.depth == depth).map(|row| &row.id);
    let beside = beside.take(1).last();
    (holder.map(|row| row.id.clone()), beside.cloned())
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};
    use sheet::{Answer, Phase};

    use super::*;
    use crate::test_support::rows::{home, working};
    use crate::test_support::screen::{SETTLE, Screen};

    fn dropped_above_ideas(cx: &mut TestAppContext) -> Screen<'_> {
        let mut screen = Screen::at_home(cx);
        let own = screen.part_of("row home locks", 0.5);
        let above = screen.part_of("row home ideas", 0.05);
        screen.carry("row home locks", own, Phase::Began);
        screen.carry("row home locks", above, Phase::Ended);
        screen
    }

    fn moved() -> Vec<Row> {
        let mut rows = home();
        let at = rows.iter().position(|row| row.id.as_str() == "locks");
        let row = rows.remove(at.expect("the thread"));
        let before = rows.iter().position(|row| row.id.as_str() == "ideas");
        rows.insert(before.expect("the folder"), row);
        rows
    }

    fn refuse(screen: &mut Screen<'_>) -> bool {
        let words = ("Move".to_owned(), "It is working".to_owned());
        screen
            .view
            .update(screen.cx, |view, cx| view.turned_down(words, cx))
    }

    fn told(screen: &Screen<'_>) -> usize {
        let told = screen.told.borrow();
        let problems = told
            .iter()
            .filter(|event| matches!(event, Event::Problem { .. }));
        problems.count()
    }

    #[gpui::test]
    fn refused_while_it_flies_it_goes_back_once_it_has_landed(cx: &mut TestAppContext) {
        let mut screen = dropped_above_ideas(cx);
        assert!(refuse(&mut screen));
        screen.wait(SETTLE);
        assert_eq!(told(&screen), 0);
        assert_eq!(screen.ids("row"), ["home crowbar", "home ideas"]);
        screen.answer(&Answer::Landed);
        assert_eq!(told(&screen), 0, "the row is on its way");
        screen.wait(SETTLE);
        assert_eq!(told(&screen), 1);
        assert_eq!(screen.ids("row").len(), 3);
    }

    #[gpui::test]
    fn refused_after_it_has_landed_it_leaves_its_new_place_first(cx: &mut TestAppContext) {
        let mut screen = dropped_above_ideas(cx);
        screen.shell.put("home", &moved());
        screen.refresh();
        screen.answer(&Answer::Landed);
        screen.shell.put("home", &home());
        assert!(refuse(&mut screen));
        assert_eq!(told(&screen), 0);
        screen.wait(SETTLE);
        screen.wait(SETTLE);
        assert_eq!(told(&screen), 1);
        assert_eq!(screen.ids("row").len(), 3);
    }

    #[gpui::test]
    fn the_returning_row_comes_back_in_its_place_while_it_opens(cx: &mut TestAppContext) {
        let mut screen = dropped_above_ideas(cx);
        assert!(refuse(&mut screen));
        screen.answer(&Answer::Landed);
        screen.wait(Duration::from_millis(60));
        let coming = screen.element("row home locks").frame.size.height;
        assert!(coming > px(0.0) && coming < px(50.0), "{coming:?}");
        screen.wait(SETTLE);
        let back = screen.element("row home locks").frame.size.height;
        assert_eq!(back, px(50.0));
    }

    #[gpui::test]
    fn what_is_refused_while_the_row_stays_moved_is_not_about_it(cx: &mut TestAppContext) {
        let mut screen = dropped_above_ideas(cx);
        screen.shell.put("home", &moved());
        screen.answer(&Answer::Landed);
        assert!(!refuse(&mut screen));
        screen.wait(SETTLE);
        assert_eq!(told(&screen), 0);
    }

    #[gpui::test]
    fn a_folder_with_a_working_thread_goes_back_with_all_that_is_in_it(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let rows = working(home(), &["game"]);
        screen.shell.put("home", &rows);
        screen.refresh();
        let own = screen.part_of("row home ideas", 0.5);
        let first = screen.part_of("row home crowbar", 0.05);
        screen.carry("row home ideas", own, Phase::Began);
        screen.carry("row home ideas", first, Phase::Ended);
        let mut moved = rows.clone();
        let at = moved.iter().position(|row| row.id.as_str() == "ideas");
        let at = at.expect("the folder");
        let folder: Vec<Row> = moved.drain(at..at + 3).collect();
        moved.splice(0..0, folder);
        screen.shell.put("home", &moved);
        screen.refresh();
        screen.answer(&Answer::Landed);
        screen.shell.put("home", &rows);
        assert!(refuse(&mut screen));
        screen.wait(SETTLE);
        screen.wait(SETTLE);
        assert_eq!(told(&screen), 1);
        let ids = ["home crowbar", "home ideas", "home locks"];
        assert_eq!(screen.ids("row"), ids);
        let value = screen.element("row home ideas").value;
        assert_eq!(value.as_deref(), Some("2 threads, Working"));
    }

    fn problems(screen: &Screen<'_>) -> Vec<String> {
        let told = screen.told.borrow();
        let said = told.iter().filter_map(|event| match event {
            Event::Problem { reason, .. } => Some(reason.clone()),
            _ => None,
        });
        said.collect()
    }

    fn refuse_for(
        screen: &mut Screen<'_>,
        reason: &str,
    ) -> bool {
        let words = ("Move".to_owned(), reason.to_owned());
        screen
            .view
            .update(screen.cx, |view, cx| view.turned_down(words, cx))
    }

    fn drop_again(screen: &mut Screen<'_>) {
        screen.answer(&Answer::Landed);
        screen.told.borrow_mut().clear();
        let own = screen.part_of("row home locks", 0.5);
        let above = screen.part_of("row home ideas", 0.05);
        screen.carry("row home locks", own, Phase::Began);
        screen.carry("row home locks", above, Phase::Ended);
    }

    fn says_both(
        screen: &mut Screen<'_>,
        landed_between: &[Answer],
    ) {
        assert!(refuse_for(screen, "first"));
        for answer in landed_between {
            screen.answer(answer);
        }
        assert!(refuse_for(screen, "second"));
        screen.answer(&Answer::Landed);
        screen.wait(SETTLE);
        screen.wait(SETTLE);
        assert_eq!(problems(screen), ["first", "second"], "{landed_between:?}");
    }

    #[gpui::test]
    fn a_second_refusal_says_both_in_order_and_none_twice(cx: &mut TestAppContext) {
        let mut screen = dropped_above_ideas(cx);
        says_both(&mut screen, &[]);
        drop_again(&mut screen);
        says_both(&mut screen, &[Answer::Landed]);
    }

    fn leave_unanswered(
        screen: &mut Screen<'_>,
        row: &str,
    ) {
        let row = RowId::from(row);
        screen
            .view
            .update(screen.cx, |view, cx| view.unanswered(&row, cx));
    }

    #[gpui::test]
    fn a_drop_whose_answer_was_lost_goes_back_with_no_word(cx: &mut TestAppContext) {
        let mut screen = dropped_above_ideas(cx);
        screen.shell.put("home", &moved());
        screen.refresh();
        screen.answer(&Answer::Landed);
        screen.shell.put("home", &home());
        leave_unanswered(&mut screen, "locks");
        screen.wait(Duration::from_millis(60));
        let leaving = screen.element("row home locks").frame.size.height;
        assert!(leaving < px(50.0), "{leaving:?}");
        screen.wait(SETTLE);
        screen.wait(SETTLE);
        assert_eq!(told(&screen), 0);
        assert_eq!(screen.ids("row").len(), 3);
        assert!(!refuse(&mut screen), "the drop is over");
    }

    #[gpui::test]
    fn a_drop_that_was_done_after_all_stays_and_is_forgotten(cx: &mut TestAppContext) {
        let mut screen = dropped_above_ideas(cx);
        screen.answer(&Answer::Landed);
        screen.shell.put("home", &moved());
        leave_unanswered(&mut screen, "ideas");
        leave_unanswered(&mut screen, "locks");
        screen.shell.put("home", &home());
        assert!(!refuse(&mut screen), "a later refusal is not about it");
        assert_eq!(told(&screen), 0);
    }

    fn is_the_drops_after_taking(
        cx: &mut TestAppContext,
        row: &str,
    ) -> bool {
        let mut screen = dropped_above_ideas(cx);
        let taken = RowId::from(row);
        screen
            .view
            .update(screen.cx, |view, _| view.accepted(&taken));
        refuse(&mut screen)
    }

    #[gpui::test]
    fn a_drop_the_computer_took_is_forgotten(cx: &mut TestAppContext) {
        for (row, is_still_its) in [("locks", false), ("ideas", true)] {
            assert_eq!(is_the_drops_after_taking(cx, row), is_still_its, "{row}");
        }
    }

    #[test]
    fn a_row_stands_after_its_neighbour_inside_what_holds_it() {
        let cases = [
            ("crowbar", (None, None)),
            ("locks", (None, Some("ideas"))),
            ("game", (Some("ideas"), None)),
            ("map", (Some("ideas"), Some("game"))),
        ];
        for (row, (holder, beside)) in cases {
            let wanted = (holder.map(RowId::from), beside.map(RowId::from));
            assert_eq!(standing(&home(), &RowId::from(row)), wanted, "{row}");
        }
    }
}
