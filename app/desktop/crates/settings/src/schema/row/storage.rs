use crate::schema::control::Control;
use crate::schema::row::Row;

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum Storage {
    App,
    Host,
}

impl Row {
    #[must_use]
    pub(crate) fn host_stored(mut self) -> Self {
        self.host_stored = true;
        self
    }

    pub fn is_host_stored(&self) -> bool {
        self.host_stored
    }

    pub(crate) fn stored_in(&self) -> Option<Storage> {
        if matches!(self.control, Control::Button(_)) {
            return None;
        }
        if self.host_stored {
            return Some(Storage::Host);
        }
        Some(Storage::App)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_row_follows_the_host_only_once_told_to() {
        let row = Row::new("level", "Level", Control::switch());
        assert!(!row.is_host_stored());
        assert_eq!(row.stored_in(), Some(Storage::App));
        let held = row.host_stored();
        assert!(held.is_host_stored());
        assert_eq!(held.stored_in(), Some(Storage::Host));
    }
}
