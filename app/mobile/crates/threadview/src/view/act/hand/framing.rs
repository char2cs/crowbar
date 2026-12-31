use sheet::Frame;
use sidebar::{DropMode, RowId};

use crate::look::sight::frame_of;
use crate::look::thing::Thing;
use crate::page::Page;
use crate::page::line::Line;
use crate::view::View;
use crate::view::act::hand::aiming::spread_at_rest;
use crate::view::carry::carried::Carried;
use crate::view::carry::door::Door;
use crate::view::carry::parting::Parting;
use crate::view::carry::room::Room;
use crate::view::carry::slot::Slot;
use crate::view::carry::spread::{Spread, held};
use crate::view::draw::rowset::rows::{BAR, SIDE, STEP};
use crate::view::spot::Spot;

const INTO_A_ROW: f32 = 0.5;
const INTO_THE_WAY_OUT: f32 = 0.3;
const MARGINS: f32 = 2.0;

impl View {
    pub(crate) fn frame_ahead(
        &self,
        carried: &Carried,
    ) -> Option<Frame> {
        let aim = carried.aim.as_ref()?;
        if aim.door == Some(Door::Back) {
            let way_out = self.sights.of(&Thing::Back)?;
            return Some(shrunk(frame_of(way_out.bounds), INTO_THE_WAY_OUT));
        }
        let hint = aim.hint.as_ref()?;
        let (spot, page) = self.shown()?;
        let nests = hint.mode == DropMode::Into && !page.is_heading(&hint.row);
        if nests && self.standing_in() != Some(&hint.row) {
            let spread = spread_at_rest((&spot, &page), &carried.parting);
            let line = held(&page, &hint.row).start;
            let folder = self.frame_in((&spot, &page), &spread, Slot::Line(line))?;
            return Some(shrunk(folder, INTO_A_ROW));
        }
        self.frame_of_gap((&spot, &page), &carried.parting, aim.gap.as_ref()?)
    }

    pub(crate) fn frame_home(
        &self,
        parting: &Parting,
    ) -> Option<Frame> {
        let (spot, page) = self.shown()?;
        self.frame_of_gap((&spot, &page), parting, &Room::Home)
    }

    fn frame_of_gap(
        &self,
        (spot, page): (&Spot, &Page),
        parting: &Parting,
        room: &Room,
    ) -> Option<Frame> {
        let open = [(room, 1.0)];
        let spread = Spread::of((page, &spot.place), parting, open);
        let frame = self.frame_in((spot, page), &spread, Slot::Gap)?;
        let anchor = match room {
            Room::Home => Some(&parting.row),
            Room::Before(row) | Room::After(row) => Some(row),
            Room::Into(_) => None,
        };
        let indent = anchor.map_or(0, |row| indent_of(page, row));
        let deeper = STEP * f32::from(indent) * page.scale();
        Some(Frame {
            x: frame.x + deeper,
            width: frame.width - deeper,
            height: without_margins(parting.head, page.scale()),
            ..frame
        })
    }

    fn frame_in(
        &self,
        (spot, page): (&Spot, &Page),
        spread: &Spread,
        wanted: Slot,
    ) -> Option<Frame> {
        let list = self.scrolls.get(spot)?;
        let mut top = 0.0;
        let (slot, height) = (0..spread.count()).find_map(|at| {
            let (slot, height) = spread.slot(at)?;
            let found = (slot == wanted).then_some((top, height));
            top += height;
            found
        })?;
        let (scale, bounds) = (page.scale(), list.bounds());
        let indent = match wanted {
            Slot::Line(line) => page.lines.get(line).map_or(0, Line::indent),
            Slot::Gap => 0,
        };
        let side = STEP.mul_add(f32::from(indent), SIDE) * scale;
        Some(Frame {
            x: f32::from(bounds.left()) + side,
            y: f32::from(bounds.top() + list.offset().y) + BAR.mul_add(scale, slot),
            width: SIDE.mul_add(-scale, f32::from(bounds.size.width) - side),
            height: without_margins(height, scale),
        })
    }
}

fn indent_of(
    page: &Page,
    row: &RowId,
) -> u8 {
    let line = page.lines.get(held(page, row).start);
    line.map_or(0, Line::indent)
}

fn without_margins(
    height: f32,
    scale: f32,
) -> f32 {
    BAR.mul_add(-MARGINS * scale, height)
}

fn shrunk(
    frame: Frame,
    share: f32,
) -> Frame {
    let (width, height) = (frame.width * share, frame.height * share);
    Frame {
        x: (frame.width - width).mul_add(0.5, frame.x),
        y: (frame.height - height).mul_add(0.5, frame.y),
        width,
        height,
    }
}

#[cfg(test)]
mod tests {
    use gpui::{TestAppContext, point, px};
    use sheet::{DropOperation, Frame, Phase, Request};

    use super::*;
    use crate::test_support::screen::Screen;

    fn framed(
        screen: &mut Screen<'_>,
        (id, share): (&str, f32),
        phase: Phase,
    ) -> (DropOperation, Option<Frame>) {
        let at = screen.part_of(id, share);
        let reply = screen.carry("row home locks", at, phase);
        let Some(Request::Drop { operation, frame }) = reply else {
            panic!("an answer: {reply:?}");
        };
        (operation, frame)
    }

    fn same(
        frame: Option<Frame>,
        wanted: Frame,
    ) {
        let frame = frame.expect("a frame");
        let off = [
            frame.x - wanted.x,
            frame.y - wanted.y,
            frame.width - wanted.width,
            frame.height - wanted.height,
        ];
        assert!(
            off.iter().all(|off| off.abs() < 0.5),
            "{frame:?} {wanted:?}"
        );
    }

    #[gpui::test]
    fn the_picture_flies_into_the_gap_and_back_to_where_the_row_stood(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let start = screen.element("row home locks").frame;
        let second = screen.element("row home ideas").frame;
        screen.carry("row home locks", start.center(), Phase::Began);
        let (operation, frame) = framed(&mut screen, ("row home ideas", 0.05), Phase::Moved);
        assert_eq!(operation, DropOperation::Move);
        let gap = Frame {
            height: f32::from(start.size.height),
            ..frame_of(second)
        };
        same(frame, gap);
        let (operation, frame) = framed(&mut screen, ("row home ideas", 0.05), Phase::Cancelled);
        assert_eq!(operation, DropOperation::Cancel);
        same(frame, frame_of(start));
    }

    #[gpui::test]
    fn into_a_folder_the_picture_shrinks_onto_it(cx: &mut TestAppContext) {
        let mut screen = Screen::at_home(cx);
        let folder = screen.element("row home ideas").frame;
        screen.carry("row home locks", folder.center(), Phase::Began);
        let at = folder.center() + point(px(1.0), px(0.0));
        let reply = screen.carry("row home locks", at, Phase::Moved);
        let Some(Request::Drop { frame, .. }) = reply else {
            panic!("an answer: {reply:?}");
        };
        same(frame, shrunk(frame_of(folder), INTO_A_ROW));
    }
}
