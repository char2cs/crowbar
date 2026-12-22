use crate::extensions::runtime::follow::change_feed::change::Change;

#[derive(Debug)]
pub(crate) enum Stage {
    Unread(Vec<Change>),
    Reading(Vec<Change>),
    Live,
}

impl Default for Stage {
    fn default() -> Self {
        Self::Unread(Vec::new())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_registry_starts_unread_with_nothing_held() {
        assert!(matches!(Stage::default(), Stage::Unread(held) if held.is_empty()));
    }
}
