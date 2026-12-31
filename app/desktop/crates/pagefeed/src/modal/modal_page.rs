use panehost::ModalPage;
use store::extensions::ModalOpening;

use crate::modal::modal_attribution::ModalAttribution;

#[must_use]
pub fn modal_page(opening: &ModalOpening) -> ModalPage {
    ModalPage {
        extension: opening.extension.clone(),
        modal: opening.modal.id.clone(),
        entry: opening.modal.entry.clone(),
        params: opening.params.clone(),
    }
}

#[must_use]
pub fn modal_attribution(opening: &ModalOpening) -> ModalAttribution {
    ModalAttribution {
        extension: opening.extension_name.clone(),
        host: opening.host.clone(),
    }
}

#[cfg(test)]
mod tests {
    use store::extensions::ModalDecl;

    use super::*;

    fn opening(host: Option<&str>) -> ModalOpening {
        ModalOpening {
            host_id: "local".to_owned(),
            host: host.map(str::to_owned),
            extension: "git".to_owned(),
            extension_name: "Git".to_owned(),
            action: "git.discard".to_owned(),
            modal: ModalDecl {
                id: "discard".to_owned(),
                title: "Discard".to_owned(),
                entry: "ui/discard.html".to_owned(),
                size: "small".to_owned(),
                params: vec!["folder".to_owned()],
            },
            on_close: None,
            when: None,
            params: vec![("folder".to_owned(), "f".to_owned())],
            space: None,
        }
    }

    #[test]
    fn a_page_is_built_from_the_declaration_and_the_ids_the_row_resolved() {
        let page = modal_page(&opening(None));
        let named = (page.extension.as_str(), page.modal.as_str());
        assert_eq!(named, ("git", "discard"));
        assert_eq!(page.entry, "ui/discard.html");
        assert_eq!(page.params, [("folder".to_owned(), "f".to_owned())]);
        for (host, label) in [(None, "Git"), (Some("devbox"), "Git · devbox")] {
            assert_eq!(modal_attribution(&opening(host)).label(), label);
        }
    }
}
