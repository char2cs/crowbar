use settings::{PageId, ShownReview};

#[derive(Debug, Clone, PartialEq, Eq)]
pub(in crate::phone::panel::settings) enum Place {
    Page(PageId),
    Permissions(String),
    Review {
        extension: String,
        shown: ShownReview,
    },
}

impl Place {
    pub(in crate::phone::panel::settings) fn id(&self) -> String {
        match self {
            Self::Page(page) => page.to_string(),
            Self::Permissions(extension) => format!("permissions:{extension}"),
            Self::Review { extension, .. } => format!("review:{extension}"),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn each_place_of_an_extension_has_an_id_of_its_own() {
        let page = Place::Page(PageId::of_extension("git"));
        let permissions = Place::Permissions("git".into());
        assert_ne!(page.id(), permissions.id());
        assert_ne!(permissions.id(), Place::Permissions("notes".into()).id());
    }
}
