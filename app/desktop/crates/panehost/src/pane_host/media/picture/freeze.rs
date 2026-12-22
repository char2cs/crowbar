use std::sync::Arc;

use webview::Snapshot;

use crate::pane_host::media::picture::page_notice::PageNotice;
use crate::pane_host::media::picture::ticket::Ticket;

pub(crate) type Picture = (Ticket, Arc<Snapshot>);

#[derive(Debug, Clone, Default, PartialEq, Eq)]
pub(crate) enum Freeze {
    #[default]
    Live,
    Capturing(Ticket),
    Painting(Picture),
    Frozen(Option<Picture>),
    Thawing(Ticket, Picture),
}

impl Freeze {
    pub(crate) fn covers(&self) -> bool {
        matches!(self, Self::Frozen(_))
    }

    pub(crate) fn picture(&self) -> Option<&Picture> {
        match self {
            Self::Painting(picture) | Self::Frozen(Some(picture)) | Self::Thawing(_, picture) => {
                Some(picture)
            },
            Self::Live | Self::Capturing(_) | Self::Frozen(None) => None,
        }
    }

    pub(crate) fn heard(
        &self,
        notice: PageNotice,
    ) -> Option<Self> {
        match (self, notice) {
            (Self::Capturing(asked), PageNotice::Captured { ticket, shot, .. })
                if *asked == ticket =>
            {
                let picture = |shot| Self::Painting((ticket, Arc::new(shot)));
                Some(shot.map_or(Self::Frozen(None), picture))
            },
            (Self::Thawing(asked, _), PageNotice::Revealed { ticket, .. }) if *asked == ticket => {
                Some(Self::Live)
            },
            _ => None,
        }
    }

    pub(crate) fn painted(
        &self,
        ticket: Ticket,
    ) -> Option<Self> {
        match self {
            Self::Painting(picture) if picture.0 == ticket => {
                Some(Self::Frozen(Some(picture.clone())))
            },
            _ => None,
        }
    }
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use super::*;

    fn shot() -> Snapshot {
        Snapshot::new((1, 1), vec![1, 2, 3, 255]).unwrap()
    }

    fn picture(ticket: u64) -> Picture {
        (Ticket(ticket), Arc::new(shot()))
    }

    fn captured(
        ticket: u64,
        shot: Option<Snapshot>,
    ) -> PageNotice {
        let pane = PaneId::new("p").unwrap();
        let ticket = Ticket(ticket);
        PageNotice::Captured { pane, ticket, shot }
    }

    fn revealed(ticket: u64) -> PageNotice {
        let pane = PaneId::new("p").unwrap();
        let ticket = Ticket(ticket);
        PageNotice::Revealed { pane, ticket }
    }

    fn waiting(ticket: u64) -> Freeze {
        Freeze::Capturing(Ticket(ticket))
    }

    #[test]
    fn a_pane_moves_on_only_for_the_answer_it_waits_for() {
        let thawing = Freeze::Thawing(Ticket(3), picture(1));
        let cases = [
            (
                "drawn",
                waiting(1),
                captured(1, Some(shot())),
                Some(Freeze::Painting(picture(1))),
            ),
            (
                "not drawn",
                waiting(1),
                captured(1, None),
                Some(Freeze::Frozen(None)),
            ),
            (
                "an earlier picture is late",
                waiting(2),
                captured(1, Some(shot())),
                None,
            ),
            (
                "nobody waits",
                Freeze::Live,
                captured(1, Some(shot())),
                None,
            ),
            ("the page is back", thawing, revealed(3), Some(Freeze::Live)),
            (
                "frozen again",
                Freeze::Frozen(Some(picture(1))),
                revealed(3),
                None,
            ),
        ];
        for (what, from, notice, to) in cases {
            assert_eq!(from.heard(notice), to, "{what}");
        }
    }

    #[test]
    fn the_live_page_is_covered_only_once_its_own_picture_is_on_screen() {
        let painting = Freeze::Painting(picture(4));
        let frozen = Freeze::Frozen(Some(picture(4)));
        assert_eq!(painting.painted(Ticket(4)), Some(frozen.clone()));
        assert_eq!(painting.painted(Ticket(5)), None, "another picture");
        assert!(Freeze::Frozen(None).covers() && frozen.covers());
        assert!(!painting.covers(), "still painting");
    }
}
