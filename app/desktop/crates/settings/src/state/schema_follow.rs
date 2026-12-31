use crate::schema::Client;
use crate::schema::Schema;
use crate::state::State;

impl State {
    pub fn follow_schema(
        &mut self,
        schema: Schema,
    ) {
        self.document.defaults = schema.defaults().clone();
        self.schema = schema;
        self.refresh();
    }

    pub fn follow_client(
        &mut self,
        client: Client,
    ) {
        self.client = client;
        self.refresh();
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use crate::schema::PageId;
    use crate::schema::catalog::{ExtensionSpec, default_schema, schema_with_extensions};
    use crate::values::Snapshot;
    use chord::Primary;

    fn pages(state: &State) -> Vec<String> {
        state
            .schema
            .pages()
            .iter()
            .map(|page| page.id().as_str().to_owned())
            .collect()
    }

    #[test]
    fn a_new_schema_adds_the_extension_pages_and_keeps_the_open_page() {
        let mut state = State::new(
            default_schema().unwrap(),
            Snapshot::default(),
            Some(&PageId::from("browser")),
            Primary::Control,
        );
        let specs = [ExtensionSpec::new("dw", "Workflows")];
        state.follow_schema(schema_with_extensions(&specs).unwrap());
        assert!(pages(&state).contains(&"extension-dw".to_owned()));
        assert_eq!(state.page().map(|page| page.id().as_str()), Some("browser"));
    }

    #[test]
    fn an_open_extension_that_is_gone_gives_way_to_the_list_it_was_in() {
        let git = || ExtensionSpec::new("git", "Git");
        let dw = ExtensionSpec::new("dw", "Workflows");
        for left in [vec![git()], Vec::new()] {
            let mut state = State::new(
                schema_with_extensions(&[git(), dw.clone()]).unwrap(),
                Snapshot::default(),
                Some(&PageId::from("extension-dw")),
                Primary::Control,
            );
            state.follow_schema(schema_with_extensions(&left).unwrap());
            assert!(!pages(&state).contains(&"extension-dw".to_owned()));
            let open = state.page().map(|page| page.id().as_str());
            assert_eq!(open, Some("extensions"), "{left:?}");
        }
    }
}
