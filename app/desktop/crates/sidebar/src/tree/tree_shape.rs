use crate::tree::Tree;

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
pub struct TreeShape(u64);

impl TreeShape {
    pub(crate) fn change(&mut self) {
        self.0 += 1;
    }
}

impl Tree {
    #[must_use]
    pub fn shape(&self) -> TreeShape {
        self.shape
    }
}

#[cfg(test)]
mod tests {
    use std::time::Instant;

    use crate::shell::{Row, RowKind};
    use crate::tree::Tree;

    type Change = fn(&mut Tree, &Row);

    #[test]
    fn every_change_to_what_shows_moves_the_shape() {
        let row = Row::new("talk", RowKind::Chat, 0, "Talk");
        let changes: [Change; 10] = [
            |tree, row| tree.toggle_fold(&row.id),
            |tree, row| tree.unfold(std::slice::from_ref(&row.id)),
            |tree, _| tree.reconcile(&[]),
            |tree, row| tree.start_draft(&row.id),
            |tree, row| tree.request_removal(row, Instant::now()),
            |tree, row| tree.ask_to_discard(&row.id, Vec::new()),
            |tree, _| drop(tree.accept_removal()),
            |tree, _| tree.cancel_removal(),
            |tree, row| tree.keep(&row.id),
            |tree, _| drop(tree.take_due_removals(Instant::now())),
        ];
        let mut tree = Tree::default();
        for (nth, change) in changes.iter().enumerate() {
            let before = tree.shape();
            change(&mut tree, &row);
            assert_ne!(tree.shape(), before, "change {nth}");
        }
    }
}
