use std::rc::Rc;

use gpui::{ScrollHandle, px};
use sidebar::RowId;

use crate::look::thing::Thing;
use crate::page::Page;
use crate::page::line::Line;
use crate::view::View;
use crate::view::carry::aim::Aim;
use crate::view::carry::parting::Parting;
use crate::view::carry::room::Room;
use crate::view::carry::slot::Slot;
use crate::view::carry::spread::{Spread, has_room, held, is_old_place};
use crate::view::draw::rowset::rows::BAR;
use crate::view::draw::rowset::tall::SIDE;
use crate::view::spot::Spot;

impl View {
    pub(crate) fn aimed(&self) -> Option<Aim> {
        let carried = self.carried.as_ref()?;
        let (at, subject) = (carried.at, &carried.row.id);
        let sight = self.sights.under(at).map(|sight| sight.thing);
        if sight == Some(Thing::Back) {
            let rows = &self.shown()?.1.tree.rows;
            return Some(Aim::out_of(rows, subject, self.standing_in()?));
        }
        let (_, list) = self.listed_here()?;
        let card = list.bounds().bottom() - px(self.room_of_the_card());
        if !list.bounds().contains(&at) || at.y >= card {
            return None;
        }
        let Some((spot, page)) = self.shown() else {
            return carried.aim.clone();
        };
        let spread = spread_at_rest((&spot, &page), &carried.parting);
        let y = f32::from(at.y - list.bounds().top() - list.offset().y);
        let aim = match spread.under(BAR.mul_add(page.scale(), y)) {
            Some((Slot::Gap | Slot::Coming(_), ..)) => None,
            Some((Slot::Line(line), top, height)) => {
                self.aim_at_line((&page, line), (y - top, height))
            },
            None => self.aim_at_the_end((&page, &spread), subject),
        };
        aim.filter(|aim| !is_back((&spot, &page), subject, aim))
    }

    pub(crate) fn heights_of(
        &self,
        row: &RowId,
    ) -> (f32, f32) {
        let Some((_, page)) = self.shown() else {
            return (0.0, 0.0);
        };
        let lines = held(&page, row);
        let head = page.heights.get(lines.start).copied().unwrap_or_default();
        let all = page.heights.iter().take(lines.end).skip(lines.start).sum();
        (all, head)
    }

    pub(crate) fn has_room_for(
        &self,
        parting: &Parting,
        room: &Room,
    ) -> bool {
        let shown = self.shown();
        shown.is_some_and(|(spot, page)| has_room((&page, &spot.place), &parting.row, room))
    }

    pub(crate) fn shown(&self) -> Option<(Spot, Rc<Page>)> {
        let spot = self.spot(self.stand.level)?;
        let page = Rc::clone(self.pages.get(&spot)?);
        Some((spot, page))
    }

    #[must_use]
    pub fn list_in_front(&self) -> Option<ScrollHandle> {
        if self.finder.is_open() {
            return Some(self.finder.scroll.clone());
        }
        Some(self.listed_here()?.1)
    }

    pub(crate) fn listed_here(&self) -> Option<(Spot, ScrollHandle)> {
        let spot = self.spot(self.stand.level)?;
        let list = self.scrolls.get(&spot)?.clone();
        Some((spot, list))
    }

    fn aim_at_line(
        &self,
        (page, line): (&Page, usize),
        (under, height): (f32, f32),
    ) -> Option<Aim> {
        let subject = &self.carried.as_ref()?.row.id;
        let line = page.lines.get(line)?;
        let rows = &page.tree.rows;
        let Some(row) = page.row_of(line) else {
            let holder = self.holder_of(page, line)?;
            return Some(Aim::into(rows, subject, holder));
        };
        if page.is_heading(&row.id) {
            return Some(Aim::into(rows, subject, &row.id));
        }
        let scale = page.scale();
        let top = match line {
            Line::Heading { .. } => SIDE,
            _ => BAR,
        };
        let shell = BAR.mul_add(-scale, height - top * scale);
        let ratio = top.mul_add(-scale, under) / shell;
        Some(Aim::over(rows, subject, (&row.id, ratio)))
    }

    fn holder_of<'a>(
        &'a self,
        page: &'a Page,
        line: &Line,
    ) -> Option<&'a RowId> {
        match line {
            Line::Title { .. } => self.standing_in(),
            Line::Note(_) => {
                let at = page.lines.iter().position(|one| one == line)?;
                let mut above = page.lines.iter().take(at).rev();
                let heading = above.find_map(|one| page.row_of(one));
                let heading = heading.filter(|row| page.is_heading(&row.id));
                heading.map(|row| &row.id).or_else(|| self.standing_in())
            },
            _ => None,
        }
    }

    fn aim_at_the_end(
        &self,
        (page, spread): (&Page, &Spread),
        subject: &RowId,
    ) -> Option<Aim> {
        let rows = &page.tree.rows;
        let mut shown = (0..spread.count()).filter_map(|at| match spread.slot(at)?.0 {
            Slot::Line(line) => page.row_of(page.lines.get(line)?),
            Slot::Gap | Slot::Coming(_) => None,
        });
        let top = shown.clone().map(|row| row.depth).min();
        let last = shown.rfind(|row| Some(row.depth) == top);
        match (last, self.standing_in()) {
            (Some(last), _) if page.is_heading(&last.id) => {
                Some(Aim::into(rows, subject, &last.id))
            },
            (Some(last), _) => Some(Aim::after(rows, subject, &last.id)),
            (None, Some(inside)) => Some(Aim::into(rows, subject, inside)),
            (None, None) => None,
        }
    }
}

pub(crate) fn spread_at_rest(
    (spot, page): (&Spot, &Page),
    parting: &Parting,
) -> Spread {
    Spread::of((page, &spot.place), parting, [(&Room::Home, 1.0)])
}

fn is_back(
    (spot, page): (&Spot, &Page),
    subject: &RowId,
    aim: &Aim,
) -> bool {
    let room = aim.gap.as_ref();
    room.is_some_and(|room| is_old_place((page, &spot.place), subject, room))
}

#[cfg(test)]
mod tests {
    use gpui::{
        Bounds, Modifiers, Pixels, Point, ScrollDelta, ScrollEvent, ScrollSource, TestAppContext,
        TouchPhase, point, px,
    };
    use sheet::{Answer, Phase};
    use sidebar::{Command, DropMode, RowId};

    use crate::test_support::rows::thread;
    use crate::test_support::screen::{SETTLE, Screen};
    use crate::test_support::shell::{Shell, project};
    use crate::view::View;
    use crate::view::act::hand::carrying::DWELL;
    use crate::view::carry::room::Room;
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
    fn between_two_rows_is_a_place_too(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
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
    fn letting_go_on_the_title_of_the_folder_that_opened_puts_the_row_in_it(
        cx: &mut TestAppContext
    ) {
        let mut screen = Screen::at_home(cx);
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

    fn threads(
        cx: &mut TestAppContext,
        count: usize,
    ) -> Screen<'_> {
        let rows = (0..count).map(|at| thread(&format!("t{at}"), 0, "Sync"));
        let shell = Shell::new(vec![(project("here", "home"), rows.collect())]);
        Screen::open(cx, shell)
    }

    fn frame(
        screen: &mut Screen<'_>,
        row: usize,
    ) -> Bounds<Pixels> {
        screen.element(&format!("row home t{row}")).frame
    }

    fn move_to(
        screen: &mut Screen<'_>,
        row: &str,
        at: Point<Pixels>,
    ) -> Option<Room> {
        screen.carry(row, at, Phase::Moved);
        screen.draw();
        let gap = |view: &View, _: &gpui::App| view.carried.as_ref()?.gap();
        screen.view.read_with(screen.cx, gap)
    }

    fn sweep(
        screen: &mut Screen<'_>,
        heights: impl Iterator<Item = f32>,
    ) -> Vec<Option<Room>> {
        let aims = heights.map(|y| move_to(screen, "row home t2", point(px(200.0), px(y))));
        let mut aims: Vec<_> = aims.collect();
        aims.dedup();
        aims
    }

    #[gpui::test]
    fn slowly_down_and_up_the_aims_are_the_same_and_never_come_back(cx: &mut TestAppContext) {
        let mut screen = threads(cx, 5);
        let (top, end) = (frame(&mut screen, 0).top(), frame(&mut screen, 4).bottom());
        lift(&mut screen, "row home t2");
        let steps = (0_u16..).map(|at| f32::from(at).mul_add(3.0, f32::from(top)));
        let heights: Vec<f32> = steps.take_while(|y| *y < f32::from(end)).collect();
        let down = sweep(&mut screen, heights.iter().copied());
        let mut up = sweep(&mut screen, heights.iter().rev().copied());
        up.reverse();
        assert_eq!(down, up);
        let row = |id: &str| RowId::from(id);
        let wanted = [
            Some(Room::Before(row("t0"))),
            Some(Room::Into(row("t0"))),
            Some(Room::Before(row("t1"))),
            Some(Room::Into(row("t1"))),
            None,
            Some(Room::Into(row("t3"))),
            Some(Room::Before(row("t4"))),
            Some(Room::Into(row("t4"))),
            Some(Room::After(row("t4"))),
        ];
        assert_eq!(down, wanted);
    }

    #[gpui::test]
    fn into_a_row_the_list_stands_as_at_rest(cx: &mut TestAppContext) {
        let mut screen = threads(cx, 5);
        let rest = [0, 1, 3, 4].map(|row| (row, frame(&mut screen, row)));
        lift(&mut screen, "row home t2");
        for (row, at_rest) in rest {
            let between = point(px(200.0), at_rest.top() + px(2.0));
            move_to(&mut screen, "row home t2", between);
            screen.wait(SETTLE);
            let aim = move_to(&mut screen, "row home t2", at_rest.center());
            screen.wait(SETTLE);
            assert_eq!(
                aim,
                Some(Room::Into(RowId::from(format!("t{row}").as_str())))
            );
            let now = rest.map(|(other, _)| (other, frame(&mut screen, other)));
            assert_eq!(now, rest, "into {row}");
        }
    }

    #[gpui::test]
    fn the_old_place_gives_back_from_every_side(cx: &mut TestAppContext) {
        let mut screen = threads(cx, 5);
        let old = frame(&mut screen, 2);
        let above = frame(&mut screen, 1).bottom() - px(4.0);
        let below = frame(&mut screen, 3).top() + px(4.0);
        lift(&mut screen, "row home t2");
        for y in [
            above,
            old.top() + px(4.0),
            old.center().y,
            old.bottom() - px(4.0),
            below,
        ] {
            let aim = move_to(&mut screen, "row home t2", point(px(200.0), y));
            assert_eq!(aim, None, "{y:?}");
        }
        let at = old.center();
        screen.carry("row home t2", at, Phase::Ended);
        screen.answer(&Answer::Landed);
        assert_eq!(*screen.shell.sent.borrow(), []);
    }

    #[gpui::test]
    fn a_scrolled_list_is_aimed_at_where_it_stands_and_while_it_scrolls(cx: &mut TestAppContext) {
        let mut screen = threads(cx, 40);
        let at = point(px(200.0), px(400.0));
        screen.cx.simulate_event(ScrollEvent {
            position: at,
            delta: ScrollDelta::Pixels(point(px(0.0), px(-540.0))),
            modifiers: Modifiers::default(),
            touch_phase: TouchPhase::Moved,
            source: ScrollSource::Touch,
        });
        screen.draw();
        lift(&mut screen, "row home t14");
        let target = frame(&mut screen, 18);
        let aim = move_to(&mut screen, "row home t14", target.center());
        assert_eq!(aim, Some(Room::Into(RowId::from("t18"))));
        let edge = point(px(200.0), px(770.0));
        let first = move_to(&mut screen, "row home t14", edge);
        for _ in 0..5 {
            screen.draw();
        }
        let later = move_to(&mut screen, "row home t14", edge + point(px(1.0), px(0.0)));
        assert_ne!(first, later, "the list went on under the finger");
    }
}
