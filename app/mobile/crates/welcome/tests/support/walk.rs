use std::rc::Rc;
use std::sync::Arc;
use std::time::Duration;

use futures_util::{FutureExt as _, Stream, StreamExt as _};
use gpui::{
    AppContext as _, Context, Edges, Entity, IntoElement, Modifiers, ParentElement as _, Render,
    Styled as _, TestAppContext, VisualTestContext, Window, div, px, size,
};
use protocol::HostId;
use sheet::{Answer, Frame, Phase, Point, Request};
use tokio::runtime::Runtime;
use transport::{HostRegistry, KnownHost, MemoryTokenStore, PairingLink, TokenStore, Transport};
use ui::{ReadPart, Readout};
use welcome::{Event, Parts, Start, View};

use crate::http_daemon::Handler;
use crate::shelf::Shelf;
use crate::street::Street;

const PHONE: (f32, f32) = (402.0, 874.0);
const FRAMES: usize = 40;
const FRAME: Duration = Duration::from_millis(100);

pub(crate) type Built<T> = Result<T, Box<dyn std::error::Error>>;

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

pub(crate) struct Town {
    pub(crate) runtime: Runtime,
    pub(crate) street: Street,
    pub(crate) registry: Arc<HostRegistry>,
    pub(crate) tokens: Arc<dyn TokenStore>,
}

impl Town {
    pub(crate) fn open(handler: Handler) -> Built<Self> {
        let runtime = Runtime::new()?;
        let street = runtime.block_on(Street::open(handler))?;
        Ok(Self {
            runtime,
            street,
            registry: Arc::new(HostRegistry::in_memory()),
            tokens: Arc::new(MemoryTokenStore::default()),
        })
    }

    pub(crate) fn known(&self) -> Vec<KnownHost> {
        let ids = self.registry.list().into_iter();
        ids.filter_map(|(id, _)| self.registry.known(&id)).collect()
    }
}

pub(crate) struct Walk<'a> {
    pub(crate) view: Entity<View>,
    pub(crate) shelf: Rc<Shelf>,
    noticed: Box<dyn Stream<Item = ()> + Unpin>,
    events: Box<dyn Stream<Item = Event> + Unpin>,
    pub(crate) told: Vec<Event>,
    cx: &'a mut VisualTestContext,
}

fn slide(
    phase: Phase,
    along: f32,
) -> Answer {
    Answer::Slide {
        at: Point { x: 200.0, y: 480.0 },
        travelled: Point { x: along, y: 0.0 },
        speed: Point { x: 0.0, y: 0.0 },
        phase,
    }
}

impl<'a> Walk<'a> {
    pub(crate) fn begin(
        start: Start,
        town: &Town,
        cx: &'a mut TestAppContext,
    ) -> Built<Self> {
        cx.executor().allow_parking();
        cx.update(ui::init)?;
        let (registry, tokens) = (Arc::clone(&town.registry), Arc::clone(&town.tokens));
        let transport = Transport::remote_only(registry, tokens);
        let shelf = Rc::new(Shelf::default());
        let parts = Parts {
            transport: Arc::new(transport),
            runtime: town.runtime.handle().clone(),
            spaces: Rc::clone(&shelf) as _,
            device: "test phone".to_owned(),
            safe_area: Rc::new(|_| Edges::default()),
            start,
        };
        let view = cx.new(|cx| View::new(parts, cx));
        let events = Box::new(cx.events(&view));
        let noticed = Box::new(cx.notifications(&view));
        let shown = view.clone();
        let (_, cx) = cx.add_window_view(move |_, _| Shell(shown));
        cx.simulate_resize(size(px(PHONE.0), px(PHONE.1)));
        let mut walk = Self {
            view,
            shelf,
            noticed,
            events,
            told: Vec::new(),
            cx,
        };
        walk.settle();
        Ok(walk)
    }

    pub(crate) fn settle(&mut self) {
        for _ in 0..FRAMES {
            self.cx.executor().advance_clock(FRAME);
            self.cx.update(Window::simulate_next_frame);
            self.cx.run_until_parked();
        }
        while let Some(Some(event)) = self.events.next().now_or_never() {
            self.told.push(event);
        }
    }

    pub(crate) fn elements(&mut self) -> Vec<ReadPart> {
        self.cx.update(Readout::of)
    }

    pub(crate) fn find(
        &mut self,
        id: &str,
    ) -> Option<ReadPart> {
        self.elements().into_iter().find(|element| element.id == id)
    }

    pub(crate) fn label_of(
        &mut self,
        id: &str,
    ) -> String {
        self.find(id)
            .map_or_else(String::new, |found| found.label.into())
    }

    pub(crate) fn value_of(
        &mut self,
        id: &str,
    ) -> Option<String> {
        self.find(id)?.value.map(Into::into)
    }

    pub(crate) fn ids(&mut self) -> Vec<String> {
        let shown = self.elements().into_iter();
        shown.map(|element| element.id.into()).collect()
    }

    pub(crate) async fn until_label(
        &mut self,
        id: &str,
        wanted: &str,
    ) {
        self.settle();
        while self.label_of(id) != wanted {
            assert_eq!(self.noticed.next().await, Some(()), "waiting for {wanted}");
            self.settle();
        }
    }

    pub(crate) fn press(
        &mut self,
        id: &str,
    ) {
        let ids = self.ids();
        assert!(ids.iter().any(|shown| shown == id), "{id} not in {ids:?}");
        let view = self.view.clone();
        let glass = self
            .cx
            .update(|window, cx| view.read(cx).buttons(window, cx));
        let is_of_ios = glass.iter().any(|button| button.face.id == id);
        if is_of_ios {
            self.view.update(self.cx, View::go_back);
        }
        let drawn = self.find(id).filter(|_| !is_of_ios);
        if let Some(ReadPart { frame, .. }) = drawn {
            let press = Modifiers::default();
            self.cx.simulate_click(frame.center(), press);
        }
        self.settle();
    }

    pub(crate) fn write(
        &mut self,
        text: &str,
    ) {
        self.cx.simulate_input(text);
        self.settle();
    }

    pub(crate) fn answer(
        &mut self,
        answer: &Answer,
    ) {
        self.view.update_in(self.cx, |view, window, cx| {
            view.answer(answer, window, cx);
        });
        self.settle();
    }

    pub(crate) fn open_link(
        &mut self,
        link: PairingLink,
    ) {
        self.view
            .update(self.cx, |view, cx| view.ask_about(link, cx));
        self.settle();
    }

    pub(crate) fn read(
        &mut self,
        text: String,
    ) {
        self.answer(&Answer::ReadCode { text });
    }

    pub(crate) fn swipe(
        &mut self,
        along: f32,
    ) {
        for phase in [Phase::Began, Phase::Moved, Phase::Ended] {
            self.answer(&slide(phase, along));
        }
    }

    pub(crate) fn give_place(
        &mut self,
        slot: Frame,
    ) {
        self.view
            .update(self.cx, |view, cx| view.set_slot(slot, cx));
        self.settle();
    }

    pub(crate) fn refresh(&mut self) {
        self.view.update(self.cx, View::refresh);
        self.settle();
    }

    pub(crate) fn asked(&self) -> Vec<&Request> {
        let shown = self.told.iter().filter_map(|event| match event {
            Event::Show(request) => Some(request),
            _ => None,
        });
        shown.collect()
    }

    pub(crate) fn paired(&self) -> Option<HostId> {
        self.told.iter().find_map(|event| match event {
            Event::Paired { host, .. } => Some(host.clone()),
            _ => None,
        })
    }

    pub(crate) fn has_closed(&self) -> bool {
        self.told.last() == Some(&Event::Closed)
    }
}
