use crate::keys::Shortcut;
use crate::keys::ShortcutGroup;
use crate::schema::Action;
use crate::schema::ButtonSpec;
use crate::schema::Control;
use crate::schema::PageId;
use crate::schema::Row;
use crate::state::State;

impl State {
    pub fn row_visible(
        &self,
        row: &Row,
    ) -> bool {
        self.visibility.row(row)
    }

    pub fn block_visible(
        &self,
        index: usize,
    ) -> bool {
        self.block_visible_on(self.navigation.active(), index)
    }

    pub fn block_visible_on(
        &self,
        page: &PageId,
        index: usize,
    ) -> bool {
        self.visibility.block(page, index)
    }

    pub fn button_visible(
        &self,
        spec: &ButtonSpec,
    ) -> bool {
        let is_idle_reset =
            matches!(spec.action, Action::ResetOverrides(_)) && !self.has_custom_chords();
        self.client.meets(spec.need) && !is_idle_reset
    }

    pub fn shortcuts_on<'a>(
        &'a self,
        group: &'a ShortcutGroup,
    ) -> impl Iterator<Item = &'a Shortcut> {
        let carried = |shortcut: &&Shortcut| self.client.carries_out(&shortcut.command);
        group.shortcuts.iter().filter(carried)
    }

    fn told(
        &self,
        row: &Row,
    ) -> Option<&str> {
        let said = self.document.value(row.told_by.as_ref()?)?.as_text();
        said.filter(|said| !said.is_empty())
    }

    pub fn description<'a>(
        &'a self,
        row: &'a Row,
    ) -> Option<&'a str> {
        if let Some(said) = self.told(row) {
            return Some(said);
        }
        if self.issue(row).is_some() {
            return row
                .invalid_description
                .as_deref()
                .or(row.description.as_deref());
        }
        if let Control::Button(spec) = &row.control
            && !self.button_enabled(spec)
        {
            return spec.disabled_note.as_deref().or(row.description.as_deref());
        }
        let worded = row
            .worded
            .as_ref()
            .filter(|(rule, _)| rule.holds(&self.scope()));
        worded.map_or(row.description.as_deref(), |(_, text)| Some(text.as_str()))
    }

    pub(in crate::state) fn is_unread(
        &self,
        row: &Row,
    ) -> bool {
        row.is_host_stored() && self.document.values().get(&row.key).is_none()
    }

    pub fn row_enabled(
        &self,
        row: &Row,
    ) -> bool {
        let frozen = row.frozen.as_ref();
        !self.is_unread(row) && frozen.is_none_or(|rule| !rule.holds(&self.scope()))
    }
}

#[cfg(test)]
mod tests {
    use crate::schema::catalog::default_schema;
    use crate::schema::{Client, Condition, PageId, TitleControl};
    use crate::state::State;
    use crate::state::test_support::{custom_row, engine_row, state, write};
    use crate::values::{Snapshot, Values};

    #[test]
    fn a_frozen_row_says_why_and_takes_no_typing_while_its_condition_holds() {
        let picked = || Condition::equals("engine", "duckduckgo");
        let frozen = custom_row()
            .describe_while((picked(), "Pick Custom to change it."))
            .frozen_while(picked());
        let mut state = state();
        assert!(!state.row_enabled(&frozen), "frozen");
        assert_eq!(
            state.description(&frozen),
            Some("Pick Custom to change it.")
        );
        state.edit(&frozen, "https://a.example/?q=%s");
        assert_eq!(state.commit(&frozen), None, "the typing was refused");
        state.choose(&engine_row(), 1);
        assert!(state.row_enabled(&frozen), "free again");
        assert_eq!(state.description(&frozen), Some("Search address"));
    }

    #[test]
    fn selects_store_the_option_value_and_reveal_dependent_rows() {
        let mut state = state();
        let (engine, custom) = (engine_row(), custom_row());
        state.select_page(&PageId::from("browser"));
        assert_eq!(state.selected_index(&engine), Some(0));
        assert!(
            !state.row_visible(&custom),
            "the custom URL row waits for the custom engine"
        );
        assert_eq!(state.choose(&engine, 1), Some(write("engine", "custom")));
        assert_eq!(state.selected_index(&engine), Some(1));
        assert!(state.row_visible(&custom));
        assert_eq!(
            state.choose(&engine, 9),
            None,
            "an index past the options does nothing"
        );
    }

    fn client(shortcuts: &[&str]) -> Client {
        Client::Touch {
            shortcuts: shortcuts.iter().map(|&id| id.to_owned()).collect(),
        }
    }

    fn catalog(client: Client) -> State {
        let schema = default_schema().expect("the schema");
        let snapshot = Snapshot::new(Values::default()).on(client);
        State::new(schema, snapshot, None, chord::Primary::Control)
    }

    fn labels(state: &State) -> Vec<&str> {
        let pages = state.visible_pages().into_iter();
        pages.map(|page| state.page_label(page)).collect()
    }

    #[test]
    fn a_client_sees_the_pages_it_can_use_in_its_own_order() {
        let desktop = [
            "General",
            "Appearance",
            "Editor",
            "Terminal",
            "Files",
            "Browser",
            "Keybindings",
            "Hosts",
            "Agents",
            "Devices",
            "Active sessions",
            "All extensions",
        ];
        let phone = [
            "Agents",
            "Extensions",
            "Terminal",
            "Fonts & display",
            "General",
            "Editor",
            "Files",
            "Hosts",
            "Devices",
            "Active sessions",
        ];
        assert_eq!(labels(&catalog(Client::Desktop)), desktop);
        let mut state = catalog(client(&[]));
        assert_eq!(labels(&state), phone);
        state.follow_client(client(&["tabs.closeActive"]));
        assert!(labels(&state).contains(&"Keybindings"), "a keyboard came");
        let keys: Vec<&str> = state
            .schema()
            .shortcuts()
            .filter(|(group, shortcut)| state.shortcuts_on(group).any(|on| on == *shortcut))
            .map(|(_, shortcut)| shortcut.command())
            .collect();
        assert_eq!(keys, ["tabs.closeActive"], "only what it carries out");
    }

    #[test]
    fn a_client_is_not_offered_what_only_a_desktop_can_do() {
        let cases = [
            (Client::Desktop, [true, true], true),
            (client(&[]), [false, false], false),
        ];
        for (client, [heading, add], side) in cases {
            let state = catalog(client.clone());
            let hosts = PageId::from("hosts");
            assert_eq!(state.block_visible_on(&hosts, 0), heading, "{client:?}");
            assert!(state.block_visible_on(&hosts, 1), "{client:?}: the list");
            let agents = state.visible_page(&PageId::from("providers"));
            let button = agents.and_then(|page| match page.title_control() {
                Some(TitleControl::Button(spec)) => Some(state.button_visible(spec)),
                _ => None,
            });
            assert_eq!(button, Some(add), "{client:?}");
            let mut rows = state.schema().rows();
            let row = rows.find(|row| row.key().as_str() == "sidebarPosition");
            assert_eq!(row.map(|row| state.row_visible(row)), Some(side));
        }
    }
}
