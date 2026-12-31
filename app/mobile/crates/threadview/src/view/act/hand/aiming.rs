use std::rc::Rc;

use gpui::ScrollHandle;
use sidebar::RowId;

use crate::look::thing::Thing;
use crate::page::Page;
use crate::page::line::Line;
use crate::view::View;
use crate::view::carry::aim::Aim;
use crate::view::carry::carried::Carried;
use crate::view::carry::parting::Parting;
use crate::view::carry::room::Room;
use crate::view::carry::slot::Slot;
use crate::view::carry::spread::{Spread, has_room, held};
use crate::view::draw::rowset::rows::{BAR, SIDE};
use crate::view::spot::Spot;

impl View {
    pub(crate) fn aimed(&self) -> Option<Aim> {
        let carried = self.carried.as_ref()?;
        let (at, subject) = (carried.at, &carried.row.id);
        let sight = self.sights.under(at);
        if sight.is_some_and(|sight| sight.thing == Thing::Back) {
            let rows = &self.shown()?.1.tree.rows;
            return Some(Aim::out_of(rows, subject, self.standing_in()?));
        }
        let (_, list) = self.listed_here()?;
        if !list.bounds().contains(&at) {
            return None;
        }
        let Some((spot, page)) = self.shown() else {
            return carried.aim.clone();
        };
        let spread = spread_at_rest((&spot, &page), &carried.parting);
        let y = f32::from(at.y - list.bounds().top() - list.offset().y);
        match spread.under(BAR.mul_add(page.scale(), y)) {
            Some((Slot::Gap, ..)) => self.aim_in_gap(&page, carried),
            Some((Slot::Line(line), top, height)) => {
                self.aim_at_line((&page, line), (y - top, height))
            },
            None => self.aim_at_the_end((&page, &spread), subject),
        }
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

    pub(crate) fn is_over_its_own_place(
        &self,
        carried: &Carried,
    ) -> bool {
        let is_open_there = carried.parting.wanted() == Some(&Room::Home);
        let slot = self.slot_under(carried);
        is_open_there && matches!(slot, Some((Slot::Gap, ..)))
    }

    fn slot_under(
        &self,
        carried: &Carried,
    ) -> Option<(Slot, f32, f32)> {
        let (spot, page) = self.shown()?;
        let (_, list) = self.listed_here()?;
        if !list.bounds().contains(&carried.at) {
            return None;
        }
        let spread = spread_at_rest((&spot, &page), &carried.parting);
        spread.under((carried.at.y - list.bounds().top() - list.offset().y).into())
    }

    pub(crate) fn shown(&self) -> Option<(Spot, Rc<Page>)> {
        let spot = self.spot(self.stand.level)?;
        let page = Rc::clone(self.pages.get(&spot)?);
        Some((spot, page))
    }

    pub(crate) fn listed_here(&self) -> Option<(Spot, ScrollHandle)> {
        let spot = self.spot(self.stand.level)?;
        let list = self.scrolls.get(&spot)?.clone();
        Some((spot, list))
    }

    fn aim_in_gap(
        &self,
        page: &Page,
        carried: &Carried,
    ) -> Option<Aim> {
        let room = carried.parting.wanted()?;
        if room != &Room::Above {
            return Aim::in_room(&page.tree.rows, &carried.row.id, room);
        }
        let rows = held(page, &carried.row.id);
        let is_shown = |at: &usize| !rows.contains(at);
        let first = (0..page.lines.len()).filter(is_shown);
        let mut first =
            first.filter(|at| page.lines.get(*at).is_some_and(|line| line.row().is_some()));
        let line = first.next()?;
        let height = page.heights.get(line).copied()?;
        self.aim_at_line((page, line), (0.0, height))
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
            Slot::Gap => None,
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
    let open = parting.wanted().map(|room| (room, 1.0));
    Spread::of((page, &spot.place), parting, open)
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, point, px};
    use sheet::Phase;
    use sidebar::{Command, DropMode, RowId};

    use crate::test_support::screen::Screen;

    const DWELL: Duration = Duration::from_millis(640);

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
}
