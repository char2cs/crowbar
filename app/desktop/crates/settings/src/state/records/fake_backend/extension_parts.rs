use crate::schema::CardSource;
use crate::state::records::{Card, FakeBackend, PermissionSheet};
use crate::values::Change;

impl FakeBackend {
    #[must_use]
    pub fn with_cards(
        self,
        source: CardSource,
        cards: Vec<Card>,
    ) -> Self {
        self.state.borrow_mut().cards.insert(source, cards);
        self
    }

    #[must_use]
    pub fn with_permissions(
        self,
        extension: &str,
        sheet: PermissionSheet,
    ) -> Self {
        self.state
            .borrow_mut()
            .permissions
            .insert(extension.to_owned(), sheet);
        self
    }

    pub fn uninstall(
        &self,
        extension: &str,
    ) {
        let mut state = self.state.borrow_mut();
        state.permissions.remove(extension);
        state.reviews.retain(|(held, _), _| held != extension);
        drop(state);
        self.notify(&Change::Extensions);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::state::records::RecordBackend as _;

    #[test]
    fn cards_and_permissions_are_served_until_the_extension_is_gone() {
        let source = CardSource::Extension("git".to_owned());
        let sheet = PermissionSheet {
            name: "Git".to_owned(),
            note: None,
            permissions: Vec::new(),
        };
        let backend = FakeBackend::default()
            .with_cards(source.clone(), vec![Card::new("About")])
            .with_permissions("git", sheet.clone());
        assert_eq!(backend.cards(&source), [Card::new("About")]);
        assert_eq!(backend.cards(&CardSource::Agents), []);
        assert_eq!(backend.permissions("git"), Some(sheet));
        backend.uninstall("git");
        assert_eq!(backend.permissions("git"), None);
    }
}
