use std::sync::{Arc, mpsc};

use browser::{agent_script, eval_script};
use serde_json::json;
use webview::{
    Bounds, Config, Handle, Host, Kind, PageEvent, PageHandler, ParentWindow, Visibility,
};
use x11rb::NONE;
use x11rb::connection::Connection as _;
use x11rb::protocol::Event;
use x11rb::protocol::xproto::{ChangeWindowAttributesAux, ConnectionExt as _, EventMask, Screen};
use x11rb::rust_connection::RustConnection;

use super::agent_page::{refused, scripts};
use super::agent_site::site;
use super::{
    INSIDE, KEY_WAIT, KEYCODE_A, PAGE_WAIT, SIDE, TestResult, forward_to, page_in,
    park_pointer_outside, press, report_to, type_key, wait_for,
};

const KEYCODE_ESCAPE: u8 = 9;
const LIST_FILLS_THE_PAGE: &str =
    "document.querySelector('select').style = 'position:fixed;inset:0;width:100%;height:100%'";
const LOST: &str = "has focus false";

struct AgentPage {
    view: Handle,
    answers: mpsc::Receiver<String>,
    events: mpsc::Receiver<String>,
}

struct Opening {
    visibility: Visibility,
    on_page: PageHandler,
    events: mpsc::Receiver<String>,
}

impl Opening {
    fn heard(visibility: Visibility) -> Self {
        let (heard, events) = mpsc::channel();
        Self {
            visibility,
            on_page: report_to(heard),
            events,
        }
    }

    fn with_no_press(visibility: Visibility) -> Self {
        let opening = Self::heard(visibility);
        let report = opening.on_page;
        let on_page = Arc::new(move |event| event != PageEvent::DialogAsked && report(event));
        Self { on_page, ..opening }
    }
}

fn opened(
    host: &Host,
    parent: u32,
    opening: Opening,
) -> TestResult<AgentPage> {
    let (said, answers) = mpsc::channel();
    let side = f64::from(SIDE);
    let bounds = Bounds {
        x: 0.0,
        y: 0.0,
        width: side,
        height: side,
    };
    let config = Config {
        url: site()?,
        bounds,
        kind: Kind::Browser,
        visibility: opening.visibility,
        background: None,
        initialization_script: None,
        on_ipc: forward_to(said),
        on_page: Some(opening.on_page),
    };
    let view = host.create_in(ParentWindow::X11(parent), config)?;
    wait_for(&opening.events, "Title(\"focused\")", PAGE_WAIT)?;
    Ok(AgentPage {
        view,
        answers,
        events: opening.events,
    })
}

struct Screenful(RustConnection);

impl Screenful {
    fn watch(root: u32) -> TestResult<Self> {
        let (watching, _) = RustConnection::connect(None)?;
        let events = ChangeWindowAttributesAux::new().event_mask(EventMask::SUBSTRUCTURE_NOTIFY);
        watching.change_window_attributes(root, &events)?.check()?;
        Ok(Self(watching))
    }

    fn appeared(&self) -> TestResult<usize> {
        self.0.get_input_focus()?.reply()?;
        let heard = std::iter::from_fn(|| self.0.poll_for_event().transpose());
        let heard = heard.collect::<Result<Vec<_>, _>>()?;
        Ok(heard.iter().filter(|event| is_shown(event)).count())
    }

    fn next(self) -> mpsc::Receiver<()> {
        let (shown, next) = mpsc::channel();
        std::thread::spawn(move || {
            let heard = std::iter::from_fn(|| self.0.wait_for_event().ok());
            let found = heard.into_iter().find(is_shown);
            found.map(|_| shown.send(()))
        });
        next
    }
}

fn is_shown(event: &Event) -> bool {
    matches!(event, Event::MapNotify(_))
}

fn holder(connection: &RustConnection) -> TestResult<u32> {
    Ok(connection.get_input_focus()?.reply()?.focus)
}

fn works(
    connection: &RustConnection,
    page: &AgentPage,
    (keys, screenful): (u32, &Screenful),
) -> TestResult {
    assert_eq!(holder(connection)?, keys, "it opens");
    for (name, script) in scripts() {
        page.view.eval(&script)?;
        let answer = page.answers.recv_timeout(PAGE_WAIT)?;
        assert!(!refused(&answer), "{name}: {answer}");
        assert_eq!(holder(connection)?, keys, "it {name}");
        assert_eq!(screenful.appeared()?, 0, "it {name}");
    }
    let pressed = |event: &String| event == "Pressed" || event.starts_with("PointerMoved");
    assert!(
        !page.events.try_iter().any(|event| pressed(&event)),
        "a script was taken for the user"
    );
    Ok(())
}

fn drives(
    page: &AgentPage,
    script: &str,
) -> TestResult {
    page.view.eval(script)?;
    page.answers.recv_timeout(PAGE_WAIT)?;
    Ok(())
}

fn a_page_nobody_pressed_in_opens_no_dialog(
    screen: &Screen,
    host: &Host,
    parent: u32,
) -> TestResult {
    let screenful = Screenful::watch(screen.root)?;
    let page = opened(host, parent, Opening::with_no_press(Visibility::Hidden))?;
    drives(&page, "print(); choose(); window.ipc.postMessage('asked')")?;
    assert_eq!(screenful.appeared()?, 0, "a dialog nobody asked for");
    page.view.destroy()?;
    Ok(())
}

fn a_list_an_agent_could_not_open_opens_when_the_user_presses_it(
    connection: &RustConnection,
    screen: &Screen,
    host: &Host,
    parent: u32,
) -> TestResult {
    let page = opened(host, parent, Opening::heard(Visibility::Shown))?;
    let screenful = Screenful::watch(screen.root)?;
    drives(&page, &eval_script("fill", LIST_FILLS_THE_PAGE))?;
    drives(&page, &agent_script("see", "snapshot", &json!({})))?;
    drives(
        &page,
        &agent_script("click", "click", &json!({"ref": "e6"})),
    )?;
    assert_eq!(screenful.appeared()?, 0, "the agent's click");
    let next = screenful.next();
    connection.warp_pointer(NONE, parent, 0, 0, 0, 0, INSIDE, INSIDE)?;
    press(connection, screen)?;
    assert_eq!(next.recv_timeout(KEY_WAIT), Ok(()), "the user's press");
    type_key(connection, screen, KEYCODE_ESCAPE)?;
    page.view.destroy()?;
    Ok(())
}

fn an_agent_s_page_never_takes_the_keyboard(
    connection: &RustConnection,
    screen: &Screen,
    host: &Host,
    parent: u32,
) -> TestResult {
    let (typing, messages) = page_in(host, parent, Visibility::Shown)?;
    park_pointer_outside(connection, screen)?;
    typing.focus()?;
    wait_for(&messages, "has focus true", KEY_WAIT)?;
    let keys = holder(connection)?;
    for visibility in [Visibility::Hidden, Visibility::Shown] {
        let screenful = Screenful::watch(screen.root)?;
        let page = opened(host, parent, Opening::heard(visibility))?;
        works(connection, &page, (keys, &screenful))?;
        page.view.destroy()?;
        typing.eval("window.ipc.postMessage('asked')")?;
        wait_for(&messages, "asked", PAGE_WAIT)?;
        assert_eq!(holder(connection)?, keys, "it closes");
    }
    type_key(connection, screen, KEYCODE_A)?;
    let heard = std::iter::from_fn(|| messages.recv_timeout(KEY_WAIT).ok());
    let first = heard
        .into_iter()
        .find(|text| text == LOST || text == "key a");
    assert_eq!(first.as_deref(), Some("key a"), "still typing there");
    typing.destroy()?;
    Ok(())
}

pub(super) fn an_agent_s_page_takes_nothing(
    connection: &RustConnection,
    screen: &Screen,
    host: &Host,
    parent: u32,
) -> TestResult {
    an_agent_s_page_never_takes_the_keyboard(connection, screen, host, parent)?;
    a_page_nobody_pressed_in_opens_no_dialog(screen, host, parent)?;
    a_list_an_agent_could_not_open_opens_when_the_user_presses_it(connection, screen, host, parent)
}
