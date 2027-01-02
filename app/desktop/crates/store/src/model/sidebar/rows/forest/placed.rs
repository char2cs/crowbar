use std::collections::{HashMap, HashSet};

use crate::model::live::Placing;
use crate::model::sidebar::rows::forest::item_kind::ItemKind;
use crate::model::sidebar::rows::forest::tree::Tree;

pub(super) type Owners = HashMap<String, String>;

pub(crate) fn placed(
    mut trees: Vec<Tree>,
    (owners, gone): (&Owners, &HashSet<String>),
    placing: &Placing,
) -> Vec<Tree> {
    if !can_go_under(&trees, owners, placing) {
        return trees;
    }
    let Some(moved) = taken(&mut trees, owners, &placing.row) else {
        return trees;
    };
    let level = match find(&mut trees, owners, &placing.under) {
        Some(parent) => &mut parent.children,
        None => &mut trees,
    };
    level.insert(position(level, gone, placing.index), moved);
    trees
}

fn position(
    level: &[Tree],
    gone: &HashSet<String>,
    drawn: usize,
) -> usize {
    let mut before = 0;
    let follows = |node: &Tree| {
        let reached = drawn <= before;
        before += width(node, gone);
        reached
    };
    level.iter().position(follows).unwrap_or(level.len())
}

pub(super) fn width(
    node: &Tree,
    gone: &HashSet<String>,
) -> usize {
    if !gone.contains(&node.id) {
        return 1;
    }
    node.children.iter().map(|child| width(child, gone)).sum()
}

pub(super) fn can_go_under(
    trees: &[Tree],
    owners: &Owners,
    placing: &Placing,
) -> bool {
    if placing.under.is_empty() {
        return true;
    }
    let inside = |tree: &Tree, id: &str| {
        reachable(std::slice::from_ref(tree), &|node| is_row(node, owners, id))
    };
    let moved_holds_parent = reachable(trees, &|node| {
        is_row(node, owners, &placing.row) && inside(node, &placing.under)
    });
    let parent_drawn = reachable(trees, &|node| is_row(node, owners, &placing.under));
    parent_drawn && !moved_holds_parent
}

fn reachable(
    trees: &[Tree],
    wanted: &dyn Fn(&Tree) -> bool,
) -> bool {
    seek(trees, wanted).is_some()
}

pub(super) fn seek<'a>(
    trees: &'a [Tree],
    wanted: &dyn Fn(&Tree) -> bool,
) -> Option<&'a Tree> {
    let reached = |tree: &'a Tree| {
        let itself = wanted(tree).then_some(tree);
        itself.or_else(|| seek(&tree.children, wanted))
    };
    trees.iter().find_map(reached)
}

pub(super) fn is_row(
    tree: &Tree,
    owners: &Owners,
    row: &str,
) -> bool {
    let keyed = || owners.get(&tree.id).is_some_and(|chat| chat == row);
    tree.id == row || (tree.kind == ItemKind::Owned && keyed())
}

pub(super) fn taken(
    trees: &mut Vec<Tree>,
    owners: &Owners,
    row: &str,
) -> Option<Tree> {
    if let Some(at) = trees.iter().position(|tree| is_row(tree, owners, row)) {
        return Some(trees.remove(at));
    }
    trees
        .iter_mut()
        .find_map(|tree| taken(&mut tree.children, owners, row))
}

pub(super) fn find<'a>(
    trees: &'a mut [Tree],
    owners: &Owners,
    row: &str,
) -> Option<&'a mut Tree> {
    trees.iter_mut().find_map(|tree| find_in(tree, owners, row))
}

fn find_in<'a>(
    tree: &'a mut Tree,
    owners: &Owners,
    row: &str,
) -> Option<&'a mut Tree> {
    if is_row(tree, owners, row) {
        return Some(tree);
    }
    find(&mut tree.children, owners, row)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::sidebar::rows::forest::sibling_key::SiblingKey;

    fn node(
        id: &str,
        kind: ItemKind,
        children: Vec<Tree>,
    ) -> Tree {
        Tree {
            id: id.into(),
            kind,
            key: SiblingKey::default(),
            children,
        }
    }

    fn trees() -> Vec<Tree> {
        let leaf = |id: &str| node(id, ItemKind::Chat, Vec::new());
        vec![
            node("f", ItemKind::Folder, vec![leaf("a"), leaf("b")]),
            node("w", ItemKind::Owned, vec![leaf("c")]),
        ]
    }

    fn drawn(trees: &[Tree]) -> String {
        let one = |tree: &Tree| format!("{}[{}]", tree.id, drawn(&tree.children));
        trees.iter().map(one).collect::<Vec<_>>().join(" ")
    }

    fn placing(
        row: &str,
        under: &str,
        index: usize,
    ) -> Placing {
        Placing {
            row: row.into(),
            under: under.into(),
            parent: under.into(),
            index,
            following: Vec::new(),
        }
    }

    type Moved = (&'static str, &'static str, usize, &'static str);

    const CASES: [Moved; 7] = [
        ("b", "f", 0, "f[b[] a[]] w[c[]]"),
        ("a", "", 9, "f[b[]] w[c[]] a[]"),
        ("a", "owner", 0, "f[b[]] w[a[] c[]]"),
        ("owner", "f", 1, "f[a[] w[c[]] b[]]"),
        ("f", "a", 0, "f[a[] b[]] w[c[]]"),
        ("a", "gone", 0, "f[a[] b[]] w[c[]]"),
        ("gone", "f", 0, "f[a[] b[]] w[c[]]"),
    ];

    #[test]
    fn a_placed_row_moves_to_its_index_under_its_parent_and_never_inside_itself() {
        let owners = Owners::from([("w".to_owned(), "owner".to_owned())]);
        for (row, under, index, expected) in CASES {
            let placing = placing(row, under, index);
            let moved = placed(trees(), (&owners, &HashSet::new()), &placing);
            assert_eq!(drawn(&moved), expected, "{row} under {under:?}");
        }
    }
}
