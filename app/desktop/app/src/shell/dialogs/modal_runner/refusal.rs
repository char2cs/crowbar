use std::fmt;

#[derive(Debug, Clone, PartialEq, Eq)]
pub(crate) enum Refusal {
    Unfollowable(String),
    NoSpace,
}

impl fmt::Display for Refusal {
    fn fmt(
        &self,
        f: &mut fmt::Formatter<'_>,
    ) -> fmt::Result {
        match self {
            Self::Unfollowable(kind) => write!(f, "a modal result cannot follow with {kind}"),
            Self::NoSpace => f.write_str("no space is open to start a thread in"),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_refusal_names_what_was_asked_or_what_is_missing() {
        let cases = [
            (
                Refusal::Unfollowable("show-panel".into()),
                "a modal result cannot follow with show-panel",
            ),
            (Refusal::NoSpace, "no space is open to start a thread in"),
        ];
        for (refusal, said) in cases {
            assert_eq!(refusal.to_string(), said);
        }
    }
}
