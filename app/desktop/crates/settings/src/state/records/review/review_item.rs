use crate::state::records::Line;

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct ReviewItem {
    pub title: Line,
    pub text: Option<String>,
}
