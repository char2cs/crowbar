use crate::state::State;
use crate::state::records::Record;
use crate::state::records::Records;

impl State {
    pub fn follow_agents(
        &mut self,
        listed: &Records,
    ) {
        let agents: Vec<String> = match listed {
            Records::Ready(agents) => agents
                .iter()
                .map(Record::title)
                .map(str::to_owned)
                .collect(),
            Records::Loading | Records::Failed => Vec::new(),
        };
        if self.agents == agents {
            return;
        }
        self.agents = agents;
        self.refresh();
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::Page;
    use crate::schema::catalog::default_schema;
    use crate::values::Snapshot;
    use chord::Primary;

    fn found(state: &State) -> Vec<&str> {
        state.visible_pages().into_iter().map(Page::label).collect()
    }

    #[test]
    fn a_search_finds_the_agents_page_by_the_name_of_every_listed_agent() {
        let schema = default_schema().unwrap();
        let mut state = State::new(schema, Snapshot::default(), None, Primary::Control);
        state.set_query("zyx coder");
        assert_eq!(found(&state), [""; 0]);
        let listed = [("claude", "Claude Code"), ("mine", "Zyx Coder")];
        let listed = listed.map(|(id, title)| Record::new(id, title));
        state.follow_agents(&Records::Ready(listed.into()));
        assert_eq!(found(&state), ["Agents"], "the list came after the query");
        assert!(state.block_visible(1), "the list itself shows");
        for query in ["claude", "Zyx", "coder tools"] {
            state.set_query(query);
            assert_eq!(found(&state), ["Agents"], "{query}");
        }
        state.follow_agents(&Records::Loading);
        assert_eq!(found(&state), [""; 0]);
    }
}
