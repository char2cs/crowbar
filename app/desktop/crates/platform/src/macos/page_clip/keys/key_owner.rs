#[derive(Debug, Clone, Copy)]
pub(crate) enum KeyOwner {
    ThisPage,
    Nobody,
    Another,
}

impl KeyOwner {
    pub(crate) fn lets_a_page_ask(
        self,
        is_hidden: impl FnOnce() -> bool,
    ) -> bool {
        match self {
            Self::ThisPage => true,
            Self::Nobody => !is_hidden(),
            Self::Another => false,
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_page_keeps_its_keys_and_takes_free_ones_only_while_it_shows() {
        let cases = [
            (KeyOwner::ThisPage, [true, true]),
            (KeyOwner::Nobody, [true, false]),
            (KeyOwner::Another, [false, false]),
        ];
        for (owner, want) in cases {
            let open = [false, true].map(|hidden| owner.lets_a_page_ask(|| hidden));
            assert_eq!(open, want, "{owner:?} for a shown and a hidden page");
        }
    }
}
