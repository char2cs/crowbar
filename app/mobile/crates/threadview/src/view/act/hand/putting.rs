use gpui::Context;
use sheet::{DropOperation, Request, Tick};
use sidebar::{Command, DropHint, DropRefusal, Row};
use ui::Motion;

use crate::view::View;
use crate::view::act::send::words;
use crate::view::carry::aim::Aim;
use crate::view::carry::carried::Carried;
use crate::view::carry::parting::Parting;
use crate::view::carry::room::Room;

impl View {
    pub(crate) fn landed(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let unsaid = self.landing.take().and_then(|landing| landing.unsaid);
        if let Some((title, reason)) = unsaid {
            self.refuse(title, reason, cx);
        }
        cx.notify();
    }

    pub(crate) fn proposal(&mut self) -> Option<Request> {
        let carried = self.carried.as_mut()?;
        let aim = carried.aim.as_ref();
        carried.refused = aim.and_then(|aim| aim.refusal.clone());
        let operation = match carried.refused {
            Some(_) => DropOperation::Forbidden,
            None => DropOperation::Move,
        };
        let frame = self.carried.as_ref().and_then(|one| self.frame_ahead(one));
        Some(Request::Drop { operation, frame })
    }

    pub(crate) fn put_down(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> Request {
        let Some(carried) = self.carried.take() else {
            return nowhere();
        };
        let hint = carried.aim.as_ref().and_then(|aim| aim.hint.clone());
        let Some(hint) = hint else {
            let refusal = carried.aim.map(|aim| why_not(aim, &carried.row));
            return self.turn_back(carried.parting, refusal, cx);
        };
        self.drop_on(hint, carried, cx)
    }

    fn drop_on(
        &mut self,
        hint: DropHint,
        carried: Carried,
        cx: &mut Context<'_, Self>,
    ) -> Request {
        let frame = self.frame_ahead(&carried);
        let gap = carried.gap();
        let command = Command::Drop {
            row: carried.row.id,
            target: hint.row,
            mode: hint.mode,
        };
        self.settle(carried.parting, gap, cx);
        let sent = self.commands.dispatch(command);
        if let (Err(error), Some(landing)) = (sent, self.landing.as_mut()) {
            landing.unsaid = Some(words(error));
        }
        self.refresh(cx);
        Request::Drop {
            operation: DropOperation::Move,
            frame,
        }
    }

    pub(crate) fn call_off(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> Request {
        let Some(carried) = self.carried.take() else {
            return self.flown_back();
        };
        let aimed = carried.aim.and_then(|aim| aim.refusal);
        let refusal = carried.refused.or(aimed);
        self.turn_back(carried.parting, refusal, cx)
    }

    fn flown_back(&self) -> Request {
        let landing = self.landing.as_ref();
        Request::Drop {
            operation: DropOperation::Cancel,
            frame: landing.and_then(|parting| self.frame_home(parting)),
        }
    }

    pub(crate) fn say_no(
        &mut self,
        refusal: DropRefusal,
        cx: &mut Context<'_, Self>,
    ) {
        Self::feel(Tick::Refusal, cx);
        let (title, reason) = in_words(refusal);
        self.refuse(title, reason, cx);
    }

    fn turn_back(
        &mut self,
        mut parting: Parting,
        refusal: Option<DropRefusal>,
        cx: &mut Context<'_, Self>,
    ) -> Request {
        if refusal.is_some() {
            Self::feel(Tick::Refusal, cx);
        }
        parting.unsaid = refusal.map(in_words);
        let frame = self.frame_home(&parting);
        self.settle(parting, Some(Room::Home), cx);
        Request::Drop {
            operation: DropOperation::Cancel,
            frame,
        }
    }

    fn settle(
        &mut self,
        mut parting: Parting,
        room: Option<Room>,
        cx: &Context<'_, Self>,
    ) {
        let room = room.filter(|room| self.has_room_for(&parting, room));
        parting.open(room.as_ref(), self.clock.now(), Motion::of(cx));
        self.landing = Some(parting);
    }
}

fn why_not(
    aim: Aim,
    row: &Row,
) -> DropRefusal {
    aim.refusal.unwrap_or_else(|| DropRefusal::unnamed(row))
}

fn in_words(refusal: DropRefusal) -> (Option<String>, String) {
    (refusal.title.map(str::to_owned), refusal.reason)
}

fn nowhere() -> Request {
    Request::Drop {
        operation: DropOperation::Cancel,
        frame: None,
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::TestAppContext;
    use sheet::{Answer, Phase};

    use super::*;
    use crate::test_support::rows::home;
    use crate::test_support::screen::Screen;

    const SETTLE: Duration = Duration::from_millis(400);

    fn screen(cx: &mut TestAppContext) -> Screen<'_> {
        Screen::at_home(cx)
    }

    fn lift(
        screen: &mut Screen<'_>,
        row: &str,
    ) {
        let at = screen.part_of(row, 0.5);
        screen.carry(row, at, Phase::Began);
    }

    fn said(screen: &mut Screen<'_>) -> Vec<(&'static str, String)> {
        screen
            .toasts
            .read_with(screen.cx, |toasts, _| toasts.shown())
    }

    fn answered(reply: Option<Request>) -> DropOperation {
        match reply {
            Some(Request::Drop { operation, .. }) => operation,
            other => panic!("an answer: {other:?}"),
        }
    }

    #[gpui::test]
    fn what_is_refused_flies_back_and_is_said_once_it_has_landed(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        screen.press("row home crowbar");
        lift(&mut screen, "row home later");
        let branch = screen.part_of("row home release", 0.5);
        let over = screen.carry("row home later", branch, Phase::Moved);
        assert_eq!(answered(over), DropOperation::Forbidden);
        let back = screen.carry("row home later", branch, Phase::Cancelled);
        assert_eq!(answered(back), DropOperation::Cancel);
        assert_eq!(said(&mut screen), [], "a message would cut the flight");
        assert_eq!(screen.ticks().last(), Some(&Tick::Refusal));
        screen.answer(&Answer::Landed);
        let words = "Can't move Later there".to_owned();
        assert_eq!(said(&mut screen), [("error", words)]);
        assert_eq!(*screen.shell.sent.borrow(), []);
    }

    #[gpui::test]
    fn the_release_is_always_asked_for_unless_the_place_is_refused(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        let own = screen.part_of("row home locks", 0.5);
        screen.carry("row home locks", own, Phase::Began);
        let header = screen.part_of("space home", 0.5);
        for at in [own, header] {
            let reply = screen.carry("row home locks", at, Phase::Moved);
            assert_eq!(answered(reply), DropOperation::Move, "{at:?}");
        }
        let stays = screen.carry("row home locks", header, Phase::Ended);
        assert_eq!(answered(stays), DropOperation::Cancel);
        screen.answer(&Answer::Landed);
        assert_eq!(said(&mut screen), [], "let go outside of the list");
        assert_eq!(*screen.shell.sent.borrow(), []);
    }

    #[gpui::test]
    fn a_place_that_takes_nothing_is_said_when_the_row_is_back(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        let mut rows = home();
        let ideas = rows.iter_mut().find(|row| row.id.as_str() == "ideas");
        let ideas = ideas.expect("the folder");
        ideas.owner = Some("git".to_owned());
        ideas.owner_off = Some("Git".to_owned());
        screen.shell.put("home", &rows);
        screen.refresh();
        screen.press("row home ideas");
        screen.press("back");
        lift(&mut screen, "row home locks");
        screen.press("row home ideas");
        let title = screen.part_of("title", 0.5);
        screen.carry("row home locks", title, Phase::Ended);
        screen.answer(&Answer::Landed);
        let words = "Can't move Lock files there".to_owned();
        assert_eq!(said(&mut screen), [("error", words)]);
        assert_eq!(*screen.shell.sent.borrow(), []);
    }

    #[gpui::test]
    fn what_the_computer_will_not_do_is_said_once_the_row_has_landed(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        screen.shell.refusal.replace(Some("Not now".to_owned()));
        lift(&mut screen, "row home locks");
        let folder = screen.part_of("row home ideas", 0.5);
        screen.carry("row home locks", folder, Phase::Ended);
        assert_eq!(said(&mut screen), []);
        screen.answer(&Answer::Landed);
        assert_eq!(said(&mut screen), [("error", "Not now".to_owned())]);
    }

    #[gpui::test]
    fn a_dropped_row_is_not_drawn_until_ios_has_landed_it(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        lift(&mut screen, "row home locks");
        let folder = screen.part_of("row home ideas", 0.5);
        screen.carry("row home locks", folder, Phase::Ended);
        screen.wait(SETTLE);
        assert_eq!(screen.ids("row"), ["home crowbar", "home ideas"]);
        screen.answer(&Answer::Landed);
        screen.draw();
        assert_eq!(screen.ids("row").len(), 3);
    }

    #[gpui::test]
    fn a_row_that_moved_while_it_flies_is_still_not_drawn(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        lift(&mut screen, "row home locks");
        let above = screen.part_of("row home ideas", 0.05);
        screen.carry("row home locks", above, Phase::Ended);
        let mut rows = home();
        let at = rows.iter().position(|row| row.id.as_str() == "locks");
        let row = rows.remove(at.expect("the thread"));
        let before = rows.iter().position(|row| row.id.as_str() == "ideas");
        rows.insert(before.expect("the folder"), row);
        screen.shell.put("home", &rows);
        screen.refresh();
        screen.wait(SETTLE);
        assert_eq!(screen.ids("row"), ["home crowbar", "home ideas"]);
    }

    #[gpui::test]
    fn called_off_twice_it_still_knows_where_the_picture_flies(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        lift(&mut screen, "row home locks");
        let at = screen.part_of("row home ideas", 0.05);
        let first = screen.carry("row home locks", at, Phase::Cancelled);
        let again = screen.carry("row home locks", at, Phase::Cancelled);
        assert!(matches!(first, Some(Request::Drop { frame: Some(_), .. })));
        assert_eq!(again, first);
    }
}
