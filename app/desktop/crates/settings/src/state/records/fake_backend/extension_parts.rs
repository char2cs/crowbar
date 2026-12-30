use crate::schema::CardSource;
use crate::state::records::{Card, FakeBackend};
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

    pub fn uninstall(
        &self,
        extension: &str,
    ) {
        let mut state = self.state.borrow_mut();
        state.reviews.retain(|(held, _), _| held != extension);
        drop(state);
        self.notify(&Change::Extensions);
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::state::records::{RecordBackend as _, Review, ReviewPurpose};

    #[test]
    fn cards_are_served_and_a_review_goes_with_its_extension() {
        let source = CardSource::Extension("git".to_owned());
        let review = Review {
            purpose: ReviewPurpose::TurnOn,
            name: "Git".to_owned(),
            description: String::new(),
            version: "1.0.0".to_owned(),
            author: String::new(),
            host: None,
            adds: Vec::new(),
            asks: Vec::new(),
            tools: Vec::new(),
            commands: Vec::new(),
            reviewed: String::new(),
            refused_answer: None,
        };
        let backend = FakeBackend::default()
            .with_cards(source.clone(), vec![Card::new("About")])
            .with_review("git", review.clone());
        assert_eq!(backend.cards(&source), [Card::new("About")]);
        assert_eq!(backend.cards(&CardSource::Agents), []);
        assert_eq!(backend.review("git", ReviewPurpose::TurnOn), Some(review));
        backend.uninstall("git");
        assert_eq!(backend.review("git", ReviewPurpose::TurnOn), None);
    }
}
