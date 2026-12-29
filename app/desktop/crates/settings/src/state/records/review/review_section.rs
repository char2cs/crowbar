use crate::state::records::ReviewItem;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ReviewSection {
    pub heading: &'static str,
    pub items: Vec<ReviewItem>,
}
