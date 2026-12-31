mod client;
mod engine;
mod extensions;
mod number_setting;
mod rows;
mod search_index;

pub use extensions::{ExtensionSection, ExtensionSpec, SettingKind, SettingSpec};

use crate::schema::Schema;
use crate::values::Error;

pub const AGENT_RECORDS: &str = engine::agents::AGENTS;
pub const AGENT_TOOLS: &str = engine::agents::TOOLS;
pub const AGENT_ENABLED: &str = engine::agents::ENABLED;
pub const SESSION_RECORDS: &str = engine::sessions::SESSIONS;
pub const HOST_RECORDS: &str = client::hosts::HOSTS;
pub const ADD_HOST: &str = client::hosts::ADD;
pub const DEVICE_RECORDS: &str = engine::devices::DEVICES;
pub const DEVICE_CONNECTIONS: &str = engine::devices::ALLOW;
pub const DEVICE_ADDRESS: &str = engine::devices::ADDRESS;
pub const DEVICE_LISTENING: &str = engine::devices::LISTENING;
pub const DEVICE_CONNECTIONS_ERROR: &str = engine::devices::FAILURE;
pub const KEYBINDING_OVERRIDES: &str = client::keybindings::OVERRIDES;
pub const KEYBINDING_PRESET: &str = client::keybindings::PRESET;

pub fn preset_overrides(preset: &str) -> std::collections::BTreeMap<String, String> {
    client::keybindings::preset_overrides(preset)
}

pub const EXTENSION_RECORDS: &str = extensions::EXTENSIONS;
pub const EXTENSION_SAFE_MODE: &str = extensions::SAFE_MODE;

pub fn default_schema() -> Result<Schema, Error> {
    schema_with_extensions(&[])
}

pub fn schema_with_extensions(extensions: &[ExtensionSpec]) -> Result<Schema, Error> {
    let pages = client::pages(extensions)
        .into_iter()
        .chain(engine::pages())
        .chain(extensions::pages(extensions));
    Schema::new(pages.collect())
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::ChoiceSource;
    use crate::schema::Control;
    use crate::schema::PageGroup;
    use crate::schema::Row;
    use crate::test_support::{Case, run_cases};
    use crate::values::Choice;
    use crate::values::Value;

    fn pages_come_in_rail_order() {
        let schema = default_schema().unwrap();
        let pages: Vec<(PageGroup, &str)> = schema
            .pages()
            .iter()
            .map(|page| (page.group(), page.id().as_str()))
            .collect();
        let (client, engine) = (PageGroup::Client, PageGroup::Engine);
        assert_eq!(
            pages,
            [
                (client, "general"),
                (client, "appearance"),
                (client, "editor"),
                (client, "terminal"),
                (client, "file-explorer"),
                (client, "browser"),
                (client, "keybindings"),
                (client, "hosts"),
                (engine, "providers"),
                (engine, "devices"),
                (engine, "active-sessions"),
                (PageGroup::Extensions, "extensions"),
            ]
        );
    }

    fn only_host_held_rows_follow_the_host() {
        let schema = default_schema().unwrap();
        let held: Vec<&str> = schema
            .rows()
            .filter(|row| row.is_host_stored())
            .map(|row| row.key().as_str())
            .collect();
        assert_eq!(
            held,
            [
                "defaultPermissionLevel",
                DEVICE_CONNECTIONS,
                DEVICE_LISTENING,
                DEVICE_ADDRESS,
            ]
        );
    }

    fn default_fits(row: &Row) -> bool {
        let Some(default) = &row.default else {
            return true;
        };
        match (&row.control, default) {
            (Control::Number { range, .. }, Value::Number(n)) => {
                (range.min..=range.max).contains(n)
            },
            (Control::Switch { .. }, Value::Bool(_))
            | (
                Control::Text { .. } | Control::Select { .. } | Control::Segmented { .. },
                Value::Text(_),
            )
            | (Control::TextList { .. }, Value::List(_)) => true,
            _ => false,
        }
    }

    fn every_default_matches_the_shape_its_control_stores() {
        let schema = default_schema().unwrap();
        let misfits: Vec<&str> = schema
            .rows()
            .filter(|row| !default_fits(row))
            .map(|row| row.key().as_str())
            .collect();
        assert!(misfits.is_empty(), "{misfits:?}");
    }

    fn fixed_options(row: &Row) -> Option<(&[Choice], &str)> {
        let (
            Control::Select {
                source: ChoiceSource::Fixed(choices),
                ..
            }
            | Control::Segmented {
                source: ChoiceSource::Fixed(choices),
            },
            Some(Value::Text(default)),
        ) = (&row.control, &row.default)
        else {
            return None;
        };
        Some((choices, default))
    }

    fn fixed_select_defaults_are_among_the_options() {
        let schema = default_schema().unwrap();
        let strays: Vec<&str> = schema
            .rows()
            .filter_map(|row| Some((row, fixed_options(row)?)))
            .filter(|(_, (choices, default))| !choices.iter().any(|c| c.value() == *default))
            .map(|(row, _)| row.key().as_str())
            .collect();
        assert!(strays.is_empty(), "{strays:?}");
    }

    fn every_page_icon_is_a_known_phosphor_stem() {
        let schema = default_schema().unwrap();
        let stems = [
            "gear",
            "paint-brush",
            "code-block",
            "tree-structure",
            "terminal-window",
            "globe",
            "robot",
            "pulse",
            "keyboard",
            "hard-drives",
            "device-mobile",
            "books",
        ];
        for page in schema.pages() {
            assert!(stems.contains(&page.icon.as_str()), "{}", page.icon);
        }
    }

    fn extension_pages_follow_the_overview_and_their_keys_join_the_schema() {
        let git = ExtensionSpec::new("git", "Git").setting(
            SettingSpec::new(
                "git.compactGitStatusBadges",
                "Compact Git Status Badges",
                SettingKind::Boolean,
                Value::Bool(false),
            )
            .in_section("Git View"),
        );
        let schema = schema_with_extensions(&[git]).unwrap();
        let last: Vec<&str> = schema
            .pages()
            .iter()
            .rev()
            .take(2)
            .map(|page| page.id().as_str())
            .collect();
        assert_eq!(last, ["extension-git", "extensions"]);
        let key = crate::values::Key::from("git.compactGitStatusBadges");
        assert_eq!(schema.defaults().get(&key), Some(&Value::Bool(false)));
    }

    fn the_client_group_has_no_git_page() {
        let schema = default_schema().unwrap();
        assert!(
            schema
                .pages()
                .iter()
                .all(|page| page.id().as_str() != "git")
        );
    }

    const CASES: &[Case] = &[
        ("pages come in rail order", pages_come_in_rail_order),
        (
            "extension pages follow the overview and their keys join the schema",
            extension_pages_follow_the_overview_and_their_keys_join_the_schema,
        ),
        (
            "the client group has no git page",
            the_client_group_has_no_git_page,
        ),
        (
            "only host held rows follow the host",
            only_host_held_rows_follow_the_host,
        ),
        (
            "every default matches the shape its control stores",
            every_default_matches_the_shape_its_control_stores,
        ),
        (
            "fixed select defaults are among the options",
            fixed_select_defaults_are_among_the_options,
        ),
        (
            "every page icon is a known phosphor stem",
            every_page_icon_is_a_known_phosphor_stem,
        ),
    ];

    #[test]
    fn every_scenario_holds() {
        run_cases(CASES);
    }
}
