pub(crate) mod hit;
pub(crate) mod leaving;
pub(crate) mod marks;
pub(crate) mod plain;
pub(crate) mod rows;
pub(crate) mod turning;

use std::ops::Range;
use std::rc::Rc;

use gpui::{
    AnyElement, App, Context, Div, IntoElement, ParentElement, Styled, WeakEntity, div, px,
};
use sheet::ElementState;

use crate::look::Look;
use crate::look::sights::Sights;
use crate::page::Page;
use crate::page::line::Line;
use crate::view::View;
use crate::view::draw::nothing;
use crate::view::draw::rowset::marks::Marks;
use crate::view::spot::Spot;

pub(crate) struct Rowset {
    spot: Spot,
    page: Rc<Page>,
    look: Look,
    sights: Sights,
    view: WeakEntity<View>,
    marks: Option<Marks>,
}

impl Rowset {
    pub(crate) fn new(
        at: (Spot, Rc<Page>),
        look: &Look,
        sights: &Sights,
        view: WeakEntity<View>,
    ) -> Self {
        let (spot, page) = at;
        Self {
            spot,
            page,
            look: look.clone(),
            sights: sights.clone(),
            view,
            marks: None,
        }
    }

    #[must_use]
    pub(crate) fn marked(
        mut self,
        marks: Marks,
    ) -> Self {
        self.marks = Some(marks);
        self
    }

    pub(crate) fn whole(&self) -> Div {
        div().children(self.built(0..self.page.lines.len()))
    }

    pub(crate) fn built(
        &self,
        range: Range<usize>,
    ) -> Vec<AnyElement> {
        let lines = self.page.lines.get(range.clone()).unwrap_or_default();
        lines
            .iter()
            .zip(range)
            .map(|(line, at)| {
                let height = px(self.page.heights.get(at).copied().unwrap_or_default());
                let drawn = self.drawn(at, line);
                div()
                    .w_full()
                    .h(height)
                    .flex_none()
                    .child(drawn)
                    .into_any_element()
            })
            .collect()
    }

    fn drawn(
        &self,
        at: usize,
        line: &Line,
    ) -> AnyElement {
        let row = self.page.row_of(line);
        match (line, row) {
            (Line::Title { name, route }, _) => self.title(name, route),
            (Line::Note(text), _) => self.note(at, text),
            (
                Line::Press {
                    id,
                    label,
                    icon,
                    intent,
                },
                _,
            ) => self.press(id, (label, *icon), intent),
            (Line::Loading, _) => self.loading(at),
            (Line::Heading { .. }, Some(row)) => self.heading(row),
            (Line::Folder { indent, tally, .. }, Some(row)) => self.folder(row, *indent, *tally),
            (Line::Thread { indent, .. }, Some(row)) => self.thread(row, *indent),
            (Line::Gone { indent, .. }, Some(row)) => self.gone(row, *indent),
            _ => nothing(),
        }
    }

    fn level(&self) -> u16 {
        self.marks.as_ref().map_or(0, |marks| marks.level)
    }

    fn selection(
        &self,
        row: &sidebar::RowId,
    ) -> Option<ElementState> {
        let read = self.marks.as_ref()?.read.as_ref()?;
        (&read.0 == row).then_some(ElementState::Selected)
    }
}

pub(crate) fn tell(
    view: &WeakEntity<View>,
    cx: &mut App,
    act: impl FnOnce(&mut View, &mut Context<'_, View>),
) {
    if let Err(error) = view.update(cx, act) {
        tracing::debug!(%error, "the lists closed before a press arrived");
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::rows::thread;
    use crate::test_support::screen::Screen;
    use crate::test_support::shell::{Shell, project};

    #[gpui::test]
    fn rows_stand_under_each_other_without_a_hole(cx: &mut TestAppContext) {
        let rows = ["a", "b", "c"].map(|id| thread(id, 0, id));
        let shell = Shell::new(vec![(project("here", "home"), rows.to_vec())]);
        let mut screen = Screen::open(cx, shell);
        let frames = ["a", "b", "c"].map(|id| screen.element(&format!("row home {id}")).frame);
        for (above, below) in frames.iter().zip(frames.iter().skip(1)) {
            let gap = below.y - above.y - above.height;
            assert!((0.0..=4.0).contains(&gap), "{gap}");
        }
    }
}
