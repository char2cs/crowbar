use crate::extensions::runtime::follow::change_feed::change::Change;

#[derive(Debug)]
pub(crate) enum Stage {
    Reading(Vec<Change>),
    Live,
}

impl Default for Stage {
    fn default() -> Self {
        Self::Reading(Vec::new())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_registry_starts_by_reading_with_nothing_held() {
        assert!(matches!(Stage::default(), Stage::Reading(held) if held.is_empty()));
    }
}
