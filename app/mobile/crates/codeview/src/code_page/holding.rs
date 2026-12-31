use gpui::{Context, Pixels, Point, point, px};
use protocol::PaneId;
use sheet::{HeldRow, Phase};

use crate::code_page::CodePage;
use crate::code_page::held::Held;
use crate::look::frame::frame_of;

const CORNER: f32 = 22.0;

impl CodePage {
    #[must_use]
    pub fn row_at(
        &self,
        at: Point<Pixels>,
    ) -> Option<HeldRow> {
        let (pane, frame) = self.bar.tab_at(at)?;
        Some(HeldRow {
            id: pane.as_str().to_owned(),
            frame: frame_of(frame.intersect(&self.bar.scroll.bounds())),
            corner: CORNER,
            groups: Vec::new(),
            movable: true,
        })
    }

    pub(super) fn carry(
        &mut self,
        row: &str,
        (at, phase): (sheet::Point, Phase),
        cx: &mut Context<'_, Self>,
    ) {
        match phase {
            Phase::Began => self.held = self.taken(row, cx),
            Phase::Moved => {
                let onto = self.bar.tab_at(point(px(at.x), px(at.y)));
                self.carry_onto(onto.map(|(tab, _)| tab), cx);
            },
            Phase::Ended => self.held = None,
            Phase::Cancelled => self.put_back(cx),
        }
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
        Some(Held { pane, first })
    }

    fn put_back(
        &mut self,
        cx: &mut Context<'_, Self>,
    ) {
        let Some(Held { pane, first }) = self.held.take() else {
            return;
        };
        let Some(index) = first.iter().position(|tab| *tab == pane) else {
            return;
        };
        self.workspace
            .update(cx, |workspace, cx| workspace.move_to(&pane, index, cx));
    }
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
