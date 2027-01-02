use protocol::{PaneFrame, PaneId};

use crate::pane_host::slot::HostEvent;

pub(crate) fn wish_events(
    pane: PaneId,
    frame: PaneFrame,
) -> Vec<HostEvent> {
    match frame {
        PaneFrame::SheetShow { id, wish } => vec![HostEvent::WishMade { pane, id, wish }],
        PaneFrame::SheetChange { id, wish } => vec![HostEvent::WishChanged { pane, id, wish }],
        PaneFrame::SheetClose { id } => vec![HostEvent::WishDropped { pane, id }],
        _ => Vec::new(),
    }
}

#[cfg(test)]
mod tests {
    use protocol::{PlacesWish, RequestId, Wish};

    use super::*;
    use crate::test_support::*;

    #[test]
    fn a_page_s_wish_its_change_and_its_end_become_their_events() {
        let pane = PaneId::new("p1").unwrap();
        let id = RequestId::new(3);
        let wish = Wish::Places(PlacesWish {
            title: "Where it runs".to_owned(),
            places: Vec::new(),
            chosen: None,
            note: None,
        });
        let made = HostEvent::WishMade {
            pane: pane.clone(),
            id,
            wish: wish.clone(),
        };
        let changed = HostEvent::WishChanged {
            pane: pane.clone(),
            id,
            wish: wish.clone(),
        };
        let show = PaneFrame::SheetShow {
            id,
            wish: wish.clone(),
        };
        let cases = [
            (show, vec![made]),
            (PaneFrame::SheetChange { id, wish }, vec![changed]),
            (
                PaneFrame::SheetClose { id },
                vec![HostEvent::WishDropped { pane, id }],
            ),
        ];
        let mut f = fixture();
        f.sync(&[instance("p1", "core.chat")], &["p1"], Some("p1"));
        for (frame, expected) in cases {
            let text = protocol::encode(&frame).unwrap();
            assert_eq!(f.post("p1", &text), expected, "{frame:?}");
        }
        let other = PaneId::new("p1").unwrap();
        assert_eq!(wish_events(other, PaneFrame::DocumentSave), []);
    }
}
