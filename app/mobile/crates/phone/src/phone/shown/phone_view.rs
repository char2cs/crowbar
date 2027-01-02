mod arrival;
mod dialog;
mod news;
mod panels;
mod swift;
pub(crate) mod threads;
mod work;

use std::rc::Rc;

use codeview::Parts;
use gpui::{
    App, AppContext as _, Context, Entity, IntoElement, ParentElement as _, Render, Styled as _,
    Subscription, Window, div,
};
use sheet::Request;
use stage::Gesture;
use stageview::{StageParts, StageView};
use ui::{Appearance, ReadPart, Theme, ToastQueue};

use crate::phone::panel::chosen_look::ChosenLook;
use crate::phone::route::Route;
use crate::phone::shown::faces::Faces;
use crate::phone::shown::phone_view::arrival::Arrival;
use crate::phone::shown::phone_view::dialog::Dialog;
use crate::phone::shown::phone_view::news::outage::Outage;
use crate::phone::shown::phone_view::panels::Panels;
use crate::phone::shown::phone_view::swift::over_pages::OverPages;
use crate::phone::shown::phone_view::threads::{back_at, level_of, put_on, threads};
use crate::phone::shown::phone_view::work::Work;
use crate::phone::shown::ports::Ports;
use crate::phone::shown::rest::Rest;
use crate::phone::shown::screen::Screen;

#[derive(Debug)]
pub struct PhoneView {
    stage: Entity<StageView>,
    arrival: Option<Arrival>,
    dialog: Option<Dialog>,
    panels: Panels,
    threads: Entity<threadview::View>,
    pub(crate) work: Work,
    pub(super) toasts: Entity<ToastQueue>,
    route: Route,
    awaited: Option<String>,
    ports: Ports,
    chosen: Option<Gesture>,
    rest: Rest,
    screen: Option<Screen>,
    look: ChosenLook,
    over: OverPages,
    shortcuts: Option<Request>,
    ground: Option<Appearance>,
    outage: Option<Outage>,
    _heard: Vec<Subscription>,
}

impl PhoneView {
    #[must_use]
    pub fn new(
        (ports, parts): (Ports, Parts),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Self {
        let route = kept_route(&ports);
        let toasts = parts.toasts.clone();
        let work = Work::new((parts, &*ports.keeper), window, cx);
        let threads = back_at(&route, threads(&ports, (&toasts, &work), cx), cx);
        let stage = StageParts {
            page: route.page(),
            level: level_of(&route, threads.read(cx)),
            faces: Rc::new(Faces::Desktop),
            safe_area: Rc::clone(&ports.safe_area),
        };
        let stage = cx.new(|cx| StageView::new(stage, window, cx));
        stage.update(cx, |stage, cx| put_on(stage, &threads, cx));
        let desk = work.desk.clone();
        stage.update(cx, |stage, _| {
            stage.measure_the_waiting_page(move |room, cx| {
                desk.update(cx, |desk, cx| desk.wait_at(room, cx));
            });
        });
        let mut heard = Self::ears((&stage, &threads), window, cx);
        heard.push(Self::listen_to(&work, window, cx));
        let mut view = Self {
            stage,
            arrival: None,
            dialog: None,
            panels: Panels::new(&ports),
            threads,
            work,
            toasts,
            route,
            awaited: None,
            ports,
            chosen: None,
            rest: Rest::default(),
            screen: None,
            look: ChosenLook::among(&ui::font::FAMILIES),
            over: OverPages::default(),
            shortcuts: None,
            ground: None,
            outage: None,
            _heard: heard,
        };
        view.start_up(window, cx);
        view
    }

    fn start_up(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) {
        cx.observe(&self.toasts, |_, _, cx| cx.notify()).detach();
        self.ports.hosts.read(self.route.read_thread());
        self.follow(window, cx);
    }

    fn ears(
        (stage, threads): (&Entity<StageView>, &Entity<threadview::View>),
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> Vec<Subscription> {
        vec![
            cx.subscribe_in(stage, window, |view, _, event, window, cx| {
                view.hear_stage(event, window, cx);
            }),
            cx.subscribe_in(threads, window, |view, _, event, window, cx| {
                view.hear_threads(event, window, cx);
            }),
            Self::follow_the_system(window, cx),
        ]
    }

    pub(crate) fn in_reading_order(
        &self,
        parts: Vec<ReadPart>,
        window: &Window,
        cx: &App,
    ) -> Vec<ReadPart> {
        self.stage.read(cx).reading(parts, window, cx)
    }

    #[must_use]
    pub fn rest(&self) -> Rest {
        self.rest
    }

    pub(crate) fn has_rested(&self) -> bool {
        self.rest.times() > 0
    }

    pub fn rest_as_before(
        &mut self,
        rest: Rest,
    ) {
        self.rest = rest;
    }

    fn come_to_rest(
        &mut self,
        drawings: u64,
        window: &Window,
        cx: &mut Context<'_, Self>,
    ) {
        let are_threads_moving = self.dialog.is_none() && self.threads.read(cx).is_moving(cx);
        let is_moving = self.stage.read(cx).is_moving(window, cx) || are_threads_moving;
        let arrival = self.shown_arrival(cx);
        let is_waiting = match arrival {
            Some(arrival) => arrival.is_busy(cx),
            None if self.dialog.is_some() => self.is_dialog_busy(cx),
            None => self.is_loading() || self.is_patient() || self.work.is_loading(cx),
        };
        let is_busy = is_moving || is_waiting;
        if is_busy {
            return;
        }
        let had_rested = self.has_rested();
        self.rest.arrive(drawings);
        self.tell_a_new_screen(cx);
        if !had_rested && self.has_rested() {
            self.bring_the_pages(cx);
        }
    }
}

fn kept_route(ports: &Ports) -> Route {
    let mut route = Route::read(&*ports.keeper);
    if let Some(shown) = ports.places.shown_host() {
        route.enter_host(shown.as_str());
    }
    route
}

impl Render for PhoneView {
    fn render(
        &mut self,
        window: &mut Window,
        cx: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        window.set_rem_size(Theme::of(window, cx).rem_size());
        self.rest.draw();
        self.blend_the_spaces(window, cx);
        self.say_look(window, cx);
        self.keep_the_keyboard_with_a_field(window, cx);
        self.say_shortcuts(cx);
        self.say_the_ground(cx);
        let (view, drawings) = (cx.weak_entity(), self.rest.drawings());
        window.on_next_frame(move |window, cx| {
            let rested = view.update(cx, |view, cx| view.come_to_rest(drawings, window, cx));
            rested.unwrap_or_default();
        });
        div()
            .relative()
            .size_full()
            .child(Self::feel_glides(cx))
            .child(self.stage.clone())
            .child(Self::when_all_stands(cx))
    }
}

#[cfg(test)]
mod tests {
    use std::time::Duration;

    use gpui::{TestAppContext, px};
    use stage::Page;

    use super::*;
    use crate::phone::shown::test_support::opened::{Opened, begin, open};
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
        assert_eq!(again.route().thread_id(), Some("chat"));
    }

    #[gpui::test]
    fn the_screen_rests_once_after_each_change(cx: &mut TestAppContext) {
        let mut opened = begin(cx, (Route::default(), px(402.0)), DemoShell::rich());
        opened.frame();
        let first = 1;
        assert_eq!(opened.rested(), first);
        opened.frame();
        assert_eq!(opened.rested(), first, "nothing was drawn");
        opened.load();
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
            let mut opened = begin(cx, (Route::default(), px(402.0)), shell);
            opened.frame();
            assert_eq!(opened.rested(), times);
        }
    }

    type Pair = (f32, f32);
    const DUO: (Pair, Pair) = ((466.0, 678.0), (0.0, 84.0));
    const SIDEWAYS: (Pair, Pair) = ((874.0, 402.0), (59.0, 59.0));

    fn stands_between(opened: &mut Opened) {
        for (screen, (left, right)) in [DUO, SIDEWAYS] {
            opened.stand_on(screen, (left, right));
            let mut ends = opened.ends();
            assert!(ends.len() > 2);
            ends.retain(|(_, from, to)| *from < left - 0.01 || *to > screen.0 - right + 0.01);
            assert_eq!(ends, [], "{screen:?}");
        }
    }

    #[gpui::test]
    fn every_page_is_read_and_touched_between_the_sides(cx: &mut TestAppContext) {
        let mut opened = open(cx, (Route::default(), px(402.0)));
        stands_between(&mut opened);
        opened.stand_on(DUO.0, DUO.1);
        let card = opened.card().expect("a card");
        assert_eq!((card.page.x, card.page.width), (0.0, 382.0));
        opened.hear_outcome("chat");
        stands_between(&mut opened);
        opened.press("open-code-thread");
        stands_between(&mut opened);
        opened.press_part("open terminal");
        stands_between(&mut opened);
        opened.at_the_desk(|desk, cx| desk.open_file("a.rs", cx));
        stands_between(&mut opened);
        opened.press("open-files-code");
        opened.stand_on(SIDEWAYS.0, SIDEWAYS.1);
        let heading = opened.part("files heading");
        assert_eq!((heading.left(), heading.right()), (px(480.0), px(815.0)));
        opened.stand_on(DUO.0, DUO.1);
        let heading = opened.part("files heading");
        assert_eq!((heading.left(), heading.right()), (px(50.0), px(382.0)));
    }
}
