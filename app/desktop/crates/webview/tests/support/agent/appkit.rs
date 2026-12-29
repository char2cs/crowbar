use std::sync::{Arc, mpsc};

use objc2::MainThreadMarker;
use objc2::rc::Retained;
use objc2_app_kit::{NSApplication, NSWindow};
use webview::{Config, Handle, Host, Kind, PageEvent, Visibility};

use crate::agent_page::{refused, scripts};
use crate::agent_site::site;
use crate::appkit::{APP_PAGE, FIRST_SITE, Shown, ask, parent_of, show, square, until};

const HALF_TYPED: &str =
    "field.value = 'half a line'; field.focus(); field.setSelectionRange(2, 6); 0";
const ROUND_TRIP: &str = "window.ipc.postMessage('asked')";
const CARET: &str =
    "[document.activeElement.id, field.value, field.selectionStart, field.selectionEnd].join()";

#[derive(Debug, PartialEq)]
struct Keys {
    responder: Option<usize>,
    caret: String,
    active: bool,
}

struct AgentPage {
    view: Handle,
    answers: mpsc::Receiver<String>,
    events: mpsc::Receiver<PageEvent>,
}

impl AgentPage {
    fn answered(
        &self,
        (name, script): (&str, &str),
    ) -> Result<(), String> {
        self.view.eval(script).map_err(|error| error.to_string())?;
        let answer = until(|| self.answers.try_recv().ok())?;
        if refused(&answer) {
            return Err(format!("{name}: {answer}"));
        }
        Ok(())
    }
}

fn keys(
    window: &NSWindow,
    typing: &Shown,
) -> Result<Keys, String> {
    let caret = ask(typing, CARET)?;
    let responder = window.firstResponder();
    Ok(Keys {
        responder: responder.map(|responder| Retained::as_ptr(&responder).addr()),
        caret,
        active: NSApplication::sharedApplication(MainThreadMarker::from(window)).isActive(),
    })
}

fn opened(
    host: &Host,
    window: &NSWindow,
    visibility: Visibility,
) -> Result<AgentPage, String> {
    let (said, answers) = mpsc::channel();
    let (heard, events) = mpsc::channel();
    let config = Config {
        url: FIRST_SITE.into(),
        bounds: square(),
        kind: Kind::Browser,
        visibility,
        background: None,
        initialization_script: None,
        on_ipc: Arc::new(move |text| said.send(text).unwrap_or_default()),
        on_page: Some(Arc::new(move |event| heard.send(event).is_ok())),
    };
    let (parent, _) = parent_of(window)?;
    let view = host
        .create_in(parent, config)
        .map_err(|error| error.to_string())?;
    let url = site().map_err(|error| error.to_string())?;
    view.navigate(&url).map_err(|error| error.to_string())?;
    let title = PageEvent::Title("focused".into());
    until(|| events.try_iter().find(|event| *event == title))?;
    let page = AgentPage {
        view,
        answers,
        events,
    };
    page.answered(("reports its focus", ROUND_TRIP))?;
    Ok(page)
}

fn same(
    what: &str,
    now: &Keys,
    before: &Keys,
) -> Result<(), String> {
    (now == before).then_some(()).ok_or_else(|| {
        format!("an agent's page {what}: the keyboard went from {before:?} to {now:?}")
    })
}

fn works(
    window: &NSWindow,
    page: &AgentPage,
    (typing, before): (&Shown, &Keys),
) -> Result<(), String> {
    for (name, script) in scripts() {
        page.answered((name, &script))?;
        same(name, &keys(window, typing)?, before)?;
    }
    let by_hand =
        |event: &PageEvent| matches!(event, PageEvent::Pressed | PageEvent::PointerMoved { .. });
    match page.events.try_iter().find(by_hand) {
        Some(event) => Err(format!("a script was taken for the user: {event:?}")),
        None => Ok(()),
    }
}

pub(crate) fn an_agent_s_page_never_takes_the_keyboard(
    host: &Host,
    window: &NSWindow,
) -> Result<(), String> {
    let typing = show(host, window, (Kind::Core, APP_PAGE))?;
    typing.view.focus().map_err(|error| error.to_string())?;
    ask(&typing, HALF_TYPED)?;
    let before = keys(window, &typing)?;
    for visibility in [Visibility::Hidden, Visibility::Shown] {
        let page = opened(host, window, visibility)?;
        same("opens", &keys(window, &typing)?, &before)?;
        works(window, &page, (&typing, &before))?;
        page.view.destroy().map_err(|error| error.to_string())?;
        same("closes", &keys(window, &typing)?, &before)?;
    }
    typing.view.destroy().map_err(|error| error.to_string())
}
