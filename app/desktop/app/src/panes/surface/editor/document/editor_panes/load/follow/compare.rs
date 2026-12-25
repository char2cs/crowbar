#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Compare {
    Done,
    Due,
    Asked,
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_compare_that_was_asked_for_is_not_due_again() {
        assert_ne!(Compare::Asked, Compare::Due);
    }
}
