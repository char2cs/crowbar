use sidebar::{Row, Shown};

use super::shown_key::ShownKey;

pub(crate) struct ShownRows {
    pub(super) key: ShownKey,
    pub(crate) space: usize,
    pub(crate) shown: Shown,
}

impl ShownRows {
    pub(crate) fn rows(&self) -> &[Row] {
        let space = self.key.listed.get(self.space);
        space.map_or(&[], |(_, tree)| tree.rows.as_slice())
    }

    pub(crate) fn lines(&self) -> usize {
        self.shown.len()
    }

    pub(crate) fn row_at(
        &self,
        position: usize,
    ) -> Option<&Row> {
        self.rows().get(self.shown.index(position)?)
    }
}

#[cfg(test)]
mod tests {
    use std::collections::HashSet;

    use crate::test_support::prelude::*;

    #[gpui::test]
    fn each_shown_position_reads_its_row_and_one_past_the_end_reads_none(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        sidebar.update(cx, |this, _| {
            let project = this.data.active_project().expect("an active space");
            let shown = this.shown_rows(&project, HashSet::new()).expect("its rows");
            assert!(shown.lines() > 0);
            for position in 0..shown.lines() {
                assert!(shown.row_at(position).is_some(), "position {position}");
            }
            assert!(shown.row_at(shown.lines()).is_none());
        });
    }
}
