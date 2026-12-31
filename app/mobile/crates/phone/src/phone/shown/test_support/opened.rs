use std::rc::Rc;
use std::time::Duration;

use gpui::{
    AppContext as _, Bounds, Context, Modifiers, Pixels, Point, TestAppContext, VisualTestContext,
    Window, WindowBounds, WindowOptions, px, size,
};
use sheet::{Request, Scheme};
use sidebar::{Command, DemoShell, Sink as _};
use stage::Page;
use store::Outcome;

use crate::phone::link::inbox::Inbox;
use crate::phone::route::Route;
use crate::phone::shown::phone_view::PhoneView;
use crate::phone::shown::ports::Ports;
use crate::phone::shown::test_support::desk::Desk;
use crate::phone::shown::test_support::shelf::Shelf;
use crate::phone::shown::test_support::spoken::Spoken;
use crate::phone::swift::ear::Ear;

const HEIGHT: Pixels = px(874.0);
const FROM_THE_EDGE: &str = r#"{"kind":"findSwipe","at":{"x":4,"y":400},"movement":{"x":12,"y":0},"across":{"before":0,"after":0},"along":{"before":0,"after":0}}"#;
const SETTLED: Duration = Duration::from_secs(5);

pub(crate) struct Opened {
    pub(crate) ear: Ear,
    pub(crate) window: VisualTestContext,
    desk: Rc<Desk>,
    shelf: Rc<Shelf>,
    spoken: Rc<Spoken>,
    inbox: Inbox,
    width: Pixels,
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
    let shelf = Rc::new(Shelf::default());
    route.save(&*shelf);
    on_the_shelf(cx, (shelf, width), demo)
}

fn on_the_shelf(
    cx: &mut TestAppContext,
    (shelf, width): (Rc<Shelf>, Pixels),
    demo: DemoShell,
) -> Opened {
    cx.update(|cx| ui::init(cx).expect("the design system"));
    let (desk, spoken) = (Rc::new(Desk::of(demo)), Rc::new(Spoken::default()));
    let ports = Ports {
        places: Rc::clone(&desk) as _,
        sink: Rc::clone(&desk) as _,
        hosts: Rc::clone(&desk) as _,
        keeper: Rc::clone(&shelf) as _,
        voice: Rc::clone(&spoken) as _,
    };
    let inbox = Inbox::default();
    let ends = inbox.clone();
    let phone = move |window: &mut Window, cx: &mut Context<'_, PhoneView>| {
        let view = PhoneView::new(ports, window, cx);
        view.listen(&ends, window, cx);
        view
    };
    let window = cx.update(|cx| {
        let opened = cx.open_window(sized(width), |window, cx| cx.new(|cx| phone(window, cx)));
        opened.expect("a window")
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
        shelf,
        spoken,
        inbox,
        width,
    };
    opened.wait(Duration::ZERO);
    opened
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
        on_the_shelf(cx, (Rc::clone(&self.shelf), self.width), DemoShell::rich())
    }

    pub(crate) fn wait(
        &mut self,
        time: Duration,
    ) {
        self.window.executor().advance_clock(time);
        self.window.update(|window, _| window.refresh());
        self.window.run_until_parked();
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

    pub(crate) fn unpair(&mut self) {
        self.desk.paired.set(0);
        self.change();
    }

    pub(crate) fn press(
        &mut self,
        selector: &'static str,
    ) {
        let at = self.window.debug_bounds(selector).expect(selector).center();
        self.window.simulate_click(at, Modifiers::none());
        self.wait(SETTLED);
    }
}

impl Opened {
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

    pub(crate) fn woken(&self) -> usize {
        self.desk.woken.get()
    }

    pub(crate) fn button_at(&self) -> Option<f32> {
        let button = self.spoken.last(|said| match said {
            Request::NewThread { frame, .. } => Some(Some(frame.x)),
            Request::HideNewThread => Some(None),
            _ => None,
        });
        button.flatten()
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

    pub(crate) fn problem(&self) -> Option<(String, String)> {
        self.spoken.problem()
    }
}
