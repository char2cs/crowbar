use sidebar::{Row, Shown};

use super::shown_key::ShownKey;

pub(crate) struct ShownRows {
    pub(super) key: ShownKey,
    pub(crate) space: usize,
    pub(super) drawn: Option<Vec<Row>>,
    pub(crate) shown: Shown,
}

impl ShownRows {
    pub(crate) fn rows(&self) -> &[Row] {
        if let Some(drawn) = &self.drawn {
            return drawn;
        }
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
    use crate::panels::chats::visible::Closing;
    use crate::test_support::prelude::*;

    #[gpui::test]
    fn each_shown_position_reads_its_row_and_one_past_the_end_reads_none(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let (lines, present, past_the_end) = sidebar.update(cx, |this, _| {
            let project = this.data.active_project().expect("an active space");
            let shown = this
                .shown_rows(&project, Closing::default())
                .expect("its rows");
            let present = (0..shown.lines())
                .filter(|&position| shown.row_at(position).is_some())
                .count();
            (
                shown.lines(),
                present,
                shown.row_at(shown.lines()).is_some(),
            )
        });
        assert!(lines > 0);
        assert_eq!(present, lines);
        assert!(!past_the_end);
    }
}
