use std::sync::Arc;

use browser::{BROWSER_PANE_TYPE, PageUpdate, PageUrl};
use protocol::{PaneState, PaneTypeId};
use webview::{IpcHandler, PageEvent, PageHandler};

use crate::pane_host::slot::holder::owner::Owner;
use crate::pane_host::slot::inbox::host::host_report::HostReport;
use crate::pane_host::slot::inbox::inbound::Inbound;
use crate::pane_host::slot::spawn::request::BLANK_URL;

const URL_KEY: &str = "url";

pub(crate) fn is_browser(type_id: &PaneTypeId) -> bool {
    type_id.as_str() == BROWSER_PANE_TYPE
}

pub(crate) fn first_url(state: Option<&PaneState>) -> String {
    state
        .and_then(|state| state.as_value().get(URL_KEY))
        .and_then(serde_json::Value::as_str)
        .and_then(|wanted| PageUrl::parse(wanted).ok())
        .map_or_else(|| BLANK_URL.to_owned(), |url| url.as_str().to_owned())
}

pub(crate) fn page_handler(
    owner: Owner,
    sink: async_channel::Sender<Inbound>,
) -> PageHandler {
    Arc::new(move |event| on_page(&owner, &sink, event))
}

pub(crate) fn pick_handler(
    owner: Owner,
    sink: async_channel::Sender<Inbound>,
) -> IpcHandler {
    Arc::new(move |text| forward_pick(&owner, &sink, &text))
}

fn forward_pick(
    owner: &Owner,
    sink: &async_channel::Sender<Inbound>,
    text: &str,
) {
    if let Some(update) = PageUpdate::from_page_message(text) {
        send_update(owner, sink, update);
    }
}

fn send_update(
    owner: &Owner,
    sink: &async_channel::Sender<Inbound>,
    update: PageUpdate,
) {
    send_report(owner, sink, HostReport::Browser(update));
}

fn send_report(
    owner: &Owner,
    sink: &async_channel::Sender<Inbound>,
    report: HostReport,
) {
    let Some(pane) = owner.current() else {
        return;
    };
    if sink.try_send(Inbound::host(pane, report)).is_err() {
        tracing::debug!("pane host inbox is full or closed; dropping a page update");
    }
}

fn on_page(
    owner: &Owner,
    sink: &async_channel::Sender<Inbound>,
    event: PageEvent,
) -> bool {
    if let PageEvent::Loading(_) = event {
        owner.take_press();
    }
    let update = match event {
        PageEvent::Navigating(url) => return PageUrl::is_loadable(&url),
        PageEvent::Loading(url) if PageUrl::is_loadable(&url) => PageUpdate::Loading { url },
        PageEvent::Loaded(url) if PageUrl::is_loadable(&url) => PageUpdate::Loaded { url },
        PageEvent::Moved(url) if PageUrl::is_loadable(&url) => PageUpdate::Moved { url },
        PageEvent::Title(title) => PageUpdate::title(&title),
        PageEvent::Unreached(reason) => PageUpdate::unreached(&reason),
        PageEvent::Pressed => {
            owner.press();
            return true;
        },
        PageEvent::DialogAsked => return owner.take_press(),
        PageEvent::NewWindow(url) if PageUrl::is_loadable(&url) && owner.take_press() => {
            send_report(owner, sink, HostReport::NewWindow(url));
            return true;
        },
        _ => return true,
    };
    send_update(owner, sink, update);
    true
}

#[cfg(test)]
mod tests {
    use protocol::PaneId;

    use super::*;

    fn update_of(
        pane: &str,
        update: PageUpdate,
    ) -> Inbound {
        Inbound::host(PaneId::new(pane).unwrap(), HostReport::Browser(update))
    }

    #[test]
    fn a_browser_pane_loads_only_what_a_browser_may_load() {
        let cases = [
            ("https://example.com/", "https://example.com/"),
            ("file:///etc/passwd", BLANK_URL),
            ("crowbar://local/panes/core/chat/index.html", BLANK_URL),
        ];
        for (wanted, expected) in cases {
            let state = PaneState::new(serde_json::json!({ "url": wanted })).unwrap();
            assert_eq!(first_url(Some(&state)), expected, "{wanted}");
        }
        assert_eq!(first_url(None), BLANK_URL);
    }

    #[test]
    fn page_events_reach_the_owner_and_forbidden_navigation_is_cancelled() {
        let (sink, inbox) = async_channel::bounded(8);
        let owner = Owner::default();
        let handler = page_handler(owner.clone(), sink);
        assert!(handler(PageEvent::Loaded("https://a.test/".into())));
        assert!(inbox.try_recv().is_err(), "nobody owns the view yet");
        owner.assign(PaneId::new("p1").unwrap());
        assert!(handler(PageEvent::Title("hi".into())));
        assert!(handler(PageEvent::Loaded("file:///etc/passwd".into())));
        assert!(handler(PageEvent::Unreached("no such server".into())));
        assert_eq!(
            std::iter::from_fn(|| inbox.try_recv().ok()).collect::<Vec<_>>(),
            [
                update_of("p1", PageUpdate::title("hi")),
                update_of("p1", PageUpdate::unreached("no such server")),
            ],
            "the title and the failure, and no page the browser may not load"
        );
        for url in [
            "file:///etc/passwd",
            "crowbar://local/x",
            "javascript:alert(1)",
        ] {
            assert!(!handler(PageEvent::Navigating(url.into())), "{url}");
        }
        assert!(handler(PageEvent::Navigating("https://a.test/".into())));
    }

    #[test]
    fn a_page_opens_one_window_or_dialog_for_each_press_and_none_without_one() {
        let (sink, inbox) = async_channel::bounded(8);
        let owner = Owner::default();
        owner.assign(PaneId::new("p1").unwrap());
        let handler = page_handler(owner, sink);
        let ask = || handler(PageEvent::NewWindow("https://a.test/".into()));
        ask();
        assert!(inbox.try_recv().is_err(), "nobody pressed");
        handler(PageEvent::Pressed);
        ask();
        ask();
        let opened = std::iter::from_fn(|| inbox.try_recv().ok()).count();
        assert_eq!(opened, 1, "one window for one press");
        let shown = || handler(PageEvent::DialogAsked);
        assert!(!shown(), "nobody pressed again");
        handler(PageEvent::Pressed);
        assert_eq!([shown(), shown()], [true, false], "nor two dialogs");
    }

    #[test]
    fn a_press_does_not_outlive_the_page_it_was_made_on() {
        let (sink, inbox) = async_channel::bounded(8);
        let owner = Owner::default();
        owner.assign(PaneId::new("p1").unwrap());
        let handler = page_handler(owner, sink);
        let asked = HostReport::NewWindow("https://a.test/".into());
        let window = Inbound::host(PaneId::new("p1").unwrap(), asked);
        handler(PageEvent::Pressed);
        handler(PageEvent::Loading("https://b.test/".into()));
        handler(PageEvent::NewWindow("https://a.test/".into()));
        let opened = std::iter::from_fn(|| inbox.try_recv().ok())
            .filter(|heard| *heard == window)
            .count();
        assert_eq!(opened, 0);
    }

    #[test]
    fn a_page_can_post_only_the_result_of_a_pick() {
        let (sink, inbox) = async_channel::bounded(8);
        let owner = Owner::default();
        owner.assign(PaneId::new("p1").unwrap());
        let handler = pick_handler(owner, sink);
        handler(r#"{"page":"loaded","url":"https://a.test/"}"#.into());
        handler(r#"{"sdk":1,"kind":"command.run","command":"x"}"#.into());
        assert!(inbox.try_recv().is_err(), "foreign posts are dropped");
        handler(r#"{"crowbarPick":{"result":null}}"#.into());
        assert_eq!(
            inbox.try_recv().ok(),
            Some(update_of("p1", PageUpdate::PickEnded))
        );
    }
}
