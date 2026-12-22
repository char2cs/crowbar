use protocol::{ExtensionId, PaneTypeId};

use crate::error::Result;
use crate::pane_host::catalog::install::offer::Offer;
use crate::pane_host::catalog::registry::pane_type::Multiplicity;
use crate::pane_host::catalog::registry::pane_type::PaneKind;
use crate::pane_host::catalog::registry::pane_type::PaneLifecycle;
use crate::pane_host::catalog::registry::pane_type::PaneType;
use crate::pane_host::catalog::registry::pane_type::Surface;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct IdeTab {
    pub extension: ExtensionId,
    pub id: String,
    pub title: String,
    pub entry: String,
    pub offer: Offer,
    pub opened_by: Vec<String>,
}

impl IdeTab {
    pub fn type_id(&self) -> Result<PaneTypeId> {
        Ok(PaneTypeId::new(format!(
            "ext.{}.{}",
            self.extension, self.id
        ))?)
    }

    pub(crate) fn pane_type(&self) -> Result<PaneType> {
        Ok(PaneType {
            id: self.type_id()?,
            title: self.title.clone(),
            entry: self.entry.clone(),
            kind: PaneKind::Web,
            lifecycle: PaneLifecycle::Parkable,
            multiplicity: Multiplicity::PerParams,
            surface: Some(Surface::IdeTab),
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_tab_becomes_an_ide_tab_pane_type_under_its_extension() {
        let tab = IdeTab {
            extension: ExtensionId::new("git").unwrap(),
            id: "review".to_owned(),
            title: "Review".to_owned(),
            entry: "ui/index.html#review".to_owned(),
            offer: Offer::Thread,
            opened_by: Vec::new(),
        };
        let pane_type = tab.pane_type().unwrap();
        assert_eq!(pane_type.id.as_str(), "ext.git.review");
        assert_eq!(pane_type.surface, Some(Surface::IdeTab));
        assert_eq!(pane_type.entry, "ui/index.html#review");
    }
}
