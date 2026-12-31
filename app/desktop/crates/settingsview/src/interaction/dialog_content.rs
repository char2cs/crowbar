use settings::ShownReview;

#[derive(Debug, Clone)]
pub(crate) enum DialogContent {
    Permissions,
    Review(ShownReview),
}
