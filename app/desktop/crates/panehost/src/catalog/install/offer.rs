#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Offer {
    Thread,
    Folder,
    Any,
}

impl Offer {
    #[must_use]
    pub fn parse(declared: &[String]) -> Self {
        let names = |word: &str| declared.iter().any(|held| held == word);
        let in_threads = names("thread") || names("own-thread");
        match (in_threads, names("folder")) {
            (true, false) if !names("any") => Self::Thread,
            (false, true) if !names("any") => Self::Folder,
            _ => Self::Any,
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

    type Case = (&'static [&'static str], Offer, bool);

    #[test]
    fn an_offer_admits_the_places_it_names_and_any_admits_all() {
        let cases: [Case; 11] = [
            (&["thread"], Offer::Thread, true),
            (&["thread"], Offer::Folder, false),
            (&["folder"], Offer::Folder, true),
            (&["folder"], Offer::Thread, false),
            (&["any"], Offer::Thread, true),
            (&[], Offer::Folder, true),
            (&["own-thread"], Offer::Thread, true),
            (&["own-thread"], Offer::Folder, false),
            (&["folder", "own-thread"], Offer::Folder, true),
            (&["folder", "own-thread"], Offer::Thread, true),
            (&["folder", "any"], Offer::Thread, true),
        ];
        for (declared, context, admitted) in cases {
            let named: Vec<String> = declared.iter().map(ToString::to_string).collect();
            assert_eq!(
                Offer::parse(&named).admits(context),
                admitted,
                "{declared:?} in {context:?}"
            );
        }
    }
}
