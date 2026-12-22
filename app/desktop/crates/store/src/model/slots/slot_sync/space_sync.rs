use crate::slots::slot_sync::change::Change;

#[derive(Debug)]
pub(crate) enum SpaceSync {
    Reading(Vec<Change>),
    Live,
    Unread,
}

impl Default for SpaceSync {
    fn default() -> Self {
        Self::Reading(Vec::new())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_space_starts_by_reading_with_nothing_held() {
        assert!(matches!(SpaceSync::default(), SpaceSync::Reading(held) if held.is_empty()));
    }
}
