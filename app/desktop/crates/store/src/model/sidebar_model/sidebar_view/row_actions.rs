use sidebar::{MoveTarget, RowActions, RowId};

use crate::sidebar_model::reads;
use crate::sidebar_model::reads::files as files_reads;
use crate::sidebar_model::sidebar_view::SidebarView;

impl RowActions for SidebarView {
    fn move_targets(
        &self,
        row: &RowId,
    ) -> Vec<MoveTarget> {
        self.hub.read(|state| reads::move_targets(state, row))
    }

    fn serves(
        &self,
        command: &sidebar::Command,
    ) -> bool {
        files_reads::shown(command)
    }
}

#[cfg(test)]
mod tests {
    use std::sync::Arc;

    use sidebar::{Command, RowActions as _, RowId};

    use crate::live::{Hub, SettingsSlot};
    use crate::sidebar_model::sidebar_view::SidebarView;
    use crate::test_support::state;

    #[test]
    fn the_view_serves_what_the_files_reads_serve_and_offers_no_move_for_an_unknown_row() {
        let (state, _) = state();
        let view = SidebarView::new(Hub::new(state, Arc::new(|| {})), SettingsSlot::default());
        assert!(view.serves(&Command::OpenSettings));
        assert_eq!(view.move_targets(&RowId::from("nowhere")), []);
    }
}
