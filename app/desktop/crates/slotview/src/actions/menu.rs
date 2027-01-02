use crate::{Action, Placement};

const BEFORE: &str = "before:";

#[derive(Clone, Debug, Eq, PartialEq)]
pub enum Menu<C> {
    Core(C),
    Separator,
    Action(Box<Action>),
    Submenu {
        header: Box<Action>,
        children: Vec<Action>,
    },
}

impl<C> Menu<C> {
    pub fn compose(
        core: Vec<C>,
        actions: &[Action],
        key: impl Fn(&C) -> &str,
    ) -> Vec<Self> {
        let has_core = !core.is_empty();
        let (mut placed, mut pending) = (Vec::new(), Self::items(actions));
        for entry in core {
            let (before, rest): (Vec<Self>, Vec<Self>) = pending
                .into_iter()
                .partition(|item| item.placed_before() == Some(key(&entry)));
            placed.extend(before);
            placed.push(Self::Core(entry));
            pending = rest;
        }
        if has_core && !pending.is_empty() {
            placed.push(Self::Separator);
        }
        placed.extend(pending);
        placed
    }

    fn items(actions: &[Action]) -> Vec<Self> {
        let menu: Vec<&Action> = actions
            .iter()
            .filter(|action| action.placement == Placement::Menu)
            .collect();
        menu.iter()
            .filter(|action| action.parent.is_none())
            .map(|header| Self::group(header, &menu))
            .collect()
    }

    fn group(
        header: &Action,
        menu: &[&Action],
    ) -> Self {
        let children: Vec<Action> = menu
            .iter()
            .filter(|child| child.parent.as_deref() == Some(header.id.as_str()))
            .map(|child| (*child).clone())
            .collect();
        if children.is_empty() {
            return Self::Action(Box::new(header.clone()));
        }
        Self::Submenu {
            header: Box::new(header.clone()),
            children,
        }
    }

    fn placed_before(&self) -> Option<&str> {
        let order = match self {
            Self::Action(action) => action.order.as_deref(),
            Self::Submenu { header, .. } => header.order.as_deref(),
            Self::Core(_) | Self::Separator => None,
        };
        order?.strip_prefix(BEFORE)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::{ActionState, Standing};

    const ROW_MENU: &[&str] = &["rename", "new-folder", "move-to", "separator", "kill"];

    const REPO_ITEMS: &[&str] = &[
        "git.lock",
        "git.import-branches",
        "git.more",
        "git.pull",
        "git.push",
    ];

    const MANIFEST: &str = r#"[
        {"id":"git.lock","placement":"menu","on":"stated","label":"Lock"},
        {"id":"git.unlock","placement":"menu","on":"stated","label":"Unlock"},
        {"id":"git.import-branches","placement":"menu","on":"owned","label":"Import branches"},
        {"id":"git.import-repo","placement":"menu","on":"always","label":"Import a Repo…","order":"before:new-folder"},
        {"id":"git.more","placement":"menu","on":"always","label":"More"},
        {"id":"git.pull","placement":"menu","on":"always","label":"Pull","parent":"git.more"},
        {"id":"git.push","placement":"menu","on":"always","label":"Push","parent":"git.more"},
        {"id":"git.import","placement":"hover","on":"always","label":"Import"}
    ]"#;

    fn declared() -> Vec<Action> {
        Action::read_all(MANIFEST)
            .unwrap_or_default()
            .into_iter()
            .map(|action| action.of_extension("git", "Git"))
            .collect()
    }

    fn state(id: &str) -> ActionState {
        ActionState::read_all(&format!(r#"[{{"id":"{id}"}}]"#))
            .unwrap_or_default()
            .remove(0)
    }

    fn compose(
        core: &[&'static str],
        owner: Option<&str>,
        pushed: &[&str],
        keep: &[&str],
    ) -> Vec<String> {
        let states: Vec<ActionState> = pushed.iter().map(|id| state(id)).collect();
        let shown: Vec<Action> = Action::resolve_all(
            &declared(),
            &states,
            owner.map_or(Standing::Unowned, Standing::Owned),
        )
        .into_iter()
        .filter(|action| keep.contains(&action.id.as_str()))
        .collect();
        Menu::compose(core.to_vec(), &shown, |entry| entry)
            .into_iter()
            .map(|entry| match entry {
                Menu::Core(name) => name.to_owned(),
                Menu::Separator => "---".to_owned(),
                Menu::Action(action) => action.id,
                Menu::Submenu { header, children } => {
                    let ids: Vec<String> = children.into_iter().map(|child| child.id).collect();
                    format!("{}[{}]", header.id, ids.join(","))
                },
            })
            .collect()
    }

    #[test]
    fn core_comes_first_then_a_separator_then_the_extension_items() {
        let cases = [
            (
                "row menu",
                compose(ROW_MENU, None, &["git.lock"], &["git.lock"]),
                [ROW_MENU, &["---", "git.lock"]].concat(),
            ),
            (
                "repo row keeps manifest order",
                compose(&["rename"], Some("git"), &["git.lock"], REPO_ITEMS),
                vec![
                    "rename",
                    "---",
                    "git.lock",
                    "git.import-branches",
                    "git.more[git.pull,git.push]",
                ],
            ),
            (
                "no extension items, no separator",
                compose(&["rename"], None, &[], &["git.lock"]),
                vec!["rename"],
            ),
            (
                "no core entries, no leading separator",
                compose(&[], None, &["git.unlock"], &["git.unlock"]),
                vec!["git.unlock"],
            ),
        ];
        for (name, got, expected) in cases {
            assert_eq!(got, expected, "{name}");
        }
    }

    #[test]
    fn an_item_ordered_before_a_core_entry_sits_among_core_entries() {
        let space = ["rename", "new-folder", "delete"];
        let got = compose(&space, None, &[], &["git.import-repo", "git.lock"]);
        assert_eq!(got, ["rename", "git.import-repo", "new-folder", "delete"]);
    }

    #[test]
    fn a_child_of_a_missing_parent_is_dropped_and_hover_items_are_ignored() {
        let got = compose(&["rename"], None, &[], &["git.pull", "git.import"]);
        assert_eq!(got, ["rename"]);
    }
}
