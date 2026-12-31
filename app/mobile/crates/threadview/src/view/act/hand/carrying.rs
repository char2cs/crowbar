use std::time::Duration;

use gpui::{Context, Pixels, Point, Task, point, px};
use sheet::{Phase, Tick};
use sidebar::{Command, DropMode, EdgeScroll, RowId};
use ui::Motion;

use crate::look::thing::Thing;
use crate::view::View;
use crate::view::carry::aim::Aim;
use crate::view::carry::carried::Carried;
use crate::view::carry::door::Door;
use crate::view::carry::landing::Landing;

const BETWEEN: Pixels = px(4.0);
const DWELL: Duration = Duration::from_millis(640);
pub(crate) const LIFT: Point<Pixels> = point(px(34.0), px(40.0));

impl View {
    pub(crate) fn carry(
        &mut self,
        row: &str,
        (at, phase): (Point<Pixels>, Phase),
        cx: &mut Context<'_, Self>,
    ) {
        self.carried.iter_mut().for_each(|carried| carried.at = at);
        match phase {
            Phase::Began => self.lift(row, at, cx),
            Phase::Moved => self.aim(cx),
            Phase::Ended => {
                self.aim(cx);
                self.put_down(cx);
            },
            Phase::Cancelled => self.drop_carried(cx),
        }
        cx.notify();
    }

    pub(crate) fn drop_carried(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        self.carried = None;
        cx.notify();
    }

    pub(crate) fn aim(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let aim = self.aimed();
        let door = aim.as_ref().and_then(|aim| aim.door.clone());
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
        id: &str,
        at: Point<Pixels>,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(thing @ Thing::Row(..)) = Thing::named(id) else {
            return;
        };
        let row = self.row_of(&thing);
        let space = self.shelf.active().map(|space| space.id.clone());
        if let Some((space, row)) = space.zip(row) {
            self.landing = None;
            self.carried = Some(Carried::new(space, row, at));
            self.aim(cx);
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

    fn aimed(&mut self) -> Option<Aim> {
        let carried = self.carried.as_ref()?;
        let (at, subject) = (carried.at, carried.row.id.clone());
        let tree = self.active_tree()?;
        let page = self.standing_in();
        let below = at + point(px(0.0), BETWEEN);
        let sight = self.sights.under(at);
        let sight = sight.or_else(|| self.sights.under(below));
        match sight.map(|sight| (sight.thing, sight.bounds)) {
            Some((Thing::Back, _)) => Some(Aim::out_of(&tree.rows, &subject, page?)),
            Some((Thing::Row(_, row), bounds)) => {
                let ratio = (at.y - bounds.top()) / bounds.size.height;
                let heading = self
                    .is_heading(&row)
                    .then(|| Aim::into(&tree.rows, &subject, &row));
                heading.or_else(|| Some(Aim::over(&tree.rows, &subject, (&row, ratio))))
            },
            Some(_) => None,
            None => self.aimed_at_the_end(at, &subject),
        }
    }

    fn is_heading(
        &self,
        row: &RowId,
    ) -> bool {
        let spot = self.spot(self.stand.level);
        let page = spot.and_then(|spot| self.pages.get(&spot));
        page.is_some_and(|page| page.is_heading(row))
    }

    fn aimed_at_the_end(
        &mut self,
        at: Point<Pixels>,
        subject: &RowId,
    ) -> Option<Aim> {
        let spot = self.spot(self.stand.level)?;
        let list = self.scrolls.get(&spot)?.bounds();
        let end = self.sights.rows_end();
        let is_past = end.is_none_or(|end| at.y > end);
        if !list.contains(&at) || !is_past {
            return None;
        }
        let shown = self.pages.get(&spot)?;
        let rows = &shown.tree.rows;
        let page = self.standing_in();
        match (shown.last_row(), page) {
            (Some(last), _) if shown.is_heading(&last.id) => {
                Some(Aim::into(rows, subject, &last.id))
            },
            (Some(last), _) => Some(Aim::after(rows, subject, &last.id)),
            (None, Some(page)) => Some(Aim::into(rows, subject, page)),
            (None, None) => None,
        }
    }

    fn put_down(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(carried) = self.carried.take() else {
            return;
        };
        let to = self.landing_place(&carried);
        let (now, motion) = (self.clock.now(), Motion::of(cx));
        let flight = (carried.at - LIFT, to);
        self.landing = Some(Landing::new(carried.row.clone(), flight, now, motion));
        let Some(aim) = carried.aim else {
            return;
        };
        if let Some(refusal) = aim.refusal {
            Self::feel(Tick::Refusal, cx);
            return self.refuse(refusal.title.map(str::to_owned), refusal.reason, cx);
        }
        let Some(hint) = aim.hint else {
            return;
        };
        let command = Command::Drop {
            row: carried.row.id,
            target: hint.row,
            mode: hint.mode,
        };
        self.send(command, cx);
    }

    fn landing_place(
        &self,
        carried: &Carried,
    ) -> Point<Pixels> {
        let hint = carried.aim.as_ref().and_then(|aim| aim.hint.as_ref());
        let target = hint.map_or(&carried.row.id, |hint| &hint.row);
        let thing = Thing::Row(carried.space.clone(), target.clone());
        let Some(sight) = self.sights.of(&thing) else {
            return carried.at - LIFT;
        };
        match hint.map(|hint| hint.mode) {
            Some(DropMode::After) => sight.bounds.bottom_left(),
            _ => sight.bounds.origin,
        }
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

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

    #[gpui::test]
    fn a_folder_opens_under_a_row_that_rests_on_it(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        lift(&mut screen, "row home locks");
        let folder = screen.part_of("row home ideas", 0.5);
        screen.carry("row home locks", folder, Phase::Moved);
        screen.cx.executor().advance_clock(DWELL);
        screen.cx.run_until_parked();
        screen.follow_level();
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
        type Case = (&'static str, f32, usize);
        const CASES: [Case; 6] = [
            ("row home ideas", 0.5, 1),
            ("row home ideas", 0.6, 1),
            ("row home crowbar", 0.9, 2),
            ("row home ideas", 0.1, 2),
            ("row home locks", 0.5, 2),
            ("row home ideas", 0.5, 3),
        ];
        let mut screen = screen(cx);
        lift(&mut screen, "row home locks");
        assert_eq!(screen.ticks(), [], "lifting is felt by itself");
        for (row, ratio, felt) in CASES {
            let at = screen.part_of(row, ratio);
            screen.carry("row home locks", at, Phase::Moved);
            assert_eq!(screen.ticks(), vec![Tick::Selection; felt], "{row} {ratio}");
        }
        let at = screen.part_of("row home ideas", 0.5);
        screen.carry("row home locks", at, Phase::Ended);
        assert_eq!(screen.ticks(), [Tick::Selection; 3]);
    }

    #[gpui::test]
    fn a_carry_that_is_called_off_changes_nothing(cx: &mut TestAppContext) {
        let mut screen = screen(cx);
        let before = screen.elements();
        lift(&mut screen, "row home locks");
        let folder = screen.part_of("row home ideas", 0.5);
        screen.carry("row home locks", folder, Phase::Moved);
        screen.carry("row home locks", folder, Phase::Cancelled);
        screen.cx.executor().advance_clock(DWELL);
        screen.draw();
        assert_eq!(*screen.shell.sent.borrow(), []);
        assert_eq!(screen.elements(), before);
        assert_eq!(screen.told.borrow().len(), screen.ticks().len());
    }
}
