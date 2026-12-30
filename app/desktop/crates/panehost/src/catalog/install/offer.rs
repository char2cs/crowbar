#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Offer {
    Thread,
    Folder,
    Any,
}

impl Offer {
    #[must_use]
    pub fn parse(declared: &[&str]) -> Option<Self> {
        let names = |word| declared.contains(&word);
        if declared.is_empty() || names("any") {
            return Some(Self::Any);
        }
        match (names("thread"), names("folder")) {
            (true, true) => Some(Self::Any),
            (true, false) => Some(Self::Thread),
            (false, true) => Some(Self::Folder),
            (false, false) => None,
        }
    }

    #[must_use]
    pub fn admits(
        self,
        context: Self,
    ) -> bool {
        self == Self::Any || self == context
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    type Case = (&'static [&'static str], Option<Offer>);

    const CASES: [Case; 10] = [
        (&[], Some(Offer::Any)),
        (&["any"], Some(Offer::Any)),
        (&["thread"], Some(Offer::Thread)),
        (&["folder"], Some(Offer::Folder)),
        (&["thread", "folder"], Some(Offer::Any)),
        (&["folder", "any"], Some(Offer::Any)),
        (&["folder", "own-thread"], Some(Offer::Folder)),
        (&["folder", "unknown"], Some(Offer::Folder)),
        (&["own-thread"], None),
        (&["unknown"], None),
    ];

    #[test]
    fn a_tab_is_offered_where_its_words_reach_and_nowhere_else() {
        for (declared, offered) in CASES {
            let words: Vec<&str> = declared.to_vec();
            assert_eq!(Offer::parse(&words), offered, "{declared:?}");
        }
    }

    #[test]
    fn an_offer_admits_the_place_it_names_and_any_admits_all() {
        let cases = [
            (Offer::Thread, Offer::Thread, true),
            (Offer::Thread, Offer::Folder, false),
            (Offer::Folder, Offer::Thread, false),
            (Offer::Any, Offer::Folder, true),
        ];
        for (offer, context, admitted) in cases {
            assert_eq!(offer.admits(context), admitted, "{offer:?} in {context:?}");
        }
    }
}
