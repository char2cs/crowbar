use std::collections::HashSet;

use crate::model::live::Placing;
use crate::model::sidebar::rows::forest::placed::{
    Owners, can_go_under, find, is_row, seek, taken, width,
};
use crate::model::sidebar::rows::forest::tree::Tree;

pub(crate) fn standing(
    trees: Vec<Tree>,
    (owners, gone): (&Owners, &HashSet<String>),
    waiting: &[Placing],
) -> Vec<Tree> {
    let drawn = |placing: &&Placing| can_go_under(&trees, owners, placing);
    let going: Vec<&Placing> = waiting.iter().filter(drawn).collect();
    let leaves = |tree: &Tree| going.iter().any(|going| is_row(tree, owners, &going.row));
    let next = |placing: &&Placing| {
        let staying = |tree: &Tree| !leaves(tree);
        next_row(&trees, (owners, gone), placing, &staying)
    };
    let nexts: Vec<Option<String>> = going.iter().map(next).collect();
    going
        .into_iter()
        .zip(nexts)
        .fold(trees, |trees, (placing, next)| {
            before(trees, owners, placing, next.as_deref())
        })
}

fn next_row(
    trees: &[Tree],
    ground: (&Owners, &HashSet<String>),
    placing: &Placing,
    staying: &dyn Fn(&Tree) -> bool,
) -> Option<String> {
    let (owners, gone) = ground;
    let parent = seek(trees, &|tree| is_row(tree, owners, &placing.under));
    let level = parent.map_or(trees, |parent| &parent.children);
    let mut passed = 0;
    let comes_earlier = |tree: &&Tree| {
        let earlier = passed < placing.index;
        passed += width(tree, gone);
        earlier
    };
    level
        .iter()
        .filter(|tree| !is_row(tree, owners, &placing.row))
        .skip_while(comes_earlier)
        .find(|tree| staying(tree))
        .map(|tree| tree.id.clone())
}

fn before(
    mut trees: Vec<Tree>,
    owners: &Owners,
    placing: &Placing,
    next: Option<&str>,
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
    let at = next.and_then(|next| level.iter().position(|tree| tree.id == next));
    level.insert(at.unwrap_or(level.len()), moved);
    trees
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::model::sidebar::rows::forest::item_kind::ItemKind;
    use crate::model::sidebar::rows::forest::sibling_key::SiblingKey;

    fn node(
        id: &str,
        children: Vec<Tree>,
    ) -> Tree {
        Tree {
            id: id.into(),
            kind: ItemKind::Chat,
            key: SiblingKey::default(),
            children,
        }
    }

    fn trees() -> Vec<Tree> {
        let leaf = |id: &str| node(id, Vec::new());
        vec![
            node("f", vec![leaf("a"), leaf("b"), leaf("c")]),
            node("g", vec![leaf("x"), leaf("y")]),
        ]
    }

    fn drawn(trees: &[Tree]) -> String {
        let one = |tree: &Tree| format!("{}({})", tree.id, drawn(&tree.children));
        trees.iter().map(one).collect::<String>().replace("()", " ")
    }

    type Waits = &'static [(&'static str, &'static str, usize)];

    const CASES: [(&str, Waits, &str); 7] = [
        ("at its index", &[("a", "g", 1)], "f(b c )g(x a y )"),
        (
            "counted in the level as it is recorded",
            &[("x", "f", 1), ("a", "g", 2)],
            "f(x b c )g(y a )",
        ),
        (
            "a row that leaves too does not hold the place",
            &[("x", "f", 1), ("b", "g", 9)],
            "f(a x c )g(y b )",
        ),
        (
            "two between the same rows",
            &[("a", "g", 0), ("b", "g", 1)],
            "f(c )g(a x b y )",
        ),
        (
            "two at the end",
            &[("a", "g", 2), ("b", "g", 3)],
            "f(c )g(x y a b )",
        ),
        (
            "where nothing is drawn",
            &[("a", "h", 0)],
            "f(a b c )g(x y )",
        ),
        ("what is not drawn", &[("z", "f", 0)], "f(a b c )g(x y )"),
    ];

    fn placing((row, under, index): (&str, &str, usize)) -> Placing {
        Placing {
            row: row.into(),
            under: under.into(),
            parent: under.into(),
            index,
        }
    }

    #[test]
    fn what_waits_stands_before_the_row_that_will_follow_it() {
        for (name, waits, expected) in CASES {
            let waits: Vec<Placing> = waits.iter().copied().map(placing).collect();
            let stands = standing(trees(), (&Owners::new(), &HashSet::new()), &waits);
            assert_eq!(drawn(&stands), expected, "{name}");
        }
    }
}
