use crate::model::sidebar::rows::forest::tree::Tree;

#[derive(Debug, Clone, Copy, Default, PartialEq, Eq)]
pub(crate) enum ChildOrder {
    #[default]
    Listed,
    ChatsFirst,
}

impl ChildOrder {
    pub(crate) fn sort(
        self,
        level: &mut [Tree],
    ) {
        match self {
            Self::Listed => level.sort_by(|a, b| a.key.cmp(&b.key)),
            Self::ChatsFirst => level.sort_by(|a, b| a.key.chats_first().cmp(&b.key.chats_first())),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::sidebar::rows::forest::item::Item;
    use crate::model::sidebar::rows::forest::item_kind::ItemKind;
    use crate::model::sidebar::rows::forest::sibling_key::SiblingKey;

    fn node((id, kind, order): &(&str, ItemKind, i64)) -> Tree {
        let item = Item {
            id: (*id).into(),
            kind: *kind,
            order: *order,
            created: String::new(),
            children_order: ChildOrder::Listed,
            filed: String::new(),
            ground: String::new(),
        };
        Tree {
            id: item.id.clone(),
            kind: item.kind,
            key: SiblingKey::of_item(&item),
            children_order: ChildOrder::Listed,
            children: Vec::new(),
        }
    }

    #[test]
    fn chats_stand_first_only_under_a_parent_that_says_so() {
        use ItemKind::{Chat, Folder, Owned};
        let level = [
            ("row", Folder, 0),
            ("chat", Chat, 1),
            ("owned", Owned, 2),
            ("late", Chat, 3),
        ];
        let cases = [
            (ChildOrder::Listed, ["row", "chat", "owned", "late"]),
            (ChildOrder::ChatsFirst, ["chat", "late", "row", "owned"]),
        ];
        for (order, expected) in cases {
            let mut trees: Vec<Tree> = level.iter().map(node).collect();
            order.sort(&mut trees);
            let ids: Vec<&str> = trees.iter().map(|tree| tree.id.as_str()).collect();
            assert_eq!(ids, expected, "{order:?}");
        }
    }
}
