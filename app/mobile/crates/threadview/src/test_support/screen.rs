use std::cell::RefCell;
use std::rc::Rc;
use std::time::Duration;

use gpui::{
    AppContext as _, Entity, Modifiers, Pixels, Point, ScrollDelta, ScrollEvent, ScrollSource,
    TestAppContext, TouchPhase, VisualTestContext, point, px, size,
};
use sheet::{Alert, Answer, Frame, Insets, Phase, Request, Tick};
use stage::{Gesture, LevelPlace};
use ui::{ReadPart, Readout, Surface, Theme, ToastPlacement, ToastQueue};

use crate::test_support::disk::Disk;
use crate::test_support::rows::home;
use crate::test_support::shell::{Shell, project};
use crate::view::View;
use crate::view::carry::parting;
use crate::view::event::Event;
use crate::view::parts::Parts;
use crate::view::stand::Stand;

pub(crate) const WIDTH: f32 = 402.0;
pub(crate) const SETTLE: Duration = parting::SPAN;
pub(crate) const HEIGHT: f32 = 874.0;

pub(crate) struct Screen<'a> {
    pub(crate) shell: Rc<Shell>,
    pub(crate) disk: Rc<Disk>,
    pub(crate) view: Entity<View>,
    pub(crate) toasts: Entity<ToastQueue>,
    pub(crate) told: Rc<RefCell<Vec<Event>>>,
    pub(crate) cx: &'a mut VisualTestContext,
}

impl<'a> Screen<'a> {
    pub(crate) fn open(
        cx: &'a mut TestAppContext,
        shell: Shell,
    ) -> Self {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let (shell, disk) = (Rc::new(shell), Rc::new(Disk::default()));
        let toasts = cx.new(|_| ToastQueue::new(ToastPlacement::default()));
        let executor = cx.executor();
        let at_hand = Rc::clone(&shell);
        let parts = Parts {
            opened: Rc::new(move |_| at_hand.opened.borrow().clone()),
            data: Rc::clone(&shell) as _,
            commands: Rc::clone(&shell) as _,
            extensions: Rc::clone(&shell) as _,
            folders: Rc::clone(&disk) as _,
            clock: Rc::new(move || executor.now()),
            toasts: toasts.clone(),
        };
        let (view, cx) = cx.add_window_view(move |_, cx| View::new(parts, cx));
        let told = Rc::new(RefCell::new(Vec::new()));
        let heard = Rc::clone(&told);
        let hear = move |_: Entity<View>, event: &Event, _: &mut gpui::App| {
            heard.borrow_mut().push(event.clone());
        };
        cx.update(|_, cx| cx.subscribe(&view, hear).detach());
        cx.simulate_resize(size(px(WIDTH), px(HEIGHT)));
        let mut screen = Self {
            shell,
            disk,
            view,
            toasts,
            told,
            cx,
        };
        screen.stand_at(0);
        screen
    }

    pub(crate) fn at_home(cx: &'a mut TestAppContext) -> Self {
        Self::open(cx, Shell::new(vec![(project("here", "home"), home())]))
    }

    pub(crate) fn wait(
        &mut self,
        time: Duration,
    ) {
        self.cx.executor().advance_clock(time);
        self.draw();
        self.follow_level();
    }

    pub(crate) fn last(&self) -> Option<Event> {
        self.told.borrow().last().cloned()
    }

    pub(crate) fn stand_at(
        &mut self,
        level: u16,
    ) {
        let place = LevelPlace {
            level,
            x: 0.0,
            width: WIDTH,
            shade: 0.0,
        };
        let stand = Stand {
            level,
            levels: vec![place],
            ..Stand::default()
        };
        self.view.update(self.cx, |view, cx| view.stand(stand, cx));
        self.draw();
    }

    pub(crate) fn stand_on(
        &mut self,
        level: u16,
        (width, insets): (f32, Insets),
    ) {
        let place = LevelPlace {
            level,
            x: 0.0,
            width,
            shade: 0.0,
        };
        let stand = Stand {
            level,
            levels: vec![place],
            leading: Frame::square((insets.left + 12.0, insets.top + 6.0), 44.0),
            insets,
            ..Stand::default()
        };
        self.cx.simulate_resize(size(px(width), px(HEIGHT)));
        self.view.update(self.cx, |view, cx| view.stand(stand, cx));
        self.draw();
    }

    pub(crate) fn stand_between(
        &mut self,
        below: (u16, f32),
        above: (u16, f32),
    ) {
        let levels = [below, above].map(|(level, x)| LevelPlace {
            level,
            x,
            width: WIDTH,
            shade: 0.0,
        });
        let stand = Stand {
            level: above.0,
            levels: levels.to_vec(),
            ..Stand::default()
        };
        self.view.update(self.cx, |view, cx| view.stand(stand, cx));
        self.draw();
    }

    pub(crate) fn draw(&mut self) {
        self.view.update(self.cx, |_, cx| cx.notify());
        self.cx.run_until_parked();
    }

    pub(crate) fn refresh(&mut self) {
        self.view.update(self.cx, View::refresh);
        self.draw();
    }

    pub(crate) fn scroll_to_the_end(&mut self) {
        self.cx.simulate_event(ScrollEvent {
            position: point(px(200.0), px(400.0)),
            delta: ScrollDelta::Pixels(point(px(0.0), px(-9000.0))),
            modifiers: Modifiers::default(),
            touch_phase: TouchPhase::Moved,
            source: ScrollSource::Touch,
        });
        self.draw();
    }

    pub(crate) fn raised(&mut self) -> Vec<f32> {
        self.cx.update(|window, cx| {
            let card = Theme::of(window, cx).palette(Surface::Window).card();
            let quads = window.painted_quads();
            let cards = quads.iter().filter(|quad| quad.background == card.into());
            let mut heights: Vec<f32> = cards
                .map(|quad| quad.bounds.size.height.as_f32() / window.scale_factor())
                .collect();
            heights.dedup();
            heights
        })
    }

    pub(crate) fn elements(&mut self) -> Vec<ReadPart> {
        self.cx.update(Readout::of)
    }

    pub(crate) fn notes(&mut self) -> Vec<String> {
        let shown = self.elements().into_iter();
        let notes = shown.filter(|element| element.id.starts_with("note "));
        notes.map(|element| element.label.into()).collect()
    }

    pub(crate) fn ids(
        &mut self,
        kind: &str,
    ) -> Vec<String> {
        let shown = self.elements().into_iter();
        let ids = shown.filter_map(|element| {
            let id = element.id.strip_prefix(kind)?.strip_prefix(' ')?;
            Some(id.to_owned())
        });
        ids.collect()
    }

    pub(crate) fn element(
        &mut self,
        id: &str,
    ) -> ReadPart {
        let shown = self.elements();
        let found = shown.iter().find(|element| element.id == id).cloned();
        found.unwrap_or_else(|| panic!("{id} is not among {shown:#?}"))
    }

    pub(crate) fn part_of(
        &mut self,
        id: &str,
        share: f32,
    ) -> Point<Pixels> {
        let frame = self.element(id).frame;
        point(frame.center().x, frame.top() + frame.size.height * share)
    }

    pub(crate) fn press(
        &mut self,
        id: &str,
    ) {
        let at = self.part_of(id, 0.5);
        let faces = |view: &View, _: &gpui::App| [0, 1].map(|level| view.leading(level).id);
        let is_a_button_of_ios = self
            .view
            .read_with(self.cx, faces)
            .iter()
            .any(|face| face == id);
        if is_a_button_of_ios {
            self.view.update(self.cx, |view, cx| view.press(id, cx));
        }
        self.cx.simulate_click(at, Modifiers::default());
        self.cx.run_until_parked();
        self.follow_level();
    }

    pub(crate) fn pull_search(&mut self) {
        self.swipe(Gesture::Search, point(px(0.0), px(180.0)));
    }

    pub(crate) fn swipe(
        &mut self,
        gesture: Gesture,
        by: Point<Pixels>,
    ) {
        self.view.update_in(self.cx, |view, window, cx| {
            view.begin(gesture, cx);
            view.follow(by, cx);
            view.release(Point::default(), window, cx);
        });
        self.wait(Duration::from_secs(2));
    }

    pub(crate) fn answer(
        &mut self,
        answer: &Answer,
    ) {
        self.view
            .update(self.cx, |view, cx| view.answer(answer, cx));
        self.cx.run_until_parked();
    }

    pub(crate) fn carry(
        &mut self,
        row: &str,
        at: Point<Pixels>,
        phase: Phase,
    ) -> Option<Request> {
        let reply = self
            .view
            .update(self.cx, |view, cx| view.carry(row, (at, phase), cx));
        self.cx.run_until_parked();
        self.follow_level();
        reply
    }

    pub(crate) fn follow_level(&mut self) {
        let opened = self
            .told
            .borrow()
            .iter()
            .rev()
            .find_map(|event| match event {
                Event::OpenLevel { level } => Some(*level),
                _ => None,
            });
        if let Some(level) = opened {
            self.stand_at(level);
        }
    }

    pub(crate) fn alert(&self) -> Alert {
        let Some(Request::Alert(alert)) = self.asked() else {
            panic!("nothing is asked");
        };
        alert
    }

    pub(crate) fn say(
        &mut self,
        button: &str,
        text: Option<&str>,
    ) {
        let answer = Answer::PressButton {
            alert: self.alert().id,
            button: button.to_owned(),
            text: text.map(str::to_owned),
        };
        self.answer(&answer);
    }

    pub(crate) fn ticks(&self) -> Vec<Tick> {
        let told = self.told.borrow();
        let asked = told.iter().filter_map(|event| match event {
            Event::Ask(request) => Some(&**request),
            _ => None,
        });
        let ticks = asked.filter_map(|request| match request {
            Request::Tick { tick } => Some(*tick),
            _ => None,
        });
        ticks.collect()
    }

    pub(crate) fn asked(&self) -> Option<Request> {
        self.told
            .borrow()
            .iter()
            .rev()
            .find_map(|event| match event {
                Event::Ask(request) => Some((**request).clone()),
                _ => None,
            })
    }
}
