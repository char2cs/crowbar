use gpui::{App, Bounds, Context, Pixels, Point};
use protocol::PaneId;
use sheet::{DropOperation, Frame, HeldRow, Phase, Request};

use crate::code_page::CodePage;
use crate::code_page::held::Held;
use crate::code_page::tab_bar::rounding::seen_in;
use crate::look::frame::frame_of;

const CORNER: f32 = 22.0;

impl CodePage {
    #[must_use]
    pub fn is_carrying(&self) -> bool {
        self.held.is_some()
    }

    #[must_use]
    pub fn row_at(
        &self,
        at: Point<Pixels>,
        cx: &App,
    ) -> Option<HeldRow> {
        let (pane, frame) = self.bar.tab_at(at)?;
        Some(HeldRow {
            id: pane.as_str().to_owned(),
            frame: frame_of(seen_in(self.bar.scroll.bounds(), frame)),
            corner: CORNER,
            groups: self.workspace.read(cx).tools_of(&pane, cx),
            movable: true,
        })
    }

    pub fn carry(
        &mut self,
        row: &str,
        (at, phase): (Point<Pixels>, Phase),
        cx: &mut Context<'_, Self>,
    ) -> Option<Request> {
        match phase {
            Phase::Began => {
                self.held = self.taken(row, cx);
                None
            },
            Phase::Moved => {
                let onto = self.bar.tab_at(at);
                let landing = onto.as_ref().map(|(_, frame)| *frame);
                let landing = landing.or_else(|| self.held_frame());
                self.carry_onto(onto.map(|(tab, _)| tab), cx);
                self.held.as_ref()?;
                Some(dropping(DropOperation::Move, landing.map(frame_of)))
            },
            Phase::Ended => {
                let landing = self.held_frame().map(frame_of);
                self.held.take()?;
                self.bar.is_landing = true;
                Some(dropping(DropOperation::Move, landing))
            },
            Phase::Cancelled => {
                let from = self.held.as_ref()?.from;
                self.put_back(cx);
                Some(dropping(DropOperation::Cancel, from))
            },
        }
    }

    fn held_frame(&self) -> Option<Bounds<Pixels>> {
        self.bar.frame_of_tab(&self.held.as_ref()?.pane)
    }

    fn carry_onto(
        &self,
        tab: Option<PaneId>,
        cx: &mut Context<'_, Self>,
    ) {
        let Some((held, onto)) = self.held.as_ref().zip(tab) else {
            return;
        };
        self.tell(cx, |workspace, cx| {
            workspace.carry_to(&held.pane, &onto, cx);
        });
    }

    fn taken(
        &self,
        row: &str,
        cx: &Context<'_, Self>,
    ) -> Option<Held> {
        let first = self.workspace.read(cx).group()?.tabs().to_vec();
        let pane = first.iter().find(|pane| pane.as_str() == row)?.clone();
        let from = self.bar.frame_of_tab(&pane).map(frame_of);
        Some(Held { pane, first, from })
    }

    fn put_back(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(Held { pane, first, .. }) = self.held.take() else {
            return;
        };
        let Some(index) = first.iter().position(|tab| *tab == pane) else {
            return;
        };
        self.workspace
            .update(cx, |workspace, cx| workspace.move_to(&pane, index, cx));
    }
}

fn dropping(
    operation: DropOperation,
    frame: Option<Frame>,
) -> Request {
    Request::Drop { operation, frame }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn only_a_tab_can_be_held(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.open_file("a.rs");
        let cases = [("tab a.rs", true), ("new tab", false)];
        for (part, is_held) in cases {
            assert_eq!(screen.held_at(part).is_some(), is_held, "{part}");
        }
    }
}
