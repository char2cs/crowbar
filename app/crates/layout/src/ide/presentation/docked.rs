use crate::ide::presentation::{Presentation, docked_mode, lifted};
use crate::tree::edge::Edge;
use crate::tree::geometry::rect::Rect;
use crate::tree::split_node_place::divide;

impl Presentation {
    pub(crate) fn docked(
        area: Rect,
        edge: Edge,
        chat_share: f32,
    ) -> Self {
        let parts = divide(area, edge.axis(), first_share(edge, chat_share));
        let (chat, card) = chat_then_card(edge, (parts.first, parts.second));
        let card = lifted(card, Some(edge.opposite()));
        Self::split(docked_mode(edge), chat, parts.sash, card)
    }
}

fn first_share(
    edge: Edge,
    chat_share: f32,
) -> f32 {
    if edge.new_pane_first() {
        return 1.0 - chat_share;
    }
    chat_share
}

fn chat_then_card(
    edge: Edge,
    (first, second): (Rect, Rect),
) -> (Rect, Rect) {
    if edge.new_pane_first() {
        return (second, first);
    }
    (first, second)
}

#[cfg(test)]
mod tests {
    use super::*;

    const AREA: Rect = Rect {
        x: 0.0,
        y: 0.0,
        width: 1006.0,
        height: 806.0,
    };

    #[test]
    fn a_docked_chat_keeps_its_share_on_the_side_away_from_the_card() {
        let cases = [
            (Edge::Left, (756.0, 0.0), (250.0, 806.0)),
            (Edge::Right, (0.0, 0.0), (250.0, 806.0)),
            (Edge::Top, (0.0, 606.0), (1006.0, 200.0)),
            (Edge::Bottom, (0.0, 0.0), (1006.0, 200.0)),
        ];
        for (edge, origin, size) in cases {
            let docked = Presentation::docked(AREA, edge, 0.25);
            assert_eq!(docked.chat, Some(at(origin, size)), "{edge:?}");
        }
    }

    fn at(
        (x, y): (f32, f32),
        (width, height): (f32, f32),
    ) -> Rect {
        Rect {
            x,
            y,
            width,
            height,
        }
    }
}
