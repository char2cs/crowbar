mod dragging;
mod grip;

use gpui::{
    AnyElement, App, Bounds, Context, IntoElement as _, Pixels, Styled as _, Window, canvas,
    deferred,
};
use gpui_kit::base::{SelectionEdge, TouchSelectionSnapshot};
use protocol::PaneId;
use ui::{Surface, Theme};

use crate::code_page::CodePage;
use crate::code_page::handles::dragging::listen;
use crate::code_page::handles::grip::Grip;

const EDGES: [SelectionEdge; 2] = [SelectionEdge::Start, SelectionEdge::End];

impl CodePage {
    pub(super) fn handles(
        &self,
        pane: &PaneId,
        cx: &Context<'_, Self>,
    ) -> Option<AnyElement> {
        let view = self.workspace.read(cx).editors.view(pane)?;
        let state = view.read(cx).state().clone();
        let (workspace, pane) = (self.workspace.clone(), pane.clone());
        let laid = state.clone();
        let lay = move |_: Bounds<Pixels>, window: &mut Window, cx: &mut App| {
            let shown = laid.read(cx).touch_selection();
            let told = (&pane, shown.as_ref());
            workspace.update(cx, |workspace, cx| workspace.follow_selection(told, cx));
            shown.map_or_default(|shown| grips(&shown, window))
        };
        let paint =
            move |_: Bounds<Pixels>, grips: Vec<Grip>, window: &mut Window, cx: &mut App| {
                draw(&grips, window, cx);
                listen((grips, state), window);
            };
        Some(deferred(canvas(lay, paint).absolute().size_0()).into_any_element())
    }
}

fn draw(
    grips: &[Grip],
    window: &mut Window,
    cx: &App,
) {
    let color = Theme::of(window, cx).palette(Surface::Window).pane_accent();
    for grip in grips {
        grip.draw(color, window);
    }
}

fn grips(
    shown: &TouchSelectionSnapshot,
    window: &mut Window,
) -> Vec<Grip> {
    if shown.is_empty() {
        return Vec::new();
    }
    let edges = EDGES.into_iter();
    let seen = edges.filter(|edge| shown.is_edge_visible(*edge));
    seen.map(|edge| Grip::at(edge, shown.edge(edge), window))
        .collect()
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn a_held_word_is_selected(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        screen.documents.holding("words.txt", "one two three");
        screen.open_path("words.txt");
        screen.hold_word("one");
        assert_eq!(screen.selected_text(), "one");
    }
}
