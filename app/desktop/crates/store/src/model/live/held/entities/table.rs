use std::collections::BTreeMap;

use serde::de::DeserializeOwned;
use serde_json::Value;

#[derive(Debug, Clone)]
pub(crate) struct Table<T> {
    rows: BTreeMap<String, (u64, T)>,
}

impl<T> Default for Table<T> {
    fn default() -> Self {
        Self {
            rows: BTreeMap::new(),
        }
    }
}

impl<T> Table<T> {
    pub(crate) fn put(
        &mut self,
        id: &str,
        version: u64,
        row: T,
    ) {
        let stale = self.rows.get(id).is_some_and(|(held, _)| version < *held);
        if !stale {
            self.rows.insert(id.to_owned(), (version, row));
        }
    }

    pub(crate) fn read(
        &mut self,
        (id, version): (&str, u64),
        data: Value,
    ) -> Result<(), serde_json::Error>
    where
        T: DeserializeOwned,
    {
        let row = serde_json::from_value(data)?;
        self.put(id, version, row);
        Ok(())
    }

    pub(crate) fn alter(
        &mut self,
        id: &str,
        change: impl FnOnce(&mut T),
    ) {
        if let Some((_, row)) = self.rows.get_mut(id) {
            change(row);
        }
    }

    pub(crate) fn remove(
        &mut self,
        id: &str,
    ) {
        self.rows.remove(id);
    }

    pub(crate) fn retain(
        &mut self,
        mut keep: impl FnMut(&str, &T) -> bool,
    ) {
        self.rows.retain(|id, (_, row)| keep(id, row));
    }

    pub(crate) fn void_versions(&mut self) {
        self.rows.values_mut().for_each(|(version, _)| *version = 0);
    }

    pub(crate) fn get(
        &self,
        id: &str,
    ) -> Option<&T> {
        self.rows.get(id).map(|(_, row)| row)
    }

    pub(crate) fn values(&self) -> impl Iterator<Item = &T> {
        self.rows.values().map(|(_, row)| row)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    enum Step {
        Put(&'static str, u64, &'static str),
        Void,
        Remove(&'static str),
        Forget(&'static str),
    }

    use Step::{Forget, Put, Remove, Void};

    fn values(steps: &[Step]) -> Vec<&'static str> {
        let mut table = Table::default();
        for step in steps {
            match step {
                Put(key, version, value) => table.put(key, *version, *value),
                Void => table.void_versions(),
                Remove(key) => table.remove(key),
                Forget(value) => table.retain(|_, row| row != value),
            }
        }
        let mut held: Vec<&'static str> = table.values().copied().collect();
        held.sort_unstable();
        held
    }

    type Scenario = (&'static str, Vec<Step>, Vec<&'static str>);

    fn check(cases: Vec<Scenario>) {
        for (name, steps, expected) in cases {
            assert_eq!(values(&steps), expected, "{name}");
        }
    }

    fn versions_decide_which_write_a_row_keeps() {
        check(vec![
            (
                "an older version is ignored",
                vec![Put("a", 5, "five"), Put("a", 4, "four")],
                vec!["five"],
            ),
            (
                "the same version replaces",
                vec![Put("a", 5, "five"), Put("a", 5, "again")],
                vec!["again"],
            ),
            (
                "a newer version replaces",
                vec![Put("a", 5, "five"), Put("a", 6, "six")],
                vec!["six"],
            ),
        ]);
    }

    fn a_read_holds_what_decodes_and_reports_what_does_not() {
        let mut table: Table<u32> = Table::default();
        assert!(table.read(("a", 1), Value::from(7)).is_ok());
        assert!(table.read(("b", 1), Value::from("seven")).is_err());
        assert_eq!(table.values().copied().collect::<Vec<_>>(), [7]);
    }

    fn epochs_removal_and_retention_decide_what_a_table_holds() {
        check(vec![
            (
                "a new epoch lets any version replace",
                vec![Put("a", 9, "old"), Void, Put("a", 1, "new")],
                vec!["new"],
            ),
            (
                "remove forgets a row",
                vec![Put("a", 1, "one"), Put("b", 1, "two"), Remove("a")],
                vec!["two"],
            ),
            (
                "retain forgets rows by value",
                vec![Put("a", 1, "one"), Put("b", 1, "two"), Forget("two")],
                vec!["one"],
            ),
        ]);
    }

    fn altering_changes_only_a_held_row() {
        let mut table = Table::default();
        table.put("a", 1, "one");
        table.alter("a", |row| *row = "two");
        table.alter("b", |row| *row = "three");
        assert_eq!(table.values().copied().collect::<Vec<_>>(), ["two"]);
    }

    const CASES: [fn(); 4] = [
        altering_changes_only_a_held_row,
        versions_decide_which_write_a_row_keeps,
        epochs_removal_and_retention_decide_what_a_table_holds,
        a_read_holds_what_decodes_and_reports_what_does_not,
    ];

    #[test]
    fn every_write_leaves_the_rows_it_should() {
        for case in CASES {
            case();
        }
    }
}
