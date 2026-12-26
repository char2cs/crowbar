use crate::session::Row;

pub(super) fn is_owned(row: &Row) -> bool {
    row.owner.is_some()
}

pub(super) fn under_owned(chain: &[&Row]) -> bool {
    chain.last().is_some_and(|parent| is_owned(parent))
}

pub(super) fn root_of<'a>(chain: &[&'a Row]) -> Option<&'a Row> {
    let parents = std::iter::once(None).chain(chain.iter().copied().map(Some));
    let roots = chain.iter().copied().zip(parents);
    roots
        .filter(|(row, parent)| is_owned(row) && !parent.is_some_and(is_owned))
        .map(|(row, _)| row)
        .last()
}

pub(super) fn nested_owned<'a>(chain: &[&'a Row]) -> Option<&'a Row> {
    let at = chain.iter().rposition(|row| is_owned(row))?;
    let above = at.checked_sub(1).and_then(|above| chain.get(above));
    let nested = above.is_some_and(|parent| is_owned(parent));
    chain.get(at).copied().filter(|_| nested)
}

#[cfg(test)]
mod tests {
    use crate::session::RowKind;

    use super::*;

    fn user(label: &str) -> Row {
        Row::new(label, RowKind::Folder, 0, label)
    }

    fn owned(label: &str) -> Row {
        let mut row = user(label);
        row.owner = Some("git".into());
        row
    }

    #[test]
    fn roots_are_owned_rows_whose_parent_is_not() {
        let (user, root, inner, outer, nested) = (
            user("user"),
            owned("root"),
            owned("inner"),
            owned("outer"),
            owned("nested"),
        );
        let chains = [
            ("empty", vec![], None, None),
            ("user only", vec![&user], None, None),
            ("one root", vec![&root], Some("root"), None),
            ("nested", vec![&root, &inner], Some("root"), Some("inner")),
            (
                "second root under a user row",
                vec![&root, &user, &outer, &nested],
                Some("outer"),
                Some("nested"),
            ),
        ];
        for (name, chain, root, nested) in chains {
            let root_label = root_of(&chain).map(|row| row.label.as_str());
            let nested_label = nested_owned(&chain).map(|row| row.label.as_str());
            assert_eq!(root_label, root, "{name} root");
            assert_eq!(nested_label, nested, "{name} nested");
        }
    }
}
