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
