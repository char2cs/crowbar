use sidebar::{Row, Shown};

use super::draft::Draft;
use super::line::Line;
use super::shown_key::ShownKey;

pub(crate) struct ShownRows {
    pub(super) key: ShownKey,
    pub(crate) space: usize,
    pub(crate) shown: Shown,
    pub(crate) draft: Option<Draft>,
}

impl ShownRows {
    pub(crate) fn rows(&self) -> &[Row] {
        let space = self.key.listed.get(self.space);
        space.map_or(&[], |(_, tree)| tree.rows.as_slice())
    }

    pub(crate) fn lines(&self) -> usize {
        self.shown.len() + usize::from(self.draft.is_some())
    }

    pub(crate) fn at(
        &self,
        line: usize,
    ) -> Option<Line> {
        if line >= self.lines() {
            return None;
        }
        let Some(slot) = self.draft.as_ref().map(|draft| draft.slot) else {
            return Some(Line::Row(line));
        };
        match line.cmp(&slot) {
            std::cmp::Ordering::Less => Some(Line::Row(line)),
            std::cmp::Ordering::Equal => Some(Line::Draft),
            std::cmp::Ordering::Greater => Some(Line::Row(line - 1)),
        }
    }

    pub(crate) fn line_of(
        &self,
        position: usize,
    ) -> usize {
        let before = self
            .draft
            .as_ref()
            .is_some_and(|draft| draft.slot <= position);
        position + usize::from(before)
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
    use std::rc::Rc;

    use sidebar::RowId;

    use super::*;
    use crate::test_support::prelude::*;

    fn rows_with_draft(
        sidebar: &gpui::Entity<crate::sidebar::Sidebar>,
        cx: &mut gpui::VisualTestContext,
    ) -> Rc<ShownRows> {
        sidebar.update_in(cx, |this, window, cx| {
            this.start_draft(&RowId::from("folder"), window, cx);
        });
        cx.run_until_parked();
        sidebar.update(cx, |this, _| {
            let project = this.data.active_project().expect("an active space");
            this.shown_rows(&project, HashSet::new()).expect("its rows")
        })
    }

    #[gpui::test]
    fn a_draft_takes_a_line_of_its_own_below_its_owners_children(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let shown = rows_with_draft(&sidebar, cx);
        let draft = shown.draft.as_ref().expect("a draft under the folder");
        assert_eq!(shown.rows()[draft.owner].id, RowId::from("folder"));
        assert_eq!(shown.lines(), shown.shown.len() + 1, "one line more");
        assert_eq!(shown.at(draft.slot), Some(Line::Draft));
        assert_eq!(shown.at(draft.slot - 1), Some(Line::Row(draft.slot - 1)));
        assert_eq!(shown.at(draft.slot + 1), None, "the draft closes the list");
    }

    #[gpui::test]
    fn rows_after_the_draft_sit_one_line_lower(cx: &mut TestAppContext) {
        let (_, sidebar, cx) = open(cx, DemoShell::rich());
        let shown = rows_with_draft(&sidebar, cx);
        let slot = shown.draft.as_ref().expect("a draft").slot;
        assert_eq!(shown.line_of(slot - 1), slot - 1);
        assert_eq!(shown.line_of(slot), slot + 1);
        assert!(shown.row_at(slot - 1).is_some(), "the row before it");
    }
}
