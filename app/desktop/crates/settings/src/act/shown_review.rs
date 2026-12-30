use crate::state::records::Review;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ShownReview {
    pub review: Box<Review>,
    pub revision: usize,
}

impl ShownReview {
    #[must_use]
    pub fn new(review: Review) -> Self {
        Self {
            review: Box::new(review),
            revision: 0,
        }
    }

    pub fn follow(
        &mut self,
        current: Review,
    ) {
        if *self.review == current {
            return;
        }
        *self.review = current;
        self.revision += 1;
    }

    #[must_use]
    pub fn has_changed(&self) -> bool {
        self.revision > 0
    }
}

#[cfg(test)]
mod tests {
    use crate::state::records::ReviewPurpose;

    use super::*;

    fn review(version: &str) -> Review {
        Review {
            purpose: ReviewPurpose::Update,
            name: "Workflows".to_owned(),
            version: version.to_owned(),
            author: "Ada".to_owned(),
            host: None,
            adds: Vec::new(),
            asks: Vec::new(),
            tools: Vec::new(),
            commands: Vec::new(),
        }
    }

    #[test]
    fn a_new_revision_starts_only_when_the_content_differs() {
        let mut shown = ShownReview::new(review("1"));
        shown.follow(review("1"));
        assert_eq!((shown.revision, shown.has_changed()), (0, false));
        shown.follow(review("2"));
        assert_eq!((shown.revision, shown.has_changed()), (1, true));
        assert_eq!(*shown.review, review("2"));
    }
}
