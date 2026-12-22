use protocol::{ExtensionId, PaneTypeId, Params};

use crate::error::Result;
use crate::pane_host::catalog::registry::pane_type::Multiplicity;
use crate::pane_host::catalog::registry::pane_type::PaneKind;
use crate::pane_host::catalog::registry::pane_type::PaneLifecycle;
use crate::pane_host::catalog::registry::pane_type::PaneType;
use crate::pane_host::catalog::registry::pane_type::Surface;
use crate::pane_host::catalog::view_scope::ViewScope;

pub const VIEW_PARAM: &str = "view";
pub const EXTENSION_PARAM: &str = "extension";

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

    #[must_use]
    pub fn content_of(
        type_id: &PaneTypeId,
        params: &Params,
    ) -> Option<PaneTypeId> {
        if !type_id.is_chat() && !type_id.is_folder() {
            return None;
        }
        let extension = params.get(EXTENSION_PARAM)?;
        let view = params.get(VIEW_PARAM)?;
        PaneTypeId::new(format!("ext.{extension}.{view}")).ok()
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
    fn a_chat_or_folder_marked_with_a_view_takes_that_views_type_as_its_content() {
        let marked = Params::default()
            .with(EXTENSION_PARAM, "dw")
            .unwrap()
            .with(VIEW_PARAM, "board")
            .unwrap();
        let cases = [
            ("core.folder", &marked, Some("ext.dw.board")),
            ("core.chat", &marked, Some("ext.dw.board")),
            ("core.terminal", &marked, None),
            ("core.folder", &Params::default(), None),
        ];
        for (text, params, expected) in cases {
            let found = ExtensionView::content_of(&PaneTypeId::new(text).unwrap(), params);
            assert_eq!(found.as_ref().map(PaneTypeId::as_str), expected, "{text}");
        }
    }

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
