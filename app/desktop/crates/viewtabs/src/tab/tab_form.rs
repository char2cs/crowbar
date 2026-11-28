#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum TabForm {
    Joined,
    Floating,
}

impl TabForm {
    pub(crate) fn of(members: usize) -> Self {
        match members {
            1 => Self::Joined,
            _ => Self::Floating,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn one_member_joins_the_pane_and_a_split_floats() {
        let cases = [
            (1, TabForm::Joined),
            (2, TabForm::Floating),
            (3, TabForm::Floating),
        ];
        for (members, expected) in cases {
            assert_eq!(TabForm::of(members), expected, "{members} members");
        }
    }
}
