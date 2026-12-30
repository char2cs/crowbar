pub(crate) fn first_in_tree<T>(
    node: T,
    matches: &impl Fn(&T) -> bool,
    children: &impl Fn(&T) -> Vec<T>,
) -> Option<T> {
    if matches(&node) {
        return Some(node);
    }
    children(&node)
        .into_iter()
        .find_map(|child| first_in_tree(child, matches, children))
}

#[cfg(test)]
mod tests {
    use super::*;

    fn tree() -> impl Fn(&u8) -> Vec<u8> {
        |id| match id {
            1 => vec![2, 3],
            3 => vec![4],
            _ => Vec::new(),
        }
    }

    #[test]
    fn finds_the_first_matching_node_each_parent_before_its_children() {
        let cases = [
            ("a grandchild below the root", 4..=4, Some(4)),
            ("a node in no branch", 9..=9, None),
            ("a parent before its child", 3..=4, Some(3)),
        ];
        for (what, ids, found) in cases {
            let matches = |id: &u8| ids.contains(id);
            assert_eq!(first_in_tree(1, &matches, &tree()), found, "{what}");
        }
    }
}
