use sidebar::ProjectId;

use crate::model::live::fleet::host_stream::scope::scope_wire::space_of;
use crate::model::live::state::State;
use crate::model::sidebar::reads::active_project;

pub(crate) fn shown_first<'a>(
    state: &State,
    scopes: impl Iterator<Item = &'a String>,
) -> Vec<&'a String> {
    let shown = active_project(state);
    let shown = shown.as_ref().map(ProjectId::as_str);
    let mut scopes: Vec<_> = scopes.collect();
    scopes.sort_by_key(|scope| space_of(scope).is_some_and(|space| Some(space) != shown));
    scopes
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::state;

    #[test]
    fn only_the_trees_of_other_spaces_wait_for_the_one_that_is_shown() {
        let (state, _) = state();
        let asked = ["files:c", "operations", "space:a", "space:p", "space:z"].map(str::to_owned);
        assert_eq!(
            shown_first(&state, asked.iter()),
            ["files:c", "operations", "space:p", "space:a", "space:z"]
        );
    }
}
