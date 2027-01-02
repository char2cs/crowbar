use crate::schema::CardSource;
use crate::state::records::Card;
use crate::state::records::FakeBackend;
use crate::state::records::PermissionSheet;
use crate::state::records::RecordBackend;
use crate::state::records::RecordCommand;
use crate::state::records::Records;
use crate::state::records::Review;
use crate::state::records::fake_backend::REFUSAL_REASON;
use crate::values::Change;
use crate::values::Error;

impl RecordBackend for FakeBackend {
    fn records(
        &self,
        source: &str,
    ) -> Records {
        self.state
            .borrow()
            .records
            .get(source)
            .cloned()
            .unwrap_or(Records::Loading)
    }

    fn review(
        &self,
        extension: &str,
    ) -> Option<Review> {
        self.state.borrow().reviews.get(extension).cloned()
    }

    fn permissions(
        &self,
        extension: &str,
    ) -> Option<PermissionSheet> {
        self.state.borrow().permissions.get(extension).cloned()
    }

    fn cards(
        &self,
        source: &CardSource,
    ) -> Vec<Card> {
        let state = self.state.borrow();
        state.cards.get(source).cloned().unwrap_or_default()
    }

    fn apply(
        &self,
        source: &str,
        record: &str,
        command: RecordCommand,
    ) -> Result<(), Error> {
        if self.state.borrow().refusing {
            return Err(Error::Unavailable(REFUSAL_REASON.to_owned()));
        }
        let logged = (source.to_owned(), record.to_owned(), command);
        self.state.borrow_mut().commands.push(logged);
        self.notify(&Change::Records(source.to_owned()));
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::state::records::ReviewPurpose;

    fn workflows() -> Review {
        Review {
            purpose: ReviewPurpose::TurnOn,
            name: "Workflows".to_owned(),
            version: "1.0.0".to_owned(),
            author: String::new(),
            host: None,
            adds: Vec::new(),
            asks: Vec::new(),
            tools: Vec::new(),
            commands: Vec::new(),
        }
    }

    #[test]
    fn a_review_is_served_for_the_extension_it_was_set_for_and_records_default_to_loading() {
        let backend = FakeBackend::default().with_review("dw", workflows());
        assert_eq!(backend.review("dw"), Some(workflows()));
        assert_eq!(backend.review("other"), None);
        assert_eq!(backend.records("extensions"), Records::Loading);
    }
}
