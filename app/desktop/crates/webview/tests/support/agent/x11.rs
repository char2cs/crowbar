use std::sync::mpsc;

use webview::{Bounds, Config, Handle, Host, Kind, ParentWindow, Visibility};
use x11rb::protocol::xproto::{ConnectionExt as _, Screen};
use x11rb::rust_connection::RustConnection;

use super::agent_page::{refused, scripts};
use super::agent_site::site;
use super::{
    KEY_WAIT, KEYCODE_A, PAGE_WAIT, SIDE, TestResult, forward_to, page_in, park_pointer_outside,
    report_to, type_key, wait_for,
};

const LOST: &str = "has focus false";

struct AgentPage {
    view: Handle,
    answers: mpsc::Receiver<String>,
    events: mpsc::Receiver<String>,
}

fn opened(
    host: &Host,
    parent: u32,
    visibility: Visibility,
) -> TestResult<AgentPage> {
    let (said, answers) = mpsc::channel();
    let (heard, events) = mpsc::channel();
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
        visibility,
        background: None,
        initialization_script: None,
        on_ipc: forward_to(said),
        on_page: Some(report_to(heard)),
    };
    let view = host.create_in(ParentWindow::X11(parent), config)?;
    wait_for(&events, "Title(\"site\")", PAGE_WAIT)?;
    Ok(AgentPage {
        view,
        answers,
        events,
    })
}

fn holder(connection: &RustConnection) -> TestResult<u32> {
    Ok(connection.get_input_focus()?.reply()?.focus)
}

fn works(
    connection: &RustConnection,
    page: &AgentPage,
    keys: u32,
) -> TestResult {
    assert_eq!(holder(connection)?, keys, "it opens");
    for (name, script) in scripts() {
        page.view.eval(&script)?;
        let answer = page.answers.recv_timeout(PAGE_WAIT)?;
        assert!(!refused(&answer), "{name}: {answer}");
        assert_eq!(holder(connection)?, keys, "it {name}");
    }
    let pressed = |event: &String| event == "Pressed" || event.starts_with("PointerMoved");
    assert!(!page.events.try_iter().any(|event| pressed(&event)));
    Ok(())
}

pub(super) fn an_agent_s_page_never_takes_the_keyboard(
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
        let page = opened(host, parent, visibility)?;
        works(connection, &page, keys)?;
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
