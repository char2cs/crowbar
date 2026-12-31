mod bar;
mod body;
mod handles;
mod held;
mod holding;
mod new_tab;
mod tab_bar;

use gpui::{
    AnyView, Bounds, Context, Div, Entity, IntoElement, ParentElement as _, Pixels, Point, Render,
    Styled as _, Subscription, Window, div, point, px,
};
use layout::{Reach as Scrolls, ScrollFacts};
use panehost::IdeTab;
use protocol::Params;
use sheet::Answer;
use stage::Reach;

use crate::code_page::bar::Bar;
use crate::code_page::held::Held;
use crate::workspace::Workspace;

const FAR: f32 = 1_000.0;

pub use tab_bar::TABS_ROOM;

pub struct CodePage {
    workspace: Entity<Workspace>,
    hole: AnyView,
    bar: Bar,
    held: Option<Held>,
    _seen: Subscription,
}

ui::opaque_debug!(CodePage);

impl CodePage {
    pub fn new(
        workspace: Entity<Workspace>,
        hole: AnyView,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        gpui_kit::component::input::set_native_touch_selection(true, cx);
        let seen = cx.observe(&workspace, |_, _, cx| cx.notify());
        Self {
            workspace,
            hole,
            bar: Bar::default(),
            held: None,
            _seen: seen,
        }
    }

    pub fn answer(
        &mut self,
        answer: &Answer,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        if let Answer::Carry { row, at, phase } = answer {
            self.carry(row, (point(px(at.x), px(at.y)), *phase), cx);
            return;
        }
        if matches!(answer, Answer::Landed) {
            self.bar.landed();
            return cx.notify();
        }
        self.workspace
            .update(cx, |workspace, cx| workspace.answer(answer, window, cx));
    }

    #[must_use]
    pub fn reach(
        &self,
        at: Point<Pixels>,
        cx: &gpui::App,
    ) -> (Reach, Reach) {
        if self.bar.holds(at) {
            return (self.bar.reach(), Reach::default());
        }
        let workspace = self.workspace.read(cx);
        let area: Option<Bounds<Pixels>> = workspace.pages.code.map(|place| place.page);
        let pane = workspace.shown_pane();
        let pane = pane.filter(|_| area.is_some_and(|area| area.contains(&at)));
        let facts = pane.map_or(ScrollFacts::STILL, |pane| {
            let terminal = workspace.terminals.scroll_facts(&pane, cx);
            terminal.unwrap_or_else(|| workspace.editors.scroll_facts(&pane, cx))
        });
        (reach_of(facts.x), reach_of(facts.y))
    }
}

fn reach_of(scrolls: Scrolls) -> Reach {
    match scrolls {
        Scrolls::Fixed => Reach::default(),
        Scrolls::Scrolls { back, ahead } => Reach {
            before: f32::from(u8::from(back)) * FAR,
            after: f32::from(u8::from(ahead)) * FAR,
        },
    }
}

impl Render for CodePage {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        div()
            .relative()
            .flex()
            .flex_col()
            .size_full()
            .child(
                div()
                    .relative()
                    .flex_1()
                    .min_h_0()
                    .child(self.body(window, cx)),
            )
            .child(self.tab_bar(window, cx))
    }
}

impl CodePage {
    fn tell(
        &self,
        cx: &mut Context<'_, Self>,
        act: impl FnOnce(&mut Workspace, &mut Context<'_, Workspace>),
    ) {
        self.workspace.update(cx, act);
    }

    fn open_extension(
        &self,
        tab: &IdeTab,
        cx: &mut Context<'_, Self>,
    ) {
        let wanted = (tab, Params::default());
        self.tell(cx, |workspace, cx| {
            workspace.open_extension_tab(None, wanted, cx);
        });
    }

    fn place(&self) -> Div {
        div().absolute().inset_0().child(self.hole.clone())
    }
}

#[cfg(test)]
mod tests {
    use gpui::TestAppContext;

    use crate::test_support::screen::Screen;

    #[gpui::test]
    fn long_lines_keep_the_swipe_until_they_are_at_their_start(cx: &mut TestAppContext) {
        let mut screen = Screen::open(cx);
        let long = "word ".repeat(200);
        screen.documents.holding("long.txt", &long);
        screen.open_path("long.txt");
        let (across, _) = screen.reach_in_code();
        assert!(across.before <= 0.0, "a swipe to the right is the stage's");
        assert!(across.after > 0.0, "a swipe to the left scrolls the line");
        screen.scroll_code((-300.0, 0.0));
        let (across, _) = screen.reach_in_code();
        assert!(across.before > 0.0, "now it scrolls back first");
    }
}
