mod follow;
mod hear;
mod lead;
mod notice;
mod pump;
mod say;
mod surroundings;

use std::rc::Rc;

use gpui::{
    AppContext as _, Context, Entity, IntoElement, ParentElement as _, Render, Styled as _,
    Subscription, Task, Window, div,
};
use sheet::Request;
use stage::{Gesture, List, Stage, Touch};
use stageview::StageView;

use crate::phone::cover::Cover;
use crate::phone::panel::chosen_look::ChosenLook;
use crate::phone::route::Route;
use crate::phone::shown::faces::Faces;
use crate::phone::shown::ports::Ports;
use crate::phone::shown::rest::Rest;

#[derive(Debug)]
pub struct PhoneView {
    stage: Entity<StageView>,
    cover: Entity<Cover>,
    route: Route,
    awaited: Option<String>,
    ports: Ports,
    chosen: Option<Gesture>,
    rest: Rest,
    look: ChosenLook,
    button: Option<Request>,
    shortcuts: Option<Request>,
    lost: Option<Task<()>>,
    _heard: [Subscription; 2],
}

impl PhoneView {
    #[must_use]
    pub fn new(
        ports: Ports,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let route = Route::read(&*ports.keeper);
        let width = window.viewport_size().width.into();
        let stage = Stage::resting(route.page(), route.level(), width);
        let stage = cx.new(|cx| StageView::new(stage, Rc::new(Faces::Desktop), window, cx));
        let heard = [
            cx.subscribe_in(&stage, window, |view, _, event, window, cx| {
                view.hear_stage(event, window, cx);
            }),
            Self::follow_the_system(window, cx),
        ];
        let mut view = Self {
            stage,
            cover: cx.new(|_| Cover::default()),
            route,
            awaited: None,
            ports,
            chosen: None,
            rest: Rest::default(),
            look: ChosenLook::among(&ui::font::FAMILIES),
            button: None,
            shortcuts: None,
            lost: None,
            _heard: heard,
        };
        view.say_look(cx);
        view.follow(window, cx);
        view
    }

    #[must_use]
    pub fn rest(&self) -> Rest {
        self.rest
    }

    pub fn rest_as_before(
        &mut self,
        rest: Rest,
    ) {
        self.rest = rest;
    }

    pub fn takes(
        &mut self,
        touch: Touch,
        window: &Window,
        cx: &Context<'_, Self>,
    ) -> bool {
        let stage = self.stage.read(cx);
        let gesture = stage.gesture((touch, List::default()), window, cx);
        self.chosen = gesture.filter(|gesture| self.leads_somewhere(*gesture));
        self.chosen.is_some()
    }

    fn come_to_rest(
        &mut self,
        drawings: u64,
        window: &Window,
        cx: &Context<'_, Self>,
    ) {
        let is_moving = self.stage.read(cx).is_moving(window, cx);
        let is_waiting = self.is_loading() || self.is_patient();
        let is_busy = is_moving || is_waiting;
        if !is_busy {
            self.rest.arrive(drawings);
        }
    }
}

impl Render for PhoneView {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        self.rest.draw();
        self.say_new_thread(window, cx);
        let (view, drawings) = (cx.weak_entity(), self.rest.drawings());
        window.on_next_frame(move |window, cx| {
            let rested = view.update(cx, |view, cx| view.come_to_rest(drawings, window, cx));
            rested.unwrap_or_default();
        });
        div().size_full().child(self.stage.clone())
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};
    use stage::Page;

    use super::*;
    use crate::phone::shown::test_support::opened::{open, open_with};
    use sidebar::DemoShell;

    #[gpui::test]
    fn the_app_opens_where_it_was_closed(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.tell(r#"{"kind":"newThread"}"#);
        opened.hear_outcome("chat");
        assert_eq!(opened.standing(), (Page::Thread, 0));
        let mut again = opened.open_again(cx);
        assert_eq!(again.standing(), (Page::Thread, 0));
        assert_eq!(again.route(), opened.route());
        assert_eq!(again.route().thread(), Some("chat"));
    }

    #[gpui::test]
    fn the_screen_rests_once_after_each_change(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        opened.frame();
        let first = 1;
        assert_eq!(opened.rested(), first);
        opened.frame();
        assert_eq!(opened.rested(), first, "nothing was drawn");
        opened.hear_outcome("chat");
        opened.wait(Duration::from_millis(60));
        opened.frame();
        assert_eq!(opened.rested(), first, "it slides");
        opened.wait(Duration::from_secs(5));
        opened.frame();
        assert_eq!(opened.rested(), first + 1);
    }

    #[gpui::test]
    fn a_host_that_is_still_read_is_no_rest(cx: &mut TestAppContext) {
        for (shell, times) in [(DemoShell::loading(), 0), (DemoShell::rich(), 1)] {
            let mut opened = open_with(cx, (Route::default(), px(402.0)), shell);
            opened.frame();
            assert_eq!(opened.rested(), times);
        }
    }
}
