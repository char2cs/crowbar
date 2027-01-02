pub(crate) mod hit;
pub(crate) mod leaving;
pub(crate) mod marks;
pub(crate) mod plain;
pub(crate) mod rows;
pub(crate) mod tall;
pub(crate) mod turning;

use std::ops::Range;
use std::rc::Rc;

use gpui::{
    AnyElement, App, Context, Div, IntoElement, ParentElement, Styled, WeakEntity, div, px,
};
use ui::PartState;

use crate::look::Look;
use crate::look::sights::Sights;
use crate::page::Page;
use crate::page::line::Line;
use crate::view::View;
use crate::view::carry::slot::Slot;
use crate::view::carry::spread::Spread;
use crate::view::draw::nothing;
use crate::view::draw::rowset::marks::Marks;
use crate::view::spot::Spot;

#[derive(Clone)]
pub(crate) struct Rowset {
    spot: Spot,
    page: Rc<Page>,
    look: Look,
    sights: Sights,
    view: WeakEntity<View>,
    marks: Option<Marks>,
    spread: Option<Rc<Spread>>,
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
            spread: None,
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

    #[must_use]
    pub(crate) fn spread(
        mut self,
        spread: Option<Rc<Spread>>,
    ) -> Self {
        self.spread = spread;
        self
    }

    pub(crate) fn pictured(&self) -> Self {
        Self {
            sights: Sights::pictured(),
            ..self.clone()
        }
    }

    pub(crate) fn whole(&self) -> Div {
        div().children(self.built(0..self.page.lines.len()))
    }

    pub(crate) fn built(
        &self,
        range: Range<usize>,
    ) -> Vec<AnyElement> {
        range.filter_map(|at| self.slot(at)).collect()
    }

    fn slot(
        &self,
        at: usize,
    ) -> Option<AnyElement> {
        let (slot, height) = match &self.spread {
            Some(spread) => spread.slot(at)?,
            None => (Slot::Line(at), *self.page.heights.get(at)?),
        };
        let tall = div().w_full().h(px(height)).flex_none();
        let shown = match slot {
            Slot::Line(line) => tall.child(self.line(line)?),
            Slot::Gap => tall.child(nothing()),
            Slot::Coming(line) => {
                let share = height / self.page.heights.get(line)?;
                tall.overflow_hidden()
                    .opacity(share)
                    .child(self.line(line)?)
            },
        };
        Some(shown.into_any_element())
    }

    fn line(
        &self,
        at: usize,
    ) -> Option<AnyElement> {
        Some(self.drawn(at, self.page.lines.get(at)?))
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
            ) => self.press(at, (id, label, *icon), intent),
            (Line::Loading, _) => self.loading(at),
            (Line::Heading { .. }, Some(row)) => self.heading(row, at),
            (Line::Folder { indent, tally, .. }, Some(row)) => {
                self.folder(row, (*indent, at), *tally)
            },
            (Line::Thread { indent, .. }, Some(row)) => self.thread(row, *indent, at),
            (Line::Gone { indent, .. }, Some(row)) => self.gone(row, *indent, at),
            _ => nothing(),
        }
    }

    fn level(&self) -> u16 {
        self.marks.as_ref().map_or(0, |marks| marks.level)
    }

    fn selection(
        &self,
        row: &sidebar::RowId,
    ) -> Option<PartState> {
        let read = self.marks.as_ref()?.read.as_ref()?;
        (&read.0 == row).then_some(PartState::Selected)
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
            let gap = f32::from(below.top() - above.bottom());
            assert!((0.0..=4.0).contains(&gap), "{gap}");
        }
    }
}
