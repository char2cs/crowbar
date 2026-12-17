use layout::{Layout, Tab};
use protocol::{PaneId, PaneTypeId};

use crate::error::Result;

pub(crate) const SETTINGS: &str = PaneTypeId::SETTINGS;

pub(crate) fn settings_type() -> Result<PaneTypeId> {
    Ok(PaneTypeId::new(SETTINGS)?)
}

pub(crate) fn settings_of(
    layout: &Layout,
    space: &str,
) -> Option<PaneId> {
    let tabs = layout.tabs().iter().filter(|tab| tab.space() == space);
    let mut panes = tabs.flat_map(Tab::pane_ids);
    panes.find(|pane| is_settings(layout, pane))
}

pub(crate) fn is_settings(
    layout: &Layout,
    pane: &PaneId,
) -> bool {
    let found = layout.pane(pane);
    found.is_some_and(|instance| instance.type_id.is_settings())
}

#[cfg(test)]
mod tests {
    use layout::{Command, PaneInstance, SpaceId, TabId};
    use protocol::{PaneState, Params};

    use super::*;

    fn holding(
        pane: &PaneId,
        type_id: &str,
    ) -> Layout {
        let mut layout = Layout::default();
        let add = Command::AddTab {
            id: TabId(1),
            title: String::new(),
            space: SpaceId::default(),
        };
        let instance = PaneInstance {
            pane_id: pane.clone(),
            type_id: PaneTypeId::new(type_id).unwrap(),
            params: Params::default(),
            state: PaneState::default(),
        };
        let open = Command::OpenPane {
            tab: TabId(1),
            instance,
            placement: None,
        };
        layout.apply(add).unwrap();
        layout.apply(open).unwrap();
        layout
    }

    #[test]
    fn a_settings_pane_is_found_and_other_panes_are_not() {
        let pane = PaneId::new("p1").unwrap();
        let cases = [(SETTINGS, true), ("core.terminal", false)];
        for (type_id, expected) in cases {
            let layout = holding(&pane, type_id);
            assert_eq!(is_settings(&layout, &pane), expected, "{type_id}");
            assert_eq!(
                settings_of(&layout, ""),
                expected.then(|| pane.clone()),
                "{type_id}"
            );
        }
    }

    #[test]
    fn the_settings_type_carries_the_settings_name() {
        assert_eq!(settings_type().unwrap().as_str(), SETTINGS);
    }
}
