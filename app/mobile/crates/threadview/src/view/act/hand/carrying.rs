use std::time::Duration;

use gpui::{Context, Pixels, Point, Task, px};
use sheet::{Phase, Request, Tick};
use sidebar::{DropRefusal, EdgeScroll};
use ui::Motion;

use crate::look::thing::Thing;
use crate::view::View;
use crate::view::act::hand::refused::standing;
use crate::view::carry::aim::Aim;
use crate::view::carry::carried::Carried;
use crate::view::carry::door::Door;
use crate::view::carry::parting::Parting;
use crate::view::carry::room::Room;

pub(crate) const DWELL: Duration = Duration::from_millis(640);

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
                self.lift_if_not_begun(&thing, at, cx);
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

    pub(crate) fn drop_carried(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.put_away(cx);
        if let Some(carried) = self.carried.take() {
            self.say_no(DropRefusal::unnamed(&carried.row), cx);
        }
    }

    #[must_use]
    pub fn is_carrying(&self) -> bool {
        self.carried.is_some()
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
        if self.shown().is_none() {
            return;
        }
        let gap = aim.and_then(|aim| aim.gap.clone());
        let room = gap.filter(|room| self.has_room_for(&carried.parting, room));
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        if let Some(carried) = &mut self.carried {
            let wanted = room.unwrap_or(Room::Home);
            carried.parting.open(Some(&wanted), now, motion);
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
        let bottom = f32::from(bounds.bottom()) - self.room_of_the_card();
        let edges = EdgeScroll::between((bounds.top().into(), bottom));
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
        let mut parting = Parting::new(space.clone(), row.id.clone(), heights);
        parting.from = standing(&self.shelf.tree(&space).rows, &row.id);
        self.put_away(cx);
        self.carried = Some(Carried::new(parting, row, at));
        self.aim(cx);
    }

    fn lift_if_not_begun(
        &mut self,
        thing: &Thing,
        at: Point<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        if self.parting().is_none() {
            self.lift(thing, at, cx);
        }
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
}

#[cfg(test)]
mod tests {
    use gpui::{Bounds, Pixels, Point, TestAppContext, point, px};
    use sheet::{Answer, Request};
    use sidebar::{Command, DropMode, ProjectId, RowId};

    use super::*;
    use crate::test_support::rows::{home, thread};
    use crate::test_support::screen::{HEIGHT, SETTLE, Screen};
    use crate::test_support::shell::{Shell, project};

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
        screen.answer(&Answer::Landed);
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
        let rest = ["row home crowbar", "row home ideas"];
        let rest = rest.map(|id| (id, screen.element(id).frame));
        lift(&mut screen, "row home locks");
        assert_eq!(screen.ticks(), [], "lifting is felt by itself");
        for (row, ratio, felt, pause) in CASES {
            let at = at_rest(&rest, row, ratio);
            screen.carry("row home locks", at, Phase::Moved);
            screen.wait(pause);
            assert_eq!(screen.ticks(), vec![Tick::Selection; felt], "{row} {ratio}");
        }
        let at = at_rest(&rest, "row home ideas", 0.5);
        screen.carry("row home locks", at, Phase::Ended);
        assert_eq!(screen.ticks(), [Tick::Selection; 3]);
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

    fn at_rest(
        rest: &[(&str, Bounds<Pixels>)],
        row: &str,
        share: f32,
    ) -> Point<Pixels> {
        let found = rest.iter().find(|(id, _)| *id == row);
        let (_, frame) = found.expect("a row that was measured");
        point(frame.center().x, frame.top() + frame.size.height * share)
    }

    fn holes(screen: &mut Screen<'_>) -> usize {
        let shown = screen.elements().into_iter();
        let rows = shown.filter(|part| part.id.starts_with("row "));
        let frames: Vec<_> = rows.map(|part| part.frame).collect();
        let pairs = frames.iter().zip(frames.iter().skip(1));
        let apart = pairs.filter(|(above, below)| below.top() - above.bottom() > px(10.0));
        apart.count()
    }

    fn nests(screen: &mut Screen<'_>) -> Option<RowId> {
        let hint = |view: &View, _: &gpui::App| view.carried.as_ref()?.aim.as_ref()?.hint.clone();
        let hint = screen.view.read_with(screen.cx, hint)?;
        (hint.mode == DropMode::Into).then_some(hint.row)
    }

    #[gpui::test]
    fn a_row_is_lit_or_a_gap_is_open_but_never_both(cx: &mut TestAppContext) {
        type Case = (&'static str, f32, Option<&'static str>);
        const CASES: [Case; 6] = [
            ("c", 0.05, None),
            ("c", 0.5, Some("c")),
            ("d", 0.5, Some("d")),
            ("d", 0.95, None),
            ("b", 0.5, Some("b")),
            ("c", 0.05, None),
        ];
        let rows = ["a", "b", "c", "d", "e"].map(|id| thread(id, 0, id));
        let shell = Shell::new(vec![(project("here", "home"), rows.to_vec())]);
        let mut screen = Screen::open(cx, shell);
        let ids = ["row home b", "row home c", "row home d"];
        let rest = ids.map(|id| (id, screen.element(id).frame));
        lift(&mut screen, "row home a");
        for (row, ratio, lit) in CASES {
            let id = format!("row home {row}");
            let at = at_rest(&rest, &id, ratio);
            screen.carry("row home a", at, Phase::Moved);
            screen.wait(SETTLE);
            assert_eq!(nests(&mut screen), lit.map(RowId::from), "{row} {ratio}");
            assert_eq!(
                holes(&mut screen),
                usize::from(lit.is_none()),
                "{row} {ratio}"
            );
            let is_under = lit.is_none() || screen.element(&id).frame.contains(&at);
            assert!(is_under, "{row} stays under the finger");
        }
    }

    #[gpui::test]
    fn a_finger_that_moves_before_the_drag_has_begun_lifts_the_row(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        let at = screen.part_of("row home ideas", 0.05);
        let reply = screen.carry("row home locks", at, Phase::Moved);
        assert!(reply.is_some(), "{reply:?}");
        assert!(
            screen
                .view
                .read_with(screen.cx, |view, _| view.is_carrying())
        );
    }

    #[gpui::test]
    fn a_carry_that_loses_its_space_says_so(cx: &mut TestAppContext) {
        let spaces = [("here", "home"), ("here", "away")];
        let spaces = spaces.map(|(host, name)| (project(host, name), home()));
        let mut screen = Screen::open(cx, Shell::new(spaces.to_vec()));
        lift(&mut screen, "row home locks");
        let away = ProjectId::from("away");
        screen.shell.active.borrow_mut().insert("here".into(), away);
        screen.refresh();
        let toasts = screen
            .toasts
            .read_with(screen.cx, |toasts, _| toasts.shown());
        assert_eq!(
            toasts,
            [("error", "Can't move Lock files there".to_owned())]
        );
        assert!(
            !screen
                .view
                .read_with(screen.cx, |view, _| view.is_carrying())
        );
    }

    #[gpui::test]
    fn the_largest_text_is_carried_by_its_higher_rows(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        screen
            .cx
            .update(|window, _| window.set_rem_size(px(16.0 * 53.0 / 17.0)));
        screen.refresh();
        let row = screen.element("row home locks").frame;
        let second = screen.element("row home ideas").frame;
        lift(&mut screen, "row home locks");
        let above = point(second.center().x, second.top() + px(4.0));
        let reply = screen.carry("row home locks", above, Phase::Moved);
        let Some(Request::Drop { frame, .. }) = reply else {
            panic!("an answer: {reply:?}");
        };
        let frame = frame.expect("a place");
        assert!((frame.height - f32::from(row.size.height)).abs() < 0.5);
        screen.wait(SETTLE);
        let moved = screen.element("row home ideas").frame.top();
        assert!(moved >= second.top() + row.size.height, "{moved:?}");
        screen.carry("row home locks", above, Phase::Ended);
        let wanted = dropped("locks", "ideas", DropMode::Before);
        assert_eq!(*screen.shell.sent.borrow(), [wanted]);
    }

    #[gpui::test]
    fn a_row_that_is_held_over_the_card_scrolls_the_list_and_aims_at_nothing(
        cx: &mut TestAppContext
    ) {
        let rows = (0..40).map(|at| thread(&format!("t{at}"), 0, "Sync"));
        let shell = Shell::new(vec![(project("here", "home"), rows.collect())]);
        let mut screen = Screen::open(cx, shell);
        let (height, raised) = (300.0, false);
        screen.answer(&Answer::RunningStands { height, raised });
        let id = "row home t1";
        let from = screen.part_of(id, 0.5);
        screen.carry(id, from, Phase::Began);
        for (y, scrolls) in [(400.0, false), (HEIGHT - 300.0, true)] {
            screen.carry(id, point(px(200.0), px(y)), Phase::Moved);
            screen.draw();
            let (pull, aim) = screen
                .view
                .read_with(screen.cx, |view, _| (view.pull(), view.aimed()));
            assert_eq!((pull.is_some(), aim.is_none()), (scrolls, scrolls), "{y}");
        }
    }
}
