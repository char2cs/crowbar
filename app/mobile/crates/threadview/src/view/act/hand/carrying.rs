use std::time::Duration;

use gpui::{Context, Pixels, Point, Task, px};
use sheet::{DropOperation, Phase, Request, Tick};
use sidebar::{Command, DropHint, DropRefusal, EdgeScroll};
use ui::Motion;

use crate::look::thing::Thing;
use crate::view::View;
use crate::view::carry::aim::Aim;
use crate::view::carry::carried::Carried;
use crate::view::carry::door::Door;
use crate::view::carry::parting::Parting;
use crate::view::carry::room::Room;

const DWELL: Duration = Duration::from_millis(640);

impl View {
    pub fn carry(
        &mut self,
        row: &str,
        (at, phase): (Point<Pixels>, Phase),
        cx: &mut Context<'_, Self>,
    ) -> Option<Request> {
        let thing = Thing::named(row).filter(|thing| matches!(thing, Thing::Row(..)))?;
        self.carried.iter_mut().for_each(|carried| carried.at = at);
        cx.notify();
        match phase {
            Phase::Began => {
                self.lift(&thing, at, cx);
                None
            },
            Phase::Moved => {
                self.aim(cx);
                self.proposal()
            },
            Phase::Ended => {
                self.aim(cx);
                Some(self.put_down(cx))
            },
            Phase::Cancelled => Some(self.call_off(cx)),
        }
    }

    pub(crate) fn landed(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.landing = None;
        cx.notify();
    }

    pub(crate) fn drop_carried(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        (self.carried, self.landing) = (None, None);
        cx.notify();
    }

    pub(crate) fn parting(&self) -> Option<&Parting> {
        let held = self.carried.as_ref().map(|carried| &carried.parting);
        held.or(self.landing.as_ref())
    }

    pub(crate) fn aim(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let aim = self.aimed();
        let door = aim.as_ref().and_then(|aim| aim.door.clone());
        self.part(aim.as_ref(), cx);
        let Some(carried) = &mut self.carried else {
            return;
        };
        let gap = aim.as_ref().and_then(|aim| aim.gap.clone());
        let is_new = gap.is_some() && gap != carried.gap();
        carried.aim = aim;
        if is_new {
            Self::feel(Tick::Selection, cx);
        }
        let is_resting = door.as_ref().is_some_and(|door| carried.rests_on(door));
        if is_resting {
            return;
        }
        carried.rest = door.map(|door| (door.clone(), Self::rest_on(door, cx)));
    }

    fn part(
        &mut self,
        aim: Option<&Aim>,
        cx: &Context<'_, Self>,
    ) {
        let Some(carried) = &self.carried else {
            return;
        };
        let wanted = match aim {
            None => Some(Room::Home),
            Some(aim) => aim
                .gap
                .clone()
                .filter(|room| self.has_room_for(&carried.parting, room)),
        };
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        if let Some((room, carried)) = wanted.zip(self.carried.as_mut()) {
            carried.parting.open(Some(&room), now, motion);
        }
    }

    fn rest_on(
        door: Door,
        cx: &Context<'_, Self>,
    ) -> Task<()> {
        cx.spawn(async move |this, cx| {
            cx.background_executor().timer(DWELL).await;
            this.update(cx, |this, cx| this.open_door(&door, cx))
                .unwrap_or_else(|error| tracing::debug!(%error, "closed while carrying"));
        })
    }

    pub(crate) fn pull(&self) -> Option<Pixels> {
        let at = self.carried.as_ref()?.at;
        let bounds = self.scrolls.get(&self.spot(self.stand.level)?)?.bounds();
        if !bounds.contains(&at) {
            return None;
        }
        let edges = EdgeScroll::between((bounds.top().into(), bounds.bottom().into()));
        let pull = edges.pull(at.y.into());
        (pull != 0.0).then(|| px(pull))
    }

    fn lift(
        &mut self,
        thing: &Thing,
        at: Point<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        let row = self.row_of(thing);
        let space = self.shelf.active().map(|space| space.id.clone());
        let Some((space, row)) = space.zip(row) else {
            return;
        };
        let heights = self.heights_of(&row.id);
        let parting = Parting::new(space, row.id.clone(), heights);
        self.landing = None;
        self.carried = Some(Carried::new(parting, row, at));
        self.aim(cx);
    }

    fn open_door(
        &mut self,
        door: &Door,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(carried) = &mut self.carried else {
            return;
        };
        (carried.aim, carried.rest) = (None, None);
        match door {
            Door::Back => self.go_back(cx),
            Door::Into(row) => self.open_rows((row, self.stand.level), cx),
        }
    }

    fn proposal(&self) -> Option<Request> {
        let carried = self.carried.as_ref()?;
        let operation = operation(carried.aim.as_ref());
        let is_move = operation == DropOperation::Move;
        let frame = is_move.then(|| self.frame_ahead(carried)).flatten();
        Some(Request::Drop { operation, frame })
    }

    fn put_down(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> Request {
        let Some(carried) = self.carried.take() else {
            return nowhere();
        };
        let hint = carried.aim.as_ref().and_then(|aim| aim.hint.clone());
        let Some(hint) = hint else {
            self.say_why_not(&carried, cx);
            return self.fly_back(carried.parting, cx);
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
        self.send(command, cx);
        Request::Drop {
            operation: DropOperation::Move,
            frame,
        }
    }

    fn call_off(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) -> Request {
        let Some(carried) = self.carried.take() else {
            return nowhere();
        };
        let refusal = carried.aim.and_then(|aim| aim.refusal);
        if let Some(refusal) = refusal {
            self.say_no(refusal, cx);
        }
        self.fly_back(carried.parting, cx)
    }

    fn say_why_not(
        &mut self,
        carried: &Carried,
        cx: &mut Context<'_, Self>,
    ) {
        let refusal = carried.aim.as_ref().and_then(|aim| aim.refusal.clone());
        let is_home = self.is_over_its_own_place(carried);
        let refusal = refusal.or_else(|| (!is_home).then(|| DropRefusal::unnamed(&carried.row)));
        if let Some(refusal) = refusal {
            self.say_no(refusal, cx);
        }
    }

    fn say_no(
        &mut self,
        refusal: DropRefusal,
        cx: &mut Context<'_, Self>,
    ) {
        Self::feel(Tick::Refusal, cx);
        self.refuse(refusal.title.map(str::to_owned), refusal.reason, cx);
    }

    fn fly_back(
        &mut self,
        parting: Parting,
        cx: &Context<'_, Self>,
    ) -> Request {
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

fn operation(aim: Option<&Aim>) -> DropOperation {
    match aim {
        Some(Aim {
            refusal: Some(_), ..
        }) => DropOperation::Forbidden,
        Some(Aim { hint: Some(_), .. }) => DropOperation::Move,
        _ => DropOperation::Cancel,
    }
}

fn nowhere() -> Request {
    Request::Drop {
        operation: DropOperation::Cancel,
        frame: None,
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, point, px};
    use sheet::{Answer, DropOperation};
    use sidebar::{DropMode, RowId};

    use super::*;
    use crate::test_support::screen::Screen;

    fn screen(cx: &mut TestAppContext) -> Screen<'_> {
        Screen::at_home(cx)
    }

    fn dropped(
        row: &str,
        target: &str,
        mode: DropMode,
    ) -> Command {
        Command::Drop {
            row: RowId::from(row),
            target: RowId::from(target),
            mode,
        }
    }

    fn lift(
        screen: &mut Screen<'_>,
        row: &str,
    ) {
        let at = screen.part_of(row, 0.5);
        screen.carry(row, at, Phase::Began);
    }

    #[gpui::test]
    fn a_row_is_put_into_a_folder(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        lift(&mut screen, "row home locks");
        let folder = screen.part_of("row home ideas", 0.5);
        screen.carry("row home locks", folder, Phase::Moved);
        screen.carry("row home locks", folder, Phase::Ended);
        assert_eq!(
            *screen.shell.sent.borrow(),
            [dropped("locks", "ideas", DropMode::Into)]
        );
    }

    #[gpui::test]
    fn between_two_rows_is_a_place_too(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        lift(&mut screen, "row home locks");
        let above = screen.element("row home crowbar").frame;
        let gap = above.bottom_left() + point(px(1.0), px(1.0));
        screen.carry("row home locks", gap, Phase::Ended);
        assert_eq!(
            *screen.shell.sent.borrow(),
            [dropped("locks", "ideas", DropMode::Before)]
        );
    }

    const SETTLE: Duration = Duration::from_millis(400);

    #[gpui::test]
    fn a_folder_opens_under_a_row_that_rests_on_it(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        lift(&mut screen, "row home locks");
        let folder = screen.part_of("row home ideas", 0.5);
        screen.carry("row home locks", folder, Phase::Moved);
        screen.cx.executor().advance_clock(DWELL);
        screen.cx.run_until_parked();
        screen.wait(SETTLE);
        screen.wait(SETTLE);
        assert_eq!(screen.ids("row"), ["home game", "home map"]);
        let below = screen.part_of("row home map", 0.9);
        screen.carry("row home locks", below, Phase::Moved);
        screen.carry("row home locks", below, Phase::Ended);
        assert_eq!(
            *screen.shell.sent.borrow(),
            [dropped("locks", "map", DropMode::After)]
        );
    }

    #[gpui::test]
    fn the_way_out_is_the_back_button(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        screen.press("row home ideas");
        lift(&mut screen, "row home game");
        let back = screen.part_of("back", 0.5);
        screen.carry("row home game", back, Phase::Ended);
        assert_eq!(
            *screen.shell.sent.borrow(),
            [dropped("game", "ideas", DropMode::After)]
        );
    }

    #[gpui::test]
    fn a_second_finger_opens_a_folder_meanwhile(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        lift(&mut screen, "row home locks");
        screen.press("row home crowbar");
        assert_eq!(screen.element("title").label, "crowbar");
        screen.wait(SETTLE);
        let end = screen.part_of("row home old", 0.5);
        screen.carry("row home locks", end, Phase::Ended);
        assert_eq!(
            *screen.shell.sent.borrow(),
            [dropped("locks", "old", DropMode::Into)]
        );
    }

    #[gpui::test]
    fn another_branch_refuses_a_folder_in_the_desktops_words(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        screen.press("row home crowbar");
        lift(&mut screen, "row home later");
        let branch = screen.part_of("row home release", 0.5);
        screen.carry("row home later", branch, Phase::Ended);
        assert_eq!(*screen.shell.sent.borrow(), []);
        let said = screen
            .toasts
            .read_with(screen.cx, |toasts, _| toasts.shown());
        assert_eq!(said, [("error", "Can't move Later there".to_owned())]);
        assert_eq!(screen.ticks().last(), Some(&Tick::Refusal));
    }

    #[gpui::test]
    fn a_new_place_is_felt_once_and_a_landing_is_left_to_ios(cx: &mut TestAppContext) {
        type Case = (&'static str, f32, usize, Duration);
        const CASES: [Case; 5] = [
            ("row home ideas", 0.5, 1, Duration::ZERO),
            ("row home ideas", 0.6, 1, Duration::ZERO),
            ("row home crowbar", 0.1, 2, SETTLE),
            ("row home crowbar", 0.15, 2, Duration::ZERO),
            ("row home ideas", 0.5, 3, SETTLE),
        ];
        let mut screen = screen(cx);
        lift(&mut screen, "row home locks");
        assert_eq!(screen.ticks(), [], "lifting is felt by itself");
        for (row, ratio, felt, rest) in CASES {
            let at = screen.part_of(row, ratio);
            screen.carry("row home locks", at, Phase::Moved);
            screen.wait(rest);
            assert_eq!(screen.ticks(), vec![Tick::Selection; felt], "{row} {ratio}");
        }
        let at = screen.part_of("row home ideas", 0.5);
        screen.carry("row home locks", at, Phase::Ended);
        assert_eq!(screen.ticks(), [Tick::Selection; 3]);
    }

    #[gpui::test]
    fn letting_go_on_the_title_of_the_folder_that_opened_puts_the_row_in_it(
        cx: &mut TestAppContext
    ) {
        let mut screen = screen(cx);
        lift(&mut screen, "row home locks");
        let folder = screen.part_of("row home ideas", 0.5);
        screen.carry("row home locks", folder, Phase::Moved);
        screen.cx.executor().advance_clock(DWELL);
        screen.cx.run_until_parked();
        screen.follow_level();
        let title = screen.part_of("title", 0.5);
        screen.carry("row home locks", title, Phase::Ended);
        assert_eq!(
            *screen.shell.sent.borrow(),
            [dropped("locks", "ideas", DropMode::Into)]
        );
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
    fn the_rows_move_apart_where_the_carried_one_will_land(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        let tops = |screen: &mut Screen<'_>| {
            ["row home crowbar", "row home ideas"].map(|id| screen.element(id).frame.top())
        };
        let [first, second] = tops(&mut screen);
        lift(&mut screen, "row home locks");
        assert_eq!(screen.ids("row"), ["home crowbar", "home ideas"]);
        let at = screen.part_of("row home ideas", 0.05);
        screen.carry("row home locks", at, Phase::Moved);
        screen.wait(SETTLE);
        let [above, below] = tops(&mut screen);
        assert_eq!(above, first);
        assert_eq!(below, second + px(54.0));
    }

    #[gpui::test]
    fn what_is_refused_is_forbidden_and_said_when_the_finger_lets_go(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        screen.press("row home crowbar");
        lift(&mut screen, "row home later");
        let branch = screen.part_of("row home release", 0.5);
        let over = screen.carry("row home later", branch, Phase::Moved);
        assert_eq!(answered(over), DropOperation::Forbidden);
        assert_eq!(said(&mut screen), []);
        let back = screen.carry("row home later", branch, Phase::Cancelled);
        assert_eq!(answered(back), DropOperation::Cancel);
        assert_eq!(
            said(&mut screen),
            [("error", "Can't move Later there".to_owned())]
        );
        assert_eq!(*screen.shell.sent.borrow(), []);
    }

    #[gpui::test]
    fn a_drop_that_changes_nothing_is_never_silent(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        let own = screen.part_of("row home locks", 0.5);
        screen.carry("row home locks", own, Phase::Began);
        let stays = screen.carry("row home locks", own, Phase::Ended);
        assert_eq!(answered(stays), DropOperation::Cancel);
        assert_eq!(said(&mut screen), [], "it went back to its own place");
        screen.answer(&Answer::Landed);
        lift(&mut screen, "row home locks");
        let header = screen.part_of("space home", 0.5);
        screen.carry("row home locks", header, Phase::Ended);
        let words = "Can't move Lock files there".to_owned();
        assert_eq!(said(&mut screen), [("error", words)]);
        assert_eq!(*screen.shell.sent.borrow(), []);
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
    fn a_carry_that_is_called_off_changes_nothing(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        let before = screen.elements();
        lift(&mut screen, "row home locks");
        let folder = screen.part_of("row home ideas", 0.5);
        screen.carry("row home locks", folder, Phase::Moved);
        screen.carry("row home locks", folder, Phase::Cancelled);
        screen.answer(&Answer::Landed);
        screen.cx.executor().advance_clock(DWELL);
        screen.draw();
        assert_eq!(*screen.shell.sent.borrow(), []);
        assert_eq!(screen.elements(), before);
        assert_eq!(screen.told.borrow().len(), screen.ticks().len());
    }
}
