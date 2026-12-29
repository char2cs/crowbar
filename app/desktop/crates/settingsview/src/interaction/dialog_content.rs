use crate::interaction::ShownReview;

#[derive(Debug, Clone)]
pub(crate) enum DialogContent {
    Permissions,
    Review(ShownReview),
}
