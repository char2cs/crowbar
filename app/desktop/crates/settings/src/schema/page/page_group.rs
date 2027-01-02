use crate::schema::row::Storage;

#[derive(Debug, Clone, Copy, PartialEq, Eq, PartialOrd, Ord, Default)]
pub enum PageGroup {
    #[default]
    Client,
    Engine,
    Extensions,
}

impl PageGroup {
    pub(crate) fn home(self) -> Option<Storage> {
        match self {
            Self::Client => Some(Storage::App),
            Self::Engine => Some(Storage::Host),
            Self::Extensions => None,
        }
    }

    pub fn label(self) -> &'static str {
        match self {
            Self::Client => "Client",
            Self::Engine => "Engine",
            Self::Extensions => "Extensions",
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_group_has_its_heading_and_client_is_the_default() {
        const CASES: &[(PageGroup, &str)] = &[
            (PageGroup::Client, "Client"),
            (PageGroup::Engine, "Engine"),
            (PageGroup::Extensions, "Extensions"),
        ];
        for &(group, label) in CASES {
            assert_eq!(group.label(), label);
        }
        assert_eq!(PageGroup::default(), PageGroup::Client);
    }
}
