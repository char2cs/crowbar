use crate::ide::presentation::{Presentation, docked_mode, lifted};
use crate::tree::edge::Edge;
use crate::tree::geometry::rect::Rect;
use crate::tree::split_node::SASH_THICKNESS;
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
        Self::split(docked_mode(edge), centred(chat, edge), parts.sash, card)
    }
}

// The sash reads as part of the chat's glass, so a chat beside its card
// leaves the same gap on its far side and its page centres between the two.
fn centred(
    chat: Rect,
    edge: Edge,
) -> Rect {
    let width = (chat.width - SASH_THICKNESS).max(0.0);
    match edge {
        Edge::Right => Rect {
            x: chat.x + chat.width - width,
            width,
            ..chat
        },
        Edge::Left => Rect { width, ..chat },
        Edge::Top | Edge::Bottom => chat,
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
            (Edge::Left, (756.0, 0.0), (244.0, 806.0)),
            (Edge::Right, (6.0, 0.0), (244.0, 806.0)),
            (Edge::Top, (0.0, 606.0), (1006.0, 200.0)),
            (Edge::Bottom, (0.0, 0.0), (1006.0, 200.0)),
        ];
        for (edge, origin, size) in cases {
            let docked = Presentation::docked(AREA, edge, 0.25);
            assert_eq!(docked.chat, Some(at(origin, size)), "{edge:?}");
        }
    }

    #[test]
    fn a_chat_beside_its_card_is_centred_in_the_room_the_card_leaves_it() {
        for edge in [Edge::Left, Edge::Right] {
            let docked = Presentation::docked(AREA, edge, 0.5);
            let (chat, card) = (docked.chat.unwrap(), docked.card.unwrap());
            let (chat_end, card_end) = (chat.x + chat.width, card.x + card.width);
            let (near, far) = match edge {
                Edge::Right => (card.x - chat_end, chat.x - AREA.x),
                _ => (chat.x - card_end, AREA.x + AREA.width - chat_end),
            };
            assert!(near > 0.0, "{edge:?}: the sash between chat and card");
            assert_eq!(near, far, "{edge:?}: {chat:?} beside {card:?}");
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
