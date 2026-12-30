use layout::{Command, Layout, PaneInstance};
use protocol::{PaneId, PaneState, Params};

use crate::catalog::IdeTab;
use crate::error::Result;
use crate::panehost::core::serials::Serials;
use crate::panehost::find::tab_context::TabContext;
use crate::panehost::open::pane_opener::extension_tab_commands;

impl IdeTab {
    pub fn open_commands(
        &self,
        layout: &Layout,
        context: &TabContext,
        (extra, serials): (Params, &Serials),
    ) -> Result<Vec<Command>> {
        if !self.is_offered_in(context) {
            tracing::info!(tab = %self.id, "the extension tab is not offered here");
            return Ok(Vec::new());
        }
        let instance = PaneInstance {
            pane_id: PaneId::new(serials.next_pane())?,
            type_id: self.type_id()?,
            params: extra.with(context.key, &context.value)?,
            state: PaneState::default(),
        };
        let held = (context.key, context.value.as_str());
        Ok(extension_tab_commands(
            layout,
            &context.onto,
            (instance, held),
        ))
    }

    #[must_use]
    pub fn is_offered_in(
        &self,
        context: &TabContext,
    ) -> bool {
        self.offer.admits(context.offer)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::catalog::Offer;
    use crate::panehost::find::tab_context::tab_context;
    use crate::test_support::{chat_layout, review_tab};

    fn opened_for(
        offer: Offer,
        layout: &Layout,
    ) -> Vec<Command> {
        let tab = IdeTab {
            offer,
            ..review_tab()
        };
        let from = layout.pane_ids().next().unwrap();
        let extra = Params::default().with("path", "a.rs").unwrap();
        let serials = Serials::above(layout);
        let context = tab_context(layout, None, &from).unwrap();
        tab.open_commands(layout, &context, (extra, &serials))
            .unwrap()
    }

    #[test]
    fn a_tab_opens_beside_its_chat_where_its_extension_offers_it() {
        let (layout, _) = chat_layout("t1");
        let cases = [
            ("a thread tab in a thread", Offer::Thread, 1),
            ("an any tab in a thread", Offer::Any, 1),
            ("a folder tab in a thread", Offer::Folder, 0),
        ];
        for (name, offer, opened) in cases {
            assert_eq!(opened_for(offer, &layout).len(), opened, "{name}");
        }
    }

    #[test]
    fn the_opened_tab_holds_its_thread_and_what_it_was_opened_with() {
        let (layout, _) = chat_layout("t1");
        let commands = opened_for(Offer::Thread, &layout);
        let [Command::OpenPaneInGroup { instance, onto, .. }] = commands.as_slice() else {
            panic!("{commands:?}");
        };
        assert_eq!(instance.type_id.as_str(), "ext.git.review");
        assert_eq!(instance.params.get("path"), Some("a.rs"), "the path");
        assert!(instance.params.get("threadId").is_some(), "the thread");
        assert_eq!(
            onto,
            &layout.pane_ids().next().unwrap(),
            "in the chat's IDE"
        );
    }
}
