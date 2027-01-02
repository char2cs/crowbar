use std::cell::{Cell, RefCell};
use std::rc::Rc;
use std::sync::Arc;
use std::time::Duration;

use gpui::{
    App, AppContext as _, Context, Edges, Entity, Hsla, IntoElement, Modifiers, ParentElement as _,
    Pixels, Render, ScrollDelta, ScrollEvent, Styled as _, TestAppContext, VisualTestContext,
    Window, div, point, px, size,
};
use platform::KeyboardKind;
use protocol::HostId;
use sheet::{Answer, Frame, GlassButton, KeyboardHolder, Phase, Point, Request};
use tokio::runtime::Runtime;
use transport::{HostRegistry, MemoryTokenStore, PairingLink, Transport};
use ui::{PartState, ReadPart, Readout, Surface, Theme};

use crate::event::Event;
use crate::journey::step::Step;
use crate::meeting::connected::Connected;
use crate::parts::Parts;
use crate::parts::start::Start;
use crate::view::View;
use crate::view::test_support::shelf::Shelf;

pub(crate) type Device = (f32, f32);

pub(crate) const PHONE: Device = (402.0, 874.0);
pub(crate) const WIDE: Device = (1210.0, 834.0);
pub(crate) const UPRIGHT: Device = (834.0, 1210.0);
pub(crate) const DUO: Device = (466.0, 678.0);
pub(crate) const SIDEWAYS: Device = (874.0, 402.0);
pub(crate) const LINK: &str = "crowbar://pair?a=127.0.0.1:1&c=482913&f=abababababababababababababababababababababababababababababababab&n=Studio%20Mac";
const HOST: &str = "host-1";
const NAME: &str = "Studio Mac";
const FRAMES: usize = 40;
const FRAME: Duration = Duration::from_millis(100);

struct Shell(Entity<View>);

impl Render for Shell {
    fn render(
        &mut self,
        _: &mut Window,
        _: &mut Context<'_, Self>,
    ) -> impl IntoElement {
        div().size_full().child(self.0.clone())
    }
}

pub(crate) struct Opened<'a> {
    pub(crate) view: Entity<View>,
    pub(crate) cx: &'a mut VisualTestContext,
    told: Rc<RefCell<Vec<Event>>>,
    pub(crate) shelf: Rc<Shelf>,
    sides: Rc<Cell<Edges<Pixels>>>,
    _runtime: Runtime,
}

fn slide(
    phase: Phase,
    along: f32,
) -> Answer {
    let still = Point { x: 0.0, y: 0.0 };
    Answer::Slide {
        at: still,
        travelled: Point { x: along, y: 0.0 },
        speed: still,
        phase,
    }
}

impl<'a> Opened<'a> {
    pub(crate) fn first(cx: &'a mut TestAppContext) -> Self {
        Self::with(Start::First, cx)
    }

    pub(crate) fn with(
        start: Start,
        cx: &'a mut TestAppContext,
    ) -> Self {
        cx.update(|cx| ui::init(cx).expect("ui installs"));
        let runtime = tokio::runtime::Builder::new_current_thread()
            .build()
            .unwrap();
        let registry = Arc::new(HostRegistry::in_memory());
        let tokens = Arc::new(MemoryTokenStore::default());
        let shelf = Rc::new(Shelf::default());
        let sides = Rc::new(Cell::new(Edges::default()));
        let safe = Rc::clone(&sides);
        let parts = Parts {
            transport: Arc::new(Transport::remote_only(registry, tokens)),
            runtime: runtime.handle().clone(),
            spaces: Rc::<Shelf>::clone(&shelf),
            device: "phone".to_owned(),
            safe_area: Rc::new(move |_| safe.get()),
            start,
        };
        let view = cx.new(|cx| View::new(parts, cx));
        let told = Rc::new(RefCell::new(Vec::new()));
        let heard = Rc::clone(&told);
        let hear = move |_: Entity<View>, event: &Event, _: &mut App| {
            heard.borrow_mut().push(event.clone());
        };
        cx.update(|cx| cx.subscribe(&view, hear).detach());
        let shown = view.clone();
        let (_, cx) = cx.add_window_view(move |_, _| Shell(shown));
        cx.simulate_resize(size(px(PHONE.0), px(PHONE.1)));
        cx.run_until_parked();
        Self {
            view,
            cx,
            told,
            shelf,
            sides,
            _runtime: runtime,
        }
    }

    pub(crate) fn connected(
        names: &[&str],
        cx: &'a mut TestAppContext,
    ) -> Self {
        let mut opened = Self::first(cx);
        opened.stand_at(Step::Scan);
        opened.shelf.has(names);
        let connected = Connected {
            host: HostId::new(HOST).unwrap(),
            name: NAME.to_owned(),
        };
        opened.change(|view, cx| {
            view.connected = Some(connected);
            view.go_to(Step::Spaces, cx);
        });
        opened
    }

    pub(crate) fn change(
        &mut self,
        change: impl FnOnce(&mut View, &mut Context<'_, View>),
    ) {
        self.view.update(self.cx, |view, cx| {
            change(view, cx);
            cx.notify();
        });
        self.settle();
    }

    pub(crate) fn drag(
        &mut self,
        end: Phase,
        along: f32,
    ) {
        for phase in [Phase::Began, Phase::Moved, end] {
            self.answer(&slide(phase, along));
        }
        self.settle();
    }

    pub(crate) fn hold(
        &mut self,
        phase: Phase,
        along: f32,
    ) {
        for phase in [Phase::Began, phase] {
            self.answer(&slide(phase, along));
        }
    }

    pub(crate) fn go_on_to(
        &mut self,
        step: Step,
    ) {
        self.change(|view, cx| view.go_to(step, cx));
    }

    pub(crate) fn glass(&mut self) -> Vec<GlassButton> {
        let view = self.view.clone();
        self.cx
            .update(|window, cx| view.read(cx).buttons(window, cx))
    }

    pub(crate) fn stand_at(
        &mut self,
        step: Step,
    ) {
        const WAY: [Step; 3] = [Step::Welcome, Step::Scan, Step::Address];
        let reached = WAY.iter().position(|passed| *passed == step);
        let way = WAY.iter().take(reached.map_or(WAY.len(), |at| at + 1));
        for passed in way {
            self.change(|view, cx| view.go_to(*passed, cx));
        }
    }

    pub(crate) fn scale_text(
        &mut self,
        scale: f32,
    ) {
        self.cx
            .update(|_, cx| Theme::app(cx).with_text_scale(scale).install(cx));
        self.settle();
    }

    pub(crate) fn scroll(
        &mut self,
        way: f32,
    ) {
        let position = point(px(100.0), px(340.0));
        self.cx.simulate_event(ScrollEvent {
            position,
            delta: ScrollDelta::Pixels(point(px(0.0), px(-way))),
            ..ScrollEvent::default()
        });
        self.settle();
    }

    pub(crate) fn raise_keyboard(
        &mut self,
        height: f32,
    ) {
        self.answer(&Answer::Keyboard {
            height,
            duration: 0.25,
            curve: 7,
            holder: KeyboardHolder::Gpui,
        });
        self.settle();
    }

    pub(crate) fn stand_on(
        &mut self,
        device: Device,
        safe: Edges<Pixels>,
    ) {
        self.sides.set(safe);
        self.resize(device);
    }

    pub(crate) fn resize(
        &mut self,
        (width, height): Device,
    ) {
        self.cx.simulate_resize(size(px(width), px(height)));
        self.settle();
    }

    pub(crate) fn one_under_the_other(
        &mut self,
        ids: &[&str],
    ) -> f32 {
        ids.iter().fold(0.0, |above, id| {
            let frame = self.frame_of(id);
            assert!(frame.y >= above, "{id} is over the one before: {frame:?}");
            frame.y + frame.height
        })
    }

    pub(crate) fn frame_of(
        &mut self,
        id: &str,
    ) -> Frame {
        let bounds = self.element(id).frame;
        Frame {
            x: bounds.origin.x.into(),
            y: bounds.origin.y.into(),
            width: bounds.size.width.into(),
            height: bounds.size.height.into(),
        }
    }

    pub(crate) fn pass(
        &mut self,
        time: Duration,
    ) {
        self.cx.executor().advance_clock(time);
        self.cx.update(Window::simulate_next_frame);
        self.view.update(self.cx, |_, cx| cx.notify());
        self.cx.run_until_parked();
    }

    pub(crate) fn settle(&mut self) {
        for _ in 0..FRAMES {
            self.pass(FRAME);
        }
    }

    pub(crate) fn grounds(&mut self) -> Vec<Hsla> {
        let grounds = |window: &mut Window, _: &mut App| {
            let whole = window.viewport_size().scale(window.scale_factor());
            let quads = window.painted_quads().into_iter();
            let whole = quads.filter(|quad| quad.bounds.size == whole);
            whole
                .filter_map(|quad| quad.background.as_solid())
                .collect()
        };
        self.cx.update(grounds)
    }

    pub(crate) fn page(&mut self) -> Hsla {
        let theme = self.cx.update(|window, cx| Theme::of(window, cx));
        theme.palette(Surface::Window).pane_chrome_bg()
    }

    pub(crate) fn elements(&mut self) -> Vec<ReadPart> {
        self.cx.update(Readout::of)
    }

    pub(crate) fn shows(
        &mut self,
        id: &str,
    ) -> bool {
        self.elements().iter().any(|element| element.id == id)
    }

    fn element(
        &mut self,
        id: &str,
    ) -> ReadPart {
        let shown = self.elements();
        let found = shown.iter().find(|element| element.id == id).cloned();
        found.unwrap_or_else(|| panic!("{id} is not among {shown:#?}"))
    }

    pub(crate) fn label_of(
        &mut self,
        id: &str,
    ) -> String {
        self.element(id).label.into()
    }

    pub(crate) fn value_of(
        &mut self,
        id: &str,
    ) -> String {
        self.element(id).value.unwrap_or_default().into()
    }

    pub(crate) fn is_enabled(
        &mut self,
        id: &str,
    ) -> bool {
        !self.element(id).is(PartState::Disabled)
    }

    pub(crate) fn press(
        &mut self,
        id: &str,
    ) {
        let middle = self.element(id).frame.center();
        if self.glass().iter().any(|button| button.face.id == id) {
            self.view.update(self.cx, View::go_back);
        }
        self.cx.simulate_click(middle, Modifiers::default());
        self.cx.run_until_parked();
    }

    pub(crate) fn write(
        &mut self,
        text: &str,
    ) {
        self.cx.simulate_input(text);
        self.cx.run_until_parked();
    }

    pub(crate) fn write_address(
        &mut self,
        address: &str,
    ) {
        let field = self.view.read_with(self.cx, |view, _| view.address.clone());
        field.update(self.cx, |field, cx| field.set_text("", cx));
        self.write(address);
    }

    pub(crate) fn is_connecting(&self) -> bool {
        self.view
            .read_with(self.cx, |view, _| view.meeting.is_busy())
    }

    pub(crate) fn answer(
        &mut self,
        answer: &Answer,
    ) {
        self.view.update_in(self.cx, |view, window, cx| {
            view.answer(answer, window, cx);
        });
        self.cx.run_until_parked();
    }

    pub(crate) fn open_link(
        &mut self,
        link: &str,
    ) {
        let link = PairingLink::parse(link).unwrap();
        self.view
            .update(self.cx, |view, cx| view.ask_about(link, cx));
        self.cx.run_until_parked();
    }

    pub(crate) fn reduce_motion(&mut self) {
        self.cx.update(|_, cx| cx.set_global(ui::Motion::reduced()));
        self.pass(Duration::ZERO);
    }

    pub(crate) fn events(&self) -> Vec<Event> {
        self.told.borrow().clone()
    }

    pub(crate) fn requests(&self) -> Vec<Request> {
        let told = self.events().into_iter();
        let shown = told.filter_map(|event| match event {
            Event::Show(request) => Some(request),
            _ => None,
        });
        shown.collect()
    }

    pub(crate) fn keyboards(&self) -> Vec<KeyboardKind> {
        let told = self.events().into_iter();
        let chosen = told.filter_map(|event| match event {
            Event::Keyboard(kind) => Some(kind),
            _ => None,
        });
        chosen.collect()
    }

    pub(crate) fn cameras(&self) -> Vec<Request> {
        let shown = self.requests().into_iter();
        let is_camera =
            |request: &Request| matches!(request, Request::Camera { .. } | Request::CloseCamera);
        shown.filter(is_camera).collect()
    }
}
