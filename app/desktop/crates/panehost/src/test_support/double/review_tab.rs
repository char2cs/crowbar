use protocol::ExtensionId;

use crate::catalog::{IdeTab, Offer};

pub(crate) fn review_tab() -> IdeTab {
    IdeTab {
        extension: ExtensionId::new("git").unwrap(),
        id: "review".to_owned(),
        title: "Review".to_owned(),
        entry: "ui/index.html#review".to_owned(),
        offer: Offer::Thread,
        opened_by: vec!["git.openReview".to_owned()],
    }
}
