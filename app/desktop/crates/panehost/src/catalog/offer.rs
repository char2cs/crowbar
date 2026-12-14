#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Offer {
    Thread,
    Folder,
    Any,
}

impl Offer {
    #[must_use]
    pub fn parse(declared: &str) -> Self {
        match declared {
            "thread" => Self::Thread,
            "folder" => Self::Folder,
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

    #[test]
    fn an_offer_admits_the_context_it_names_and_any_admits_all() {
        let cases = [
            ("thread", Offer::Thread, true),
            ("thread", Offer::Folder, false),
            ("folder", Offer::Folder, true),
            ("folder", Offer::Thread, false),
            ("any", Offer::Thread, true),
            ("", Offer::Folder, true),
        ];
        for (declared, context, admitted) in cases {
            assert_eq!(
                Offer::parse(declared).admits(context),
                admitted,
                "{declared:?} in {context:?}"
            );
        }
    }
}
