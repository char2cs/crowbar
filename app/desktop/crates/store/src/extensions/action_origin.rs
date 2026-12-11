#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum ActionOrigin {
    User,
    Page,
}

impl ActionOrigin {
    pub(crate) fn wire(self) -> &'static str {
        match self {
            Self::User => "user",
            Self::Page => "page",
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_origin_is_sent_as_its_name() {
        let cases = [(ActionOrigin::User, "user"), (ActionOrigin::Page, "page")];
        for (origin, wire) in cases {
            assert_eq!(origin.wire(), wire);
        }
    }
}
