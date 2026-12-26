use sidebar::Row;

use crate::panels::chats::Listed;

pub(crate) struct ListedSpace {
    pub(super) listed: Listed,
    pub(super) at: usize,
}

impl ListedSpace {
    pub(crate) fn rows(&self) -> &[Row] {
        let space = self.listed.get(self.at);
        space.map_or(&[], |(_, tree)| tree.rows.as_slice())
    }
}

#[cfg(test)]
mod tests {
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn the_active_space_reads_its_own_rows(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let rows = sidebar.update(cx, |this, _| {
            let space = this.active_listed().expect("an active space");
            space.rows().len()
        });
        assert!(rows > 0, "the space has rows");
    }
}
