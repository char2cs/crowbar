use crate::session::chats::drag::Reach;
use crate::session::chats::entry::Row;
use crate::session::chats::entry::RowId;
use crate::session::chats::entry::RowKind;
use crate::session::chats::operation::Notice;
use crate::session::chats::operation::SpaceOperation;
use crate::session::switcher::ScopeSync;

#[derive(Debug, Clone, PartialEq, Eq, Default)]
pub struct ProjectTree {
    pub rows: Vec<Row>,
    pub notice: Option<Notice>,
    pub operation: Option<SpaceOperation>,
    pub reach: Reach,
    pub sync: ScopeSync,
}

impl ProjectTree {
    #[must_use]
    pub fn subtree(
        &self,
        id: &RowId,
    ) -> Vec<RowId> {
        let from = self.rows.iter().position(|row| &row.id == id);
        let Some(below) = from.and_then(|at| self.rows.get(at..)) else {
            return Vec::new();
        };
        let Some(top) = below.first() else {
            return Vec::new();
        };
        let beneath = below
            .iter()
            .skip(1)
            .take_while(|lower| lower.depth > top.depth);
        std::iter::once(top)
            .chain(beneath)
            .map(|row| row.id.clone())
            .collect()
    }

    #[must_use]
    pub fn taken_with(
        &self,
        row: &Row,
    ) -> Vec<RowId> {
        if row.kind == RowKind::Folder {
            return vec![row.id.clone()];
        }
        self.subtree(&row.id)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn tree() -> ProjectTree {
        let rows = [("b", 1), ("t", 2), ("n", 3), ("s", 1)]
            .into_iter()
            .map(|(id, depth)| Row::new(id, RowKind::Chat, depth, id))
            .collect();
        ProjectTree {
            rows,
            ..ProjectTree::default()
        }
    }

    #[test]
    fn a_subtree_is_the_row_and_the_deeper_rows_up_to_its_next_sibling() {
        let ids = |id: &str| tree().subtree(&RowId::from(id));
        assert_eq!(ids("b"), [RowId::from("b"), "t".into(), "n".into()]);
        assert_eq!(ids("n"), [RowId::from("n")], "a leaf");
        assert_eq!(ids("s"), [RowId::from("s")], "the last row");
        assert!(ids("gone").is_empty(), "not drawn");
    }

    #[test]
    fn a_folder_goes_alone_and_a_thread_takes_its_own_threads_along() {
        let folder = Row::new("b", RowKind::Folder, 1, "b");
        assert_eq!(tree().taken_with(&folder), [RowId::from("b")]);
        let thread = Row::new("t", RowKind::Chat, 2, "t");
        assert_eq!(tree().taken_with(&thread), [RowId::from("t"), "n".into()]);
    }
}
