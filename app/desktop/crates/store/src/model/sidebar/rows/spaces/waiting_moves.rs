use std::collections::HashMap;

use crate::model::live::{Entities, Placing, ThreadRecord};

pub(super) fn of(
    store: &Entities,
    space: &str,
    owners: &HashMap<String, String>,
) -> Vec<Placing> {
    let owns = |thread: &ThreadRecord| owners.values().any(|owner| owner == &thread.thread);
    let threads = store.threads.values();
    let here = threads.filter(|thread| thread.space_id == space && !owns(thread));
    let has_thread = |id: &str| store.threads.get(id).is_some();
    let waits = here.filter_map(|thread| thread.destination(&has_thread));
    let mut waiting: Vec<Placing> = waits.collect();
    waiting.sort_by_key(|placing| placing.index);
    waiting
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::store_of;

    #[test]
    fn the_threads_of_a_space_that_wait_are_listed_by_position() {
        let to = |id: &str, space: &str, order: usize| {
            format!(r#"{{"thread":"{id}","spaceId":"{space}","movingTo":{{"order":{order}}}}}"#)
        };
        let store = store_of(&[
            ("thread", "a", &to("a", "p", 2)),
            ("thread", "b", &to("b", "p", 0)),
            ("thread", "far", &to("far", "q", 1)),
            ("thread", "owner", &to("owner", "p", 1)),
            ("thread", "still", r#"{"thread":"still","spaceId":"p"}"#),
        ]);
        let owners = HashMap::from([("w".to_owned(), "owner".to_owned())]);
        let waiting = of(&store, "p", &owners);
        let rows: Vec<&str> = waiting.iter().map(|placing| placing.row.as_str()).collect();
        assert_eq!(rows, ["b", "a"]);
    }
}
