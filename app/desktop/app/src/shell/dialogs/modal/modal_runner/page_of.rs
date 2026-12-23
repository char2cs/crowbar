use panehost::ModalPage;
use store::extensions::ModalOpening;

use crate::shell::dialogs::modal::modal_attribution::ModalAttribution;

pub(crate) fn page_of(opening: &ModalOpening) -> ModalPage {
    ModalPage {
        extension: opening.extension.clone(),
        modal: opening.modal.id.clone(),
        entry: opening.modal.entry.clone(),
        params: opening.params.clone(),
    }
}

pub(crate) fn attribution_of(opening: &ModalOpening) -> ModalAttribution {
    ModalAttribution {
        extension: opening.extension_name.clone(),
        host: opening.host.clone(),
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::shell::dialogs::modal::modal_runner::test_support::opening;

    #[test]
    fn a_page_is_built_from_the_declaration_and_the_ids_the_row_resolved() {
        let page = page_of(&opening(None, None));
        let named = (page.extension.as_str(), page.modal.as_str());
        assert_eq!(named, ("git", "discard"));
        assert_eq!(page.entry, "ui/discard.html");
        assert_eq!(page.params, [("folderId".to_owned(), "f".to_owned())]);
        assert_eq!(attribution_of(&opening(None, None)).label(), "Git");
        let remote = ModalOpening {
            host: Some("devbox".into()),
            ..opening(None, None)
        };
        assert_eq!(attribution_of(&remote).label(), "Git · devbox");
    }
}
