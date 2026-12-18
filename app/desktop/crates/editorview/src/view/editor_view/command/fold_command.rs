#[derive(Clone, Copy, PartialEq, Eq)]
pub(in crate::view::editor_view) enum FoldCommand {
    Fold,
    Unfold,
    FoldAll,
    UnfoldAll,
}
