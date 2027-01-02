use crate::{Action, Placement};

#[derive(Clone, Debug, Eq, PartialEq)]
pub enum Hover<C> {
    Core(C),
    Action(Box<Action>),
}

impl<C> Hover<C> {
    pub fn compose(
        before: Vec<C>,
        actions: &[Action],
        after: Vec<C>,
    ) -> Vec<Self> {
        let declared = actions
            .iter()
            .filter(|action| action.placement == Placement::Hover)
            .cloned()
            .map(|action| Self::Action(Box::new(action)));
        before
            .into_iter()
            .map(Self::Core)
            .chain(declared)
            .chain(after.into_iter().map(Self::Core))
            .collect()
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::{ActionState, Standing};

    const MORE: &str = "more";
    const THREAD: &str = "thread";
    const CARET: &str = "caret";

    const MANIFEST: &str = r#"[
        {"id":"git.detach","placement":"hover","on":"stated","label":"Detach"},
        {"id":"git.retry","placement":"hover","on":"stated","label":"Retry"},
        {"id":"git.discard","placement":"hover","on":"stated","label":"Discard"},
        {"id":"git.import","placement":"hover","on":"owned","label":"Import"},
        {"id":"git.lock","placement":"menu","on":"stated","label":"Lock"}
    ]"#;

    fn row(
        owner: Option<&str>,
        pushed: &[&str],
        before: &[&'static str],
        after: &[&'static str],
    ) -> Vec<String> {
        let declared: Vec<Action> = Action::read_all(MANIFEST)
            .unwrap_or_default()
            .into_iter()
            .map(|action| action.of_extension("git", "Git"))
            .collect();
        let states: Vec<ActionState> = pushed
            .iter()
            .filter_map(|id| ActionState::read_all(&format!(r#"[{{"id":"{id}"}}]"#)).ok())
            .flatten()
            .collect();
        let shown = Action::resolve_all(
            &declared,
            &states,
            owner.map_or(Standing::Unowned, Standing::Owned),
        );
        Hover::compose(before.to_vec(), &shown, after.to_vec())
            .into_iter()
            .map(|item| match item {
                Hover::Core(name) => name.to_owned(),
                Hover::Action(action) => action.id.clone(),
            })
            .collect()
    }

    #[test]
    fn extension_items_sit_after_core_menu_and_before_thread_and_caret() {
        let cases = [
            (
                "worktree row has no more: discard before thread",
                row(None, &["git.discard"], &[], &[THREAD, CARET]),
                vec!["git.discard", THREAD, CARET],
            ),
            (
                "held branch: detach, no more, no thread, discard only when stated",
                row(None, &["git.detach", "git.discard"], &[], &[CARET]),
                vec!["git.detach", "git.discard", CARET],
            ),
            (
                "failed branch: retry and no discard when locked",
                row(None, &["git.retry"], &[], &[CARET]),
                vec!["git.retry", CARET],
            ),
            (
                "repo row: more, import, thread, caret",
                row(Some("git"), &[], &[MORE], &[THREAD, CARET]),
                vec![MORE, "git.import", THREAD, CARET],
            ),
            (
                "no extension items leaves core alone",
                row(None, &[], &[MORE], &[THREAD]),
                vec![MORE, THREAD],
            ),
        ];
        for (name, got, expected) in cases {
            assert_eq!(got, expected, "{name}");
        }
    }

    #[test]
    fn menu_items_never_reach_the_hover_cluster() {
        assert_eq!(row(None, &["git.lock"], &[], &[THREAD]), vec![THREAD]);
    }
}
