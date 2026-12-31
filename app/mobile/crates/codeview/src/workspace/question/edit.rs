#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub(crate) enum Edit {
    Cut,
    Copy,
    Paste,
    SelectAll,
}

impl Edit {
    const ALL: [Self; 4] = [Self::Cut, Self::Copy, Self::Paste, Self::SelectAll];

    pub(crate) fn of_id(id: &str) -> Option<Self> {
        Self::ALL.into_iter().find(|edit| edit.words().0 == id)
    }

    pub(crate) const fn words(self) -> (&'static str, &'static str) {
        match self {
            Self::Cut => ("cut", "Cut"),
            Self::Copy => ("copy", "Copy"),
            Self::Paste => ("paste", "Paste"),
            Self::SelectAll => ("select-all", "Select All"),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn every_edit_is_found_by_its_own_name() {
        for edit in Edit::ALL {
            assert_eq!(Edit::of_id(edit.words().0), Some(edit));
        }
        assert_eq!(Edit::of_id("elsewhere"), None);
    }
}
