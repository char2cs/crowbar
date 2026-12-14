use protocol::{ExtensionId, PaneTypeId};

use crate::catalog::multiplicity::Multiplicity;
use crate::catalog::pane_kind::PaneKind;
use crate::catalog::pane_lifecycle::PaneLifecycle;
use crate::catalog::pane_type::PaneType;
use crate::catalog::surface::Surface;
use crate::catalog::view_scope::ViewScope;
use crate::error::Result;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ExtensionView {
    pub extension: ExtensionId,
    pub id: String,
    pub entry: String,
    pub scope: ViewScope,
}

impl ExtensionView {
    pub fn type_id(&self) -> Result<PaneTypeId> {
        Ok(PaneTypeId::new(format!(
            "ext.{}.{}",
            self.extension, self.id
        ))?)
    }

    pub(crate) fn pane_type(&self) -> Result<PaneType> {
        Ok(PaneType {
            id: self.type_id()?,
            title: self.id.clone(),
            entry: self.entry.clone(),
            kind: PaneKind::Web,
            lifecycle: PaneLifecycle::Parkable,
            multiplicity: Multiplicity::PerParams,
            surface: Some(Surface::View),
        })
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_view_becomes_a_view_surface_pane_type_under_its_extension() {
        let view = ExtensionView {
            extension: ExtensionId::new("dw").unwrap(),
            id: "board".to_owned(),
            entry: "ui/index.html#board".to_owned(),
            scope: ViewScope::Folder,
        };
        let pane_type = view.pane_type().unwrap();
        assert_eq!(pane_type.id.as_str(), "ext.dw.board");
        assert_eq!(pane_type.surface, Some(Surface::View));
        assert_eq!(pane_type.lifecycle, PaneLifecycle::Parkable);
        assert_eq!(pane_type.entry, "ui/index.html#board");
    }
}
