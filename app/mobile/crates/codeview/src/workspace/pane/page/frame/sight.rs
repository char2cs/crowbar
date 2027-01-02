use protocol::PaneId;
use stageview::WebPlace;

use crate::workspace::Workspace;
use crate::workspace::pane::page::pages::Pages;

impl Workspace {
    #[must_use]
    pub fn is_in_sight(
        &self,
        pane: &PaneId,
    ) -> bool {
        let pages = [
            self.chat_place(),
            self.tab_place(),
            self.panel_place(),
            self.dialog_place(),
        ];
        let mut seen = pages.into_iter().zip(self.pages.sights());
        seen.any(|(page, is_seen)| is_seen && page.is_some_and(|page| page.pane == *pane))
    }
}

impl Pages {
    pub(super) fn sights(&self) -> [bool; 4] {
        let dialog = self.dialog.as_ref().and_then(|(_, place)| *place);
        [self.chat, self.code, self.panel, dialog].map(is_seen)
    }
}

fn is_seen(place: Option<WebPlace>) -> bool {
    place.is_some_and(|place| !place.seen.is_empty())
}
