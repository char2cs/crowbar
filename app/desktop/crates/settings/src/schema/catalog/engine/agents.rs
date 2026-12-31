use crate::schema::Action;
use crate::schema::ButtonSpec;
use crate::schema::CardSource;
use crate::schema::Column;
use crate::schema::Control;
use crate::schema::ControlWidth;
use crate::schema::Heading;
use crate::schema::ListBlock;
use crate::schema::Need;
use crate::schema::Page;
use crate::schema::Row;
use crate::schema::Section;
use crate::schema::TitleControl;
use crate::schema::catalog::rows::row;
use crate::values::Value;

const PLACE_ON_TOUCH: u8 = 0;

pub(in crate::schema::catalog) const AGENTS: &str = "agents";
pub(in crate::schema::catalog) const TOOLS: &str = "mcp";
pub(in crate::schema::catalog) const ENABLED: &str = "enabled";

const NOTE: &str = "New chats open with the first agent. Drag to reorder. Tools lets an agent read your workspaces and leave review comments.";
const LOADING: &str = "Loading agents…";
const FAILED: &str = "Crowbar could not load the agent list — it could not reach the daemon.";

pub(super) fn page() -> Page {
    Page::new("providers", "Agents", "robot")
        .on_touch((PLACE_ON_TOUCH, "Agents"))
        .indexed(crate::schema::catalog::search_index::entries(
            crate::schema::catalog::search_index::AGENTS,
        ))
        .titled_with(TitleControl::Button(Box::new(add())))
        .informed_by(CardSource::Agents)
        .block(Heading::new(NOTE))
        .block(
            ListBlock::new(AGENTS, "No agents available.")
                .column(Column::new(TOOLS, "Tools"))
                .column(Column::new(ENABLED, "Enabled"))
                .states(LOADING, FAILED),
        )
        .block(
            Section::new("New chats")
                .row(permission())
                .row(presentation()),
        )
}

fn add() -> ButtonSpec {
    ButtonSpec::new("Add agent…", Action::backend("agents.uploadDescriptor")).needing(Need::Files)
}

fn permission() -> Row {
    let levels = Control::select(
        &[
            ("guarded", "Guarded"),
            ("trusted", "Trusted"),
            ("full-auto", "Full Auto"),
        ],
        ControlWidth::Default,
    );
    Row::new("defaultPermissionLevel", "Permission level", levels)
        .describe("How much of a new chat's tool-call approval is answered automatically.")
        .host_stored()
}

fn presentation() -> Row {
    row(
        ("chatIsDefaultPresentation", "Open in chat view"),
        "Start on Chat rather than Terminal. Both stay in every chat.",
        Control::switch(),
        Value::Bool(true),
    )
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::Block;

    #[test]
    fn the_page_notes_lists_the_agents_and_ends_with_what_a_new_chat_starts_with() {
        let page = page();
        let [
            Block::Heading(note),
            Block::List(list),
            Block::Section(chats),
        ] = page.blocks()
        else {
            panic!(
                "a note, the agents, then the new chats: {:?}",
                page.blocks()
            );
        };
        assert_eq!(note.description(), NOTE);
        let columns: Vec<&str> = list.columns().iter().map(Column::label).collect();
        assert_eq!((list.source(), columns), (AGENTS, vec!["Tools", "Enabled"]));
        assert_eq!(chats.title(), "New chats");
        let keys: Vec<&str> = page.rows().map(|row| row.key().as_str()).collect();
        assert_eq!(
            keys,
            ["defaultPermissionLevel", "chatIsDefaultPresentation"]
        );
        let Some(TitleControl::Button(add)) = page.title_control() else {
            panic!("the title holds the add button");
        };
        assert_eq!(add.label(), "Add agent…");
        assert_eq!(page.cards(), Some(&CardSource::Agents));
    }

    const CASES: &[&str] = &[
        "reorder",
        "default",
        "tools",
        "enabled",
        "add agent",
        "upload",
        "custom",
        "remove",
        "command-line tools",
        "installed",
        "not found",
        "descriptors",
        "blocked",
        "new chats",
        "permission level",
        "full auto",
        "open in chat view",
        "chat by default",
    ];

    #[test]
    fn a_search_finds_the_page_by_every_word_on_it() {
        let snapshot = crate::Snapshot::default();
        let schema = crate::default_schema().unwrap();
        let mut state = crate::State::new(schema, snapshot, None, chord::Primary::Control);
        for query in CASES {
            state.set_query(query);
            let found = state.visible_pages();
            let found = found.iter().any(|page| page.id().as_str() == "providers");
            assert!(found, "{query}");
        }
    }

    #[test]
    fn the_daemon_owned_permission_level_offers_no_reset() {
        let schema = crate::default_schema().unwrap();
        let mut state = crate::State::new(
            schema,
            crate::Snapshot::default(),
            None,
            chord::Primary::Control,
        );
        let level = permission();
        assert_eq!(state.choose(&level, 2), None, "not read from the host yet");
        state.remote_changed(level.key(), Value::Text("guarded".into()));
        assert!(state.choose(&level, 2).is_some());
        state.acknowledged(level.key());
        assert!(!state.resettable(&level));
    }
}
