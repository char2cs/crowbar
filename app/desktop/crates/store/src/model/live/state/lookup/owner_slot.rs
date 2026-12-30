use daemonapi::IdeOwner;

use crate::model::live::held::HostSlot;
use crate::model::live::state::State;

pub(crate) fn of<'a>(
    state: &'a State,
    owner: &str,
) -> Option<&'a HostSlot> {
    let owner = IdeOwner::parse(owner);
    state.hosts.iter().find(|slot| slot.holds(&owner))
}

pub(crate) fn workspace_of(
    state: &State,
    owner: &str,
) -> Option<String> {
    let slot = of(state, owner)?;
    let thread = match IdeOwner::parse(owner) {
        IdeOwner::Thread(thread) => slot.store.threads.get(&thread)?,
        IdeOwner::Row { folder, .. } => return Some(folder),
    };
    Some(thread.thread.clone())
}

pub(crate) fn thread_of(owner: &str) -> Option<&str> {
    let thread = matches!(IdeOwner::parse(owner), IdeOwner::Thread(_));
    thread.then_some(owner)
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::test_support::{seed_row, state};

    #[test]
    fn a_row_is_a_workspace_of_its_own() {
        let (mut state, _) = state();
        seed_row(&mut state, ("r", ""));
        assert_eq!(workspace_of(&state, "row:p:r").as_deref(), Some("r"));
        assert_eq!(workspace_of(&state, "row:p:gone"), None);
        assert_eq!(thread_of("row:p:r"), None);
        assert_eq!(thread_of("hc"), Some("hc"));
    }

    #[test]
    fn a_thread_and_a_row_of_its_space_are_held_and_nothing_else_is() {
        let (mut state, _) = state();
        seed_row(&mut state, ("r", ""));
        let cases = [
            ("hc", true),
            ("row:p:r", true),
            ("gone", false),
            ("row:p:gone", false),
            ("row:other:r", false),
            ("r", false),
        ];
        for (owner, held) in cases {
            assert_eq!(of(&state, owner).is_some(), held, "{owner}");
        }
    }
}
