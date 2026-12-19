use layout::IdeSwipe;
use protocol::PaneId;

pub(crate) struct LiveSwipe {
    pub(crate) group: PaneId,
    pub(crate) swipe: IdeSwipe,
}
