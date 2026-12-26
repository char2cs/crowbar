use crate::ide::presentation::{IDE_INSET, Presentation};
use crate::ide::swipe::track::stop::ide_stop::IdeStop;
use crate::layout::tree::axis::Axis;
use crate::layout::tree::edge::Edge;
use crate::layout::tree::geometry::rect::Rect;

const SIDEWAYS_RUN: f32 = 240.0;

pub(crate) fn run_of(
    segment: (IdeStop, IdeStop, Edge),
    axis: Axis,
    docking: (Rect, f32),
) -> f32 {
    use IdeStop::{Dock, Full};
    let ((lower, upper, edge), (area, chat_share)) = (segment, docking);
    let len = along(area, edge.axis());
    let card = Presentation::docked(area, edge, chat_share).card;
    let size = card.map_or(0.0, |card| along(card, edge.axis()));
    match (lower, upper) {
        (Dock(_), Full) | (Full, Dock(_)) if edge.axis() != axis => SIDEWAYS_RUN,
        (Dock(_), Full) | (Full, Dock(_)) => len - 2.0 * IDE_INSET - size,
        (Dock(_), _) | (_, Dock(_)) => size + IDE_INSET,
        _ => len,
    }
}

fn along(
    rect: Rect,
    axis: Axis,
) -> f32 {
    match axis {
        Axis::Horizontal => rect.width,
        Axis::Vertical => rect.height,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    const AREA: Rect = Rect {
        x: 0.0,
        y: 0.0,
        width: 1206.0,
        height: 806.0,
    };

    #[test]
    fn a_run_is_how_far_the_moving_edge_of_the_card_goes() {
        use IdeStop::{Closed, Dock, Full};
        let (left, top) = (Edge::Left, Edge::Top);
        let cases = [
            ((Closed(left), Full, left), Axis::Horizontal, 1206.0),
            ((Closed(left), Dock(left), left), Axis::Horizontal, 600.0),
            ((Dock(left), Full, left), Axis::Horizontal, 598.0),
            ((Full, Dock(top), top), Axis::Vertical, 398.0),
            ((Dock(left), Full, left), Axis::Vertical, 240.0),
        ];
        for (segment, axis, run) in cases {
            let seen = run_of(segment, axis, (AREA, 0.5));
            assert!((seen - run).abs() < 1e-3, "{segment:?} {axis:?}: {seen}");
        }
    }
}
