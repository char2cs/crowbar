use std::collections::{BTreeMap, BTreeSet};
use std::sync::Arc;

use crate::keys::ChordCapture;
use crate::schema::Client;
use crate::schema::PageId;
use crate::schema::Schema;
use crate::schema::Scope;
use crate::state::display::Navigation;
use crate::state::display::Visibility;
use crate::state::edit::Document;
use crate::values::Choice;
use crate::values::EngineHost;
use crate::values::Snapshot;
use chord::Primary;

mod agents_follow;
mod display;
mod edit;
pub(crate) mod records;
mod schema_follow;
mod shortcuts;
#[cfg(test)]
pub(crate) mod test_support;

pub use display::RailMove;
pub use edit::Effect;
pub use edit::Prompt;

#[derive(Debug, Clone)]
pub struct State {
    schema: Schema,
    document: Document,
    capabilities: BTreeSet<String>,
    choices: BTreeMap<String, Arc<[Choice]>>,
    engine_hosts: Vec<EngineHost>,
    engine_chosen: String,
    navigation: Navigation,
    query: String,
    agents: Vec<String>,
    visibility: Visibility,
    capture: ChordCapture,
    prompt: Option<Prompt>,
    primary: Primary,
    client: Client,
}

impl State {
    pub fn new(
        schema: Schema,
        snapshot: Snapshot,
        page: Option<&PageId>,
        primary: Primary,
    ) -> Self {
        let document = Document::new(snapshot.values, schema.defaults().clone());
        let mut state = Self {
            document,
            capabilities: snapshot.capabilities,
            client: snapshot.client,
            choices: snapshot.choices,
            engine_hosts: snapshot.engine_hosts,
            engine_chosen: snapshot.engine_host,
            navigation: Navigation::new(page.cloned().unwrap_or_else(|| PageId::new(""))),
            query: String::new(),
            agents: Vec::new(),
            visibility: Visibility::default(),
            capture: ChordCapture::default(),
            prompt: None,
            primary,
            schema,
        };
        state.refresh();
        state
    }

    fn scope(&self) -> Scope<'_> {
        Scope {
            values: self.document.values(),
            defaults: self.document.defaults(),
            capabilities: &self.capabilities,
            client: &self.client,
        }
    }

    fn refresh(&mut self) {
        self.visibility =
            Visibility::compute(&self.schema, &self.scope(), &self.query, &self.agents);
        let visible: Vec<&PageId> = self.visibility.pages().iter().collect();
        self.navigation.reconcile(&visible);
        if self.query.trim().is_empty() {
            return;
        }
        if let Some(&first) = visible.first() {
            self.navigation.select(first, &visible);
        }
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::Page;
    use crate::schema::PageId;
    use crate::state::test_support::{schema, size_row, state};
    use crate::values::Snapshot;
    use chord::Primary;

    #[test]
    fn opens_on_the_requested_page_or_the_first() {
        assert_eq!(state().page().map(Page::label), Some("Appearance"));
        let deep = State::new(
            schema(),
            Snapshot::default(),
            Some(&PageId::from("browser")),
            Primary::Control,
        );
        assert_eq!(deep.page().map(Page::label), Some("Browser"));
        let unknown = State::new(
            schema(),
            Snapshot::default(),
            Some(&PageId::from("nope")),
            Primary::Control,
        );
        assert_eq!(
            unknown.page().map(Page::label),
            Some("Appearance"),
            "an unknown deep link falls back to the first page"
        );
    }

    #[test]
    fn revert_drops_the_draft() {
        let mut state = state();
        let row = size_row();
        state.edit(&row, "12");
        state.revert(&row);
        assert!(!state.is_dirty(&row));
        assert_eq!(state.field_text(&row), "15");
    }
}
