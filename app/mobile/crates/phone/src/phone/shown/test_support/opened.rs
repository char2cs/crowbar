use std::cell::Cell;
use std::rc::Rc;
use std::time::Duration;

use codeview::Parts;
use gpui::{
    AppContext as _, Bounds, Context, Edges, Modifiers, Pixels, Point, TestAppContext, TouchEvent,
    TouchId, TouchPhase, VisualTestContext, Window, WindowBounds, WindowHandle, WindowOptions,
    point, px, size,
};
use platform::KeyboardKind;
use settings::{FakeBackend, Read as _, Record, RecordCommand, Records, Write as _};
use sheet::{Alert, Answer, Capsule, Color, GlassButton, HeldRow, Request, RunningPlace, Scheme};
use sidebar::{Command, DemoShell, HostState, Sink as _};
use stage::Page;
use stageview::SafeArea;
use store::Outcome;
use ui::{Appearance, ReadPart, Readout, ToastPlacement, ToastQueue};
use webview::ParentWindow;

use crate::phone::boot::look::dress;
use crate::phone::link::inbox::Inbox;
use crate::phone::panel::settings::test_support::{backend, source};
use crate::phone::route::Route;
use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::ports::Ports;
use crate::phone::shown::test_support::desk::{Desk, coloured};
use crate::phone::shown::test_support::linked::{Linked, linked};
use crate::phone::shown::test_support::shelf::Shelf;
use crate::phone::shown::test_support::spoken::Spoken;
use crate::phone::shown::test_support::web::Web;
use crate::phone::swift::ear::Ear;

const HEIGHT: Pixels = px(874.0);
const FROM_THE_EDGE: &str = r#"{"kind":"findSwipe","at":{"x":4,"y":400},"movement":{"x":12,"y":0},"across":{"before":0,"after":0},"along":{"before":0,"after":0}}"#;
const SETTLED: Duration = Duration::from_secs(5);

pub(crate) struct Opened {
    pub(crate) ear: Ear,
    pub(crate) window: VisualTestContext,
    pub(crate) desk: Rc<Desk>,
    pub(crate) web: Rc<Web>,
    settings: FakeBackend,
    pub(crate) shelf: Rc<Shelf>,
    pub(crate) spoken: Rc<Spoken>,
    inbox: Inbox,
    pub(crate) sides: Rc<Cell<Edges<Pixels>>>,
    width: Pixels,
    _link: Linked,
}

pub(crate) fn open(
    cx: &mut TestAppContext,
    place: (Route, Pixels),
) -> Opened {
    open_with(cx, place, DemoShell::rich())
}

pub(crate) fn open_with(
    cx: &mut TestAppContext,
    (route, width): (Route, Pixels),
    demo: DemoShell,
) -> Opened {
    let shelf = shelf_with(&route);
    on_the_shelf(cx, (shelf, width), demo)
}

pub(crate) fn begin(
    cx: &mut TestAppContext,
    (route, width): (Route, Pixels),
    demo: DemoShell,
) -> Opened {
    let shelf = shelf_with(&route);
    begun_on_the_shelf(cx, (shelf, width), demo)
}

fn shelf_with(route: &Route) -> Rc<Shelf> {
    let shelf = Rc::new(Shelf::default());
    route.save(&*shelf);
    shelf
}

fn on_the_shelf(
    cx: &mut TestAppContext,
    place: (Rc<Shelf>, Pixels),
    demo: DemoShell,
) -> Opened {
    let mut opened = begun_on_the_shelf(cx, place, demo);
    opened.load();
    opened.frame();
    opened.load();
    opened
}

fn begun_on_the_shelf(
    cx: &mut TestAppContext,
    (shelf, width): (Rc<Shelf>, Pixels),
    demo: DemoShell,
) -> Opened {
    cx.update(|cx| dress(cx).expect("the design system"));
    let (desk, spoken) = (Rc::new(Desk::of(demo)), Rc::new(Spoken::default()));
    let settings = backend();
    let (web, link) = (Rc::new(Web::default()), linked(&[]));
    web.screen_of_width(width.into());
    let mut ports = ports((&desk, &web), (&settings, &shelf), Rc::clone(&spoken));
    let sides = Rc::default();
    ports.safe_area = safe_area(&sides);
    let toasts = cx.new(|_| ToastQueue::new(ToastPlacement::default()));
    let parts = link.parts((web.host(), ParentWindow::X11(1)), toasts);
    let folder = Rc::new(DemoShell::rich());
    let parts = Parts { folder, ..parts };
    let inbox = Inbox::default();
    let ends = inbox.clone();
    let window = window(cx, width, |window, cx| {
        let view = PhoneView::new((ports, parts), window, cx);
        view.listen(&ends, window, cx);
        view
    });
    let view = window.root(cx).unwrap();
    let mut cx = VisualTestContext::from_window(window.into(), cx);
    let app = cx.update(|_, cx| cx.to_async());
    let window = window.into();
    let ear = Ear { window, view, app };
    let mut opened = Opened {
        ear,
        window: cx,
        desk,
        web,
        settings,
        shelf,
        spoken,
        inbox,
        sides,
        width,
        _link: link,
    };
    opened.wait(Duration::ZERO);
    opened
}

fn window(
    cx: &mut TestAppContext,
    width: Pixels,
    phone: impl FnOnce(&mut Window, &mut Context<'_, PhoneView>) -> PhoneView,
) -> WindowHandle<PhoneView> {
    cx.update(|cx| {
        let opened = cx.open_window(sized(width), |window, cx| cx.new(|cx| phone(window, cx)));
        opened.expect("a window")
    })
}

fn safe_area(sides: &Rc<Cell<Edges<Pixels>>>) -> SafeArea {
    let sides = Rc::clone(sides);
    Rc::new(move |_| sides.get())
}

pub(crate) fn ports(
    ends: (&Rc<Desk>, &Rc<Web>),
    (settings, shelf): (&FakeBackend, &Rc<Shelf>),
    voice: Rc<Spoken>,
) -> Ports {
    let (desk, web) = ends;
    Ports {
        places: Rc::clone(desk) as _,
        sink: Rc::clone(desk) as _,
        extensions: Rc::clone(desk) as _,
        folders: Rc::clone(desk) as _,
        hosts: Rc::clone(desk) as _,
        pages: Rc::clone(web) as _,
        composing: Rc::clone(web) as _,
        settings: source(settings.clone()),
        keeper: Rc::clone(shelf) as _,
        voice,
        device: "phone".to_owned(),
        safe_area: Rc::new(|_| Edges::default()),
    }
}

fn sized(width: Pixels) -> WindowOptions {
    let bounds = Bounds::new(Point::default(), size(width, HEIGHT));
    WindowOptions {
        window_bounds: Some(WindowBounds::Windowed(bounds)),
        ..WindowOptions::default()
    }
}

impl Opened {
    pub(crate) fn open_again(
        &self,
        cx: &mut TestAppContext,
    ) -> Self {
        self.open_again_with(cx, DemoShell::rich())
    }

    pub(crate) fn begin_again_with(
        &self,
        cx: &mut TestAppContext,
        demo: DemoShell,
    ) -> Self {
        begun_on_the_shelf(cx, (Rc::clone(&self.shelf), self.width), demo)
    }

    pub(crate) fn open_again_with(
        &self,
        cx: &mut TestAppContext,
        demo: DemoShell,
    ) -> Self {
        on_the_shelf(cx, (Rc::clone(&self.shelf), self.width), demo)
    }

    pub(crate) fn wait(
        &mut self,
        time: Duration,
    ) {
        self.window.executor().advance_clock(time);
        self.window.update(|window, _| window.refresh());
        self.window.run_until_parked();
    }

    pub(crate) fn load(&mut self) {
        self.web.ready();
        self.wait(Duration::ZERO);
    }

    pub(crate) fn set(
        &mut self,
        key: &str,
        value: impl Into<settings::Value>,
    ) {
        let kept = self.settings.set(&settings::Key::new(key), value.into());
        kept.expect("a setting");
        self.change();
    }

    pub(crate) fn setting(
        &self,
        key: &str,
    ) -> Option<String> {
        let kept = self.settings.get(&settings::Key::new(key));
        kept.and_then(|kept| kept.as_text().map(str::to_owned))
    }

    pub(crate) fn page_says(
        &mut self,
        frame: &str,
    ) {
        self.web.say(frame);
        self.wait(Duration::ZERO);
    }

    pub(crate) fn frame(&mut self) {
        let window = self.ear.window;
        let drawn = self
            .window
            .update_window(window, |_, window, cx| window.simulate_next_frame(cx));
        drawn.expect("the window");
        self.window.run_until_parked();
    }

    pub(crate) fn tell(
        &mut self,
        message: &str,
    ) {
        self.ear.told(message);
        self.window.run_until_parked();
    }

    pub(crate) fn send(
        &mut self,
        outcome: Outcome,
    ) {
        self.inbox.sink()(outcome);
        self.window.run_until_parked();
    }

    pub(crate) fn hear_outcome(
        &mut self,
        chat: &str,
    ) {
        self.send(Outcome::OpenChat {
            chat: chat.into(),
            project: "inv".into(),
        });
    }

    pub(crate) fn change(&mut self) {
        self.inbox.signal()();
        self.window.run_until_parked();
    }

    pub(crate) fn remove(
        &mut self,
        row: &str,
    ) {
        let removed = self.desk.dispatch(Command::CommitRemoval(row.into()));
        removed.expect("a row that goes");
        self.change();
    }

    pub(crate) fn all_are(
        &mut self,
        state: HostState,
    ) {
        self.desk.state.set(Some(state));
        self.change();
    }

    pub(crate) fn adopted(&self) -> Vec<(String, String)> {
        self.desk.adopted.borrow().clone()
    }

    pub(crate) fn open_link(
        &mut self,
        link: &str,
    ) {
        self.inbox.open_links()(vec![link.to_owned()]);
        self.window.run_until_parked();
    }

    pub(crate) fn unpair(&mut self) {
        self.desk.paired.set(0);
        self.change();
    }

    pub(crate) fn glass(&self) -> Vec<GlassButton> {
        let glass = self.spoken.last(|said| match said {
            Request::HeaderButtons { buttons } => Some(buttons.clone()),
            _ => None,
        });
        glass.unwrap_or_default()
    }

    pub(crate) fn capsule(&self) -> Option<Capsule> {
        let capsule = self.spoken.last(|said| match said {
            Request::Capsule(capsule) => Some(Some(capsule.clone())),
            Request::HideCapsule => Some(None),
            _ => None,
        });
        capsule.flatten()
    }

    pub(crate) fn announced(&self) -> Vec<String> {
        self.spoken.all(|said| match said {
            Request::Announce { text } => Some(text.clone()),
            _ => None,
        })
    }

    fn press_glass(
        &mut self,
        id: &str,
    ) -> bool {
        self.window.run_until_parked();
        let is_there = self.glass().iter().any(|button| button.face.id == id);
        if is_there {
            self.tell(&format!(r#"{{"kind":"pressHeaderButton","id":"{id}"}}"#));
        }
        is_there
    }

    pub(crate) fn ids_of(
        &mut self,
        kind: &str,
    ) -> Vec<String> {
        let parts = self.window.update(Readout::of).into_iter();
        let ids = parts.map(|part| part.id.to_string());
        ids.filter(|id| id.starts_with(kind)).collect()
    }

    pub(crate) fn press(
        &mut self,
        selector: &'static str,
    ) {
        if !self.press_glass(selector) {
            let at = self.window.debug_bounds(selector).expect(selector).center();
            self.window.simulate_click(at, Modifiers::none());
        }
        self.wait(SETTLED);
    }
}

impl Opened {
    pub(crate) fn fling(
        &mut self,
        part: &str,
        (across, along): (f32, f32),
    ) {
        let from = self.part(part).center();
        let way = |share: f32| from + point(px(across * share), px(along * share));
        self.touch((1, TouchPhase::Started), from);
        for step in [0.25, 0.5, 0.75, 1.0] {
            self.touch((1, TouchPhase::Moved), way(step));
        }
        self.touch((1, TouchPhase::Ended), way(1.0));
        self.frame();
    }

    pub(crate) fn tap(
        &mut self,
        part: &str,
    ) {
        let at = self.part(part).center();
        self.touch((2, TouchPhase::Started), at);
        self.touch((2, TouchPhase::Ended), at);
        self.settle();
    }

    pub(crate) fn rest_a_finger(
        &mut self,
        at: Point<Pixels>,
    ) {
        self.touch((3, TouchPhase::Started), at);
        self.settle();
    }

    pub(crate) fn touch(
        &mut self,
        (id, phase): (u64, TouchPhase),
        position: Point<Pixels>,
    ) {
        self.window.simulate_event(TouchEvent {
            id: TouchId(id),
            phase,
            position,
            ..TouchEvent::default()
        });
        self.window.run_until_parked();
    }

    pub(crate) fn open_the_hosts(&mut self) {
        let begins = Some(Request::Swipe { begins: true });
        assert_eq!(self.ear.asked(FROM_THE_EDGE), begins);
        for (travelled, phase) in [(12, "began"), (88, "moved"), (88, "ended")] {
            self.tell(&format!(
                r#"{{"kind":"slide","at":{{"x":4,"y":400}},"travelled":{{"x":{travelled},"y":0}},"speed":{{"x":0,"y":0}},"phase":"{phase}"}}"#
            ));
        }
        self.wait(SETTLED);
    }

    pub(crate) fn show_host(
        &mut self,
        host: &str,
    ) {
        self.desk.shown.replace(Some(host.into()));
        self.inbox.signal()();
        self.settle();
    }

    pub(crate) fn settle(&mut self) {
        self.wait(SETTLED);
    }

    pub(crate) fn read_part(
        &mut self,
        id: &str,
    ) -> ReadPart {
        let found = self.find_part(id);
        found.unwrap_or_else(|| panic!("{id} is not on the screen"))
    }

    pub(crate) fn find_part(
        &mut self,
        id: &str,
    ) -> Option<ReadPart> {
        let parts = self.window.update(Readout::of);
        parts.iter().find(|part| part.id == id).cloned()
    }

    pub(crate) fn part(
        &mut self,
        id: &str,
    ) -> Bounds<Pixels> {
        self.read_part(id).frame
    }

    pub(crate) fn part_label(
        &mut self,
        id: &str,
    ) -> String {
        self.read_part(id).label.into()
    }

    pub(crate) fn touch_part(
        &mut self,
        id: &str,
    ) {
        if self.press_glass(id) {
            return;
        }
        let at = self.part(id).center();
        self.window.simulate_click(at, Modifiers::none());
    }

    pub(crate) fn press_part(
        &mut self,
        id: &str,
    ) {
        self.touch_part(id);
        self.settle();
    }

    pub(crate) fn know_hosts(
        &self,
        hosts: Vec<Record>,
    ) {
        let hosts = Records::Ready(hosts);
        let _known = self.settings.clone().with_records("hosts", hosts);
    }

    pub(crate) fn host_commands(&self) -> Vec<(String, String, RecordCommand)> {
        self.settings.commands()
    }

    pub(crate) fn refuse_settings(&self) {
        self.settings.refuse_writes();
    }

    pub(crate) fn held(
        &mut self,
        row: &str,
    ) -> Option<HeldRow> {
        let at = self.part(row).center();
        let (x, y) = (f32::from(at.x), f32::from(at.y));
        let asked = format!(r#"{{"kind":"findRow","at":{{"x":{x},"y":{y}}}}}"#);
        match self.ear.asked(&asked) {
            Some(Request::Row { row }) => row,
            other => panic!("{row} is no answer: {other:?}"),
        }
    }

    pub(crate) fn pick(
        &mut self,
        row: &str,
        label: &str,
    ) {
        let held = self
            .held(row)
            .unwrap_or_else(|| panic!("{row} has no menu"));
        assert_eq!(held.id, row);
        let mut entries = held.groups.iter().flat_map(|group| &group.entries);
        let entry = entries.find(|entry| entry.title == label).expect(label);
        self.tell(&format!(
            r#"{{"kind":"pickEntry","menu":"{row}","entry":"{}"}}"#,
            entry.id
        ));
    }

    pub(crate) fn alert(&self) -> Option<Alert> {
        let alert = self.spoken.last(|said| match said {
            Request::Alert(alert) => Some(Some(alert.clone())),
            Request::CloseSheets => Some(None),
            _ => None,
        });
        alert.flatten()
    }

    pub(crate) fn press_alert(
        &mut self,
        label: &str,
        text: Option<&str>,
    ) {
        let alert = self.alert().expect("an alert");
        let button = alert.buttons.iter().find(|button| button.title == label);
        let answer = Answer::PressButton {
            alert: alert.id,
            button: button.expect(label).id.clone(),
            text: text.map(str::to_owned),
        };
        self.tell(&serde_json::to_string(&answer).expect("an answer"));
    }

    pub(crate) fn read(&self) -> Option<String> {
        self.desk.read.borrow().clone()
    }

    pub(crate) fn asked_any(
        &self,
        is_it: impl Fn(&Command) -> bool,
    ) -> bool {
        self.desk.asked.borrow().iter().any(is_it)
    }

    pub(crate) fn left_of(
        &mut self,
        page: &'static str,
    ) -> Pixels {
        self.window.debug_bounds(page).expect(page).left()
    }

    pub(crate) fn standing(&mut self) -> (Page, u16) {
        let route = self.route();
        (route.page(), route.level())
    }

    pub(crate) fn route(&self) -> Route {
        Route::read(&*self.shelf)
    }

    pub(crate) fn rested(&mut self) -> u64 {
        self.ear
            .view
            .read_with(&self.window, |view, _| view.rest().times())
    }

    pub(crate) fn asked(
        &self,
        command: &Command,
    ) -> bool {
        self.desk.asked.borrow().contains(command)
    }

    pub(crate) fn left_and_woken(&self) -> (usize, usize) {
        (self.desk.left.get(), self.desk.woken.get())
    }

    pub(crate) fn card(&self) -> Option<RunningPlace> {
        let card = self.spoken.last(|said| match said {
            Request::PlaceRunning(place) => Some(Some(*place)),
            Request::HideRunning => Some(None),
            _ => None,
        });
        card.flatten()
    }

    pub(crate) fn shortcuts(&self) -> Vec<String> {
        let keys = self.spoken.last(|said| match said {
            Request::Shortcuts { items } => Some(items.iter().map(|key| key.id.clone()).collect()),
            _ => None,
        });
        keys.unwrap_or_default()
    }

    pub(crate) fn keys(&self) -> Vec<String> {
        let keys = self.spoken.last(|said| match said {
            Request::Shortcuts { items } => {
                Some(items.iter().map(|item| item.key.clone()).collect())
            },
            _ => None,
        });
        keys.unwrap_or_default()
    }

    pub(crate) fn choose(
        &mut self,
        chord: Option<&'static str>,
        mode: Option<&'static str>,
    ) {
        self.desk.chord.set(chord);
        self.desk.mode.set(mode);
        self.change();
    }

    pub(crate) fn scheme(&self) -> Option<Scheme> {
        self.spoken.last(|said| match said {
            Request::Look { scheme, .. } => Some(*scheme),
            _ => None,
        })
    }

    pub(crate) fn paint(
        &mut self,
        space: &'static str,
    ) {
        let themes = &self.desk.themes;
        themes.borrow_mut().insert(space.to_owned(), coloured());
        self.change();
    }

    pub(crate) fn looks(&self) -> usize {
        self.spoken
            .all(|said| matches!(said, Request::Look { .. }).then_some(()))
            .len()
    }

    pub(crate) fn accent(&self) -> Option<Color> {
        self.spoken.last(|said| match said {
            Request::Look { colors, .. } => Some(colors.accent),
            _ => None,
        })
    }

    pub(crate) fn keyboards(&self) -> Vec<KeyboardKind> {
        self.spoken.keyboards()
    }

    pub(crate) fn grounds(&self) -> Vec<Appearance> {
        self.spoken.grounds()
    }

    pub(crate) fn problem(&self) -> Option<(String, String)> {
        self.spoken.problem()
    }
}
