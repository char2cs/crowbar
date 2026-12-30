const ROW_KEY: &str = "row:";

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum IdeOwner {
    Thread(String),
    Row { space: String, folder: String },
}

impl IdeOwner {
    #[must_use]
    pub fn parse(key: &str) -> Self {
        let row = key.strip_prefix(ROW_KEY);
        match row.and_then(|row| row.split_once(':')) {
            Some((space, folder)) => Self::Row {
                space: space.to_owned(),
                folder: folder.to_owned(),
            },
            None => Self::Thread(key.to_owned()),
        }
    }

    #[must_use]
    pub fn key(&self) -> String {
        match self {
            Self::Thread(thread) => thread.clone(),
            Self::Row { space, folder } => format!("{ROW_KEY}{space}:{folder}"),
        }
    }

    #[must_use]
    pub fn id(&self) -> &str {
        match self {
            Self::Thread(thread) => thread,
            Self::Row { folder, .. } => folder,
        }
    }

    #[must_use]
    pub fn base(&self) -> String {
        match self {
            Self::Thread(thread) => format!("/v1/threads/{thread}"),
            Self::Row { space, folder } => format!("/v1/spaces/{space}/folders/{folder}"),
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn row() -> IdeOwner {
        IdeOwner::Row {
            space: "p1".to_owned(),
            folder: "f2".to_owned(),
        }
    }

    #[test]
    fn an_owner_is_read_back_from_its_key_and_a_thread_s_key_is_its_id() {
        let cases = [
            (IdeOwner::Thread("t1".to_owned()), "t1"),
            (row(), "row:p1:f2"),
        ];
        for (owner, key) in cases {
            assert_eq!(owner.key(), key);
            assert_eq!(IdeOwner::parse(key), owner, "{key}");
        }
    }

    #[test]
    fn a_change_to_an_owner_s_files_names_its_thread_or_its_row() {
        assert_eq!(IdeOwner::parse("t1").id(), "t1");
        assert_eq!(row().id(), "f2");
    }

    #[test]
    fn each_owner_has_its_files_and_terminals_under_its_own_address() {
        let cases = [
            ("t1", "/v1/threads/t1"),
            ("row:p1:f2", "/v1/spaces/p1/folders/f2"),
        ];
        for (key, base) in cases {
            assert_eq!(IdeOwner::parse(key).base(), base);
        }
    }
}
