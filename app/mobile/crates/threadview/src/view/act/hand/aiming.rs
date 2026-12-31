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
        let spread = self.spread_at_rest((&spot, &page), &carried.parting);
        let y = f32::from(at.y - list.bounds().top() - list.offset().y);
        match spread.under(BAR.mul_add(page.scale(), y)) {
            Some((Slot::Gap, ..)) => {
                let room = carried.parting.wanted()?;
                Aim::in_room(&page.tree.rows, subject, room)
            },
            Some((Slot::Line(line), top, height)) => {
                self.aim_at_line((&page, line), subject, (y - top, height))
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
        let spot_and_list = self.shown().zip(self.listed_here());
        is_open_there
            && spot_and_list.is_some_and(|((spot, page), (_, list))| {
                if !list.bounds().contains(&carried.at) {
                    return false;
                }
                let spread = self.spread_at_rest((&spot, &page), &carried.parting);
                let y = (carried.at.y - list.bounds().top() - list.offset().y).into();
                matches!(spread.under(y), Some((Slot::Gap, ..)))
            })
    }

    pub(crate) fn spread_at_rest(
        &self,
        (spot, page): (&Spot, &Page),
        parting: &Parting,
    ) -> Spread {
        let open = parting.wanted().map(|room| (room, 1.0));
        Spread::of((page, &spot.place), (&parting.row, parting.height), open)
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

    fn aim_at_line(
        &self,
        (page, line): (&Page, usize),
        subject: &RowId,
        (under, height): (f32, f32),
    ) -> Option<Aim> {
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
        let top = if matches!(line, Line::Heading { .. }) {
            SIDE
        } else {
            BAR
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
                let above = page.lines.iter().take(at).rev();
                let heading = above.filter_map(|one| page.row_of(one)).next();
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
        let shown = (0..spread.count()).filter_map(|at| match spread.slot(at)?.0 {
            Slot::Line(line) => page.row_of(page.lines.get(line)?),
            Slot::Gap => None,
        });
        let top = shown.clone().map(|row| row.depth).min();
        let last = shown.filter(|row| Some(row.depth) == top).last();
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
