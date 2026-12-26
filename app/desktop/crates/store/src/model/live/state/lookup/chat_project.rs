use crate::model::live::state::State;

pub(crate) fn of(
    state: &State,
    chat: &str,
) -> Option<String> {
    state
        .hosts
        .iter()
        .find_map(|slot| slot.store.threads.get(chat))
        .map(|record| record.space_id.clone())
        .filter(|project| !project.is_empty())
}

#[cfg(test)]
mod tests {
    use super::*;
    use daemonapi::Frame;

    use crate::test_support::state;

    #[test]
    fn a_loaded_chat_names_its_project_and_an_unknown_or_unowned_one_none() {
        let (mut state, _) = state();
        let entity = |id: &str, data: &str| {
            let frame = format!(
                r#"{{"t":"entity","scope":"space:p1","kind":"thread","id":"{id}","v":9,"data":{data}}}"#
            );
            Frame::decode(&frame).unwrap()
        };
        state.apply("local", entity("a", r#"{"thread":"a","spaceId":"p1"}"#));
        state.apply("local", entity("b", r#"{"thread":"b"}"#));
        assert_eq!(of(&state, "a").as_deref(), Some("p1"));
        assert_eq!(of(&state, "b"), None);
        assert_eq!(of(&state, "gone"), None);
    }
}
