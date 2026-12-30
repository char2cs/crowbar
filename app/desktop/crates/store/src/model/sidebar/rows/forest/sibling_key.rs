use std::cmp::Ordering;

use crate::model::live::ChildOrder;
use crate::model::sidebar::rows::forest::created_key::created_key;
use crate::model::sidebar::rows::forest::{Item, ItemKind};

const FOLDER_RANK: u8 = 0;
const OWNED_RANK: u8 = 1;
const CHAT_RANK: u8 = 2;

#[derive(Debug, Clone, Default, PartialEq, Eq, PartialOrd, Ord)]
pub(crate) struct SiblingKey {
    order: i64,
    rank: u8,
    created: String,
    id: String,
}

impl SiblingKey {
    pub(crate) fn of_item(item: &Item) -> Self {
        Self {
            order: item.order,
            rank: rank_of(item.kind),
            created: created_key(&item.created),
            id: item.id.clone(),
        }
    }

    pub(crate) fn compare(
        &self,
        other: &Self,
        order: ChildOrder,
    ) -> Ordering {
        match order {
            ChildOrder::Listed => self.cmp(other),
            ChildOrder::ChatsFirst => self.behind_chats().cmp(&other.behind_chats()),
        }
    }

    fn behind_chats(&self) -> (bool, &Self) {
        (self.rank != CHAT_RANK, self)
    }
}

fn rank_of(kind: ItemKind) -> u8 {
    match kind {
        ItemKind::Folder => FOLDER_RANK,
        ItemKind::Owned => OWNED_RANK,
        ItemKind::Chat => CHAT_RANK,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn item(
        id: &str,
        kind: ItemKind,
        order: i64,
    ) -> Item {
        Item {
            id: id.into(),
            kind,
            order,
            created: String::new(),
            children_order: ChildOrder::Listed,
            filed: String::new(),
            ground: String::new(),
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
            let mut keys: Vec<SiblingKey> = level
                .iter()
                .map(|(id, kind, at)| SiblingKey::of_item(&item(id, *kind, *at)))
                .collect();
            keys.sort_by(|a, b| a.compare(b, order));
            let ids: Vec<&str> = keys.iter().map(|key| key.id.as_str()).collect();
            assert_eq!(ids, expected, "{order:?}");
        }
    }

    #[test]
    fn order_comes_first_then_kind_then_id() {
        let chat = SiblingKey::of_item(&item("a", ItemKind::Chat, 0));
        let folder = SiblingKey::of_item(&item("z", ItemKind::Folder, 0));
        let owned = SiblingKey::of_item(&item("b", ItemKind::Owned, 0));
        let later = SiblingKey::of_item(&item("c", ItemKind::Folder, 1));
        let tie = SiblingKey::of_item(&item("b", ItemKind::Chat, 0));
        let mut keys = vec![
            later.clone(),
            tie.clone(),
            chat.clone(),
            owned.clone(),
            folder.clone(),
        ];
        keys.sort();
        assert_eq!(keys, [folder, owned, chat, tie, later]);
    }
}
