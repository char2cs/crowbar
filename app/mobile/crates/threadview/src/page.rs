pub(crate) mod line;
pub(crate) mod outline;
pub(crate) mod place;
pub(crate) mod roster;
pub(crate) mod search;
pub(crate) mod slip;
pub(crate) mod tally;

use std::rc::Rc;

use sidebar::{ProjectTree, Row, RowId};
use ui::Extents;

use crate::page::line::Line;

pub(crate) struct Page {
    pub(crate) tree: Rc<ProjectTree>,
    pub(crate) lines: Vec<Line>,
    pub(crate) extents: Extents,
    scale: f32,
}

impl Page {
    pub(crate) fn new(
        tree: Rc<ProjectTree>,
        lines: Vec<Line>,
        scale: f32,
    ) -> Self {
        let ends = lines.iter().scan(0.0, |end, line| {
            *end += line.height() * scale;
            Some(*end)
        });
        let tops: Vec<f32> = std::iter::once(0.0).chain(ends).collect();
        Self {
            tree,
            lines,
            extents: Extents::Stacked(tops.into()),
            scale,
        }
    }

    pub(crate) fn is_at(
        &self,
        scale: f32,
    ) -> bool {
        (self.scale - scale).abs() < f32::EPSILON
    }

    pub(crate) fn is_heading(
        &self,
        row: &RowId,
    ) -> bool {
        let headings = self
            .lines
            .iter()
            .filter(|line| matches!(line, Line::Heading { .. }));
        headings
            .filter_map(|line| self.row_of(line))
            .any(|heading| &heading.id == row)
    }

    pub(crate) fn last_row(&self) -> Option<&Row> {
        let rows = || self.lines.iter().filter_map(|line| self.row_of(line));
        let top = rows().map(|row| row.depth).min()?;
        rows().rfind(|row| row.depth == top)
    }

    pub(crate) fn row_of(
        &self,
        line: &Line,
    ) -> Option<&Row> {
        self.tree.rows.get(line.row()?)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn a_page_is_as_high_as_its_lines_at_the_chosen_size() {
        let lines = || vec![Line::Heading { at: 0 }, Line::Note("None.".to_owned())];
        let height: f32 = lines().iter().map(Line::height).sum();
        for scale in [1.0, 2.0] {
            let page = Page::new(Rc::default(), lines(), scale);
            assert_eq!(page.extents.count(), 2);
            assert!((page.extents.height() - height * scale).abs() < f32::EPSILON);
        }
    }
}
