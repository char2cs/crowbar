#[cfg(target_os = "macos")]
fn main() -> Result<(), String> {
    if std::env::args().any(|arg| arg == "--ignored" || arg == "--include-ignored") {
        return appkit::run();
    }
    Ok(())
}

#[cfg(not(target_os = "macos"))]
fn main() {}

#[cfg(target_os = "macos")]
mod appkit {
    use std::sync::{Arc, mpsc};

    use objc2::MainThreadMarker;
    use objc2::rc::Retained;
    use objc2_app_kit::{
        NSApplication, NSApplicationActivationPolicy, NSEvent, NSEventModifierFlags, NSEventType,
        NSView, NSViewController, NSWindow,
    };
    use objc2_foundation::{NSComparisonResult, NSDate, NSPoint, NSRunLoop, NSSize, NSString};
    use webview::{
        Bounds, Config, Handle, Host, HostConfig, Kind, PageEvent, PageHandler, ParentWindow,
        ProtocolHandler, ProtocolRequest, ProtocolResponder, ProtocolResponse, Visibility,
    };

    const PATIENCE: f64 = 20.0;
    const TURN: f64 = 0.02;
    const SIDE: f64 = 300.0;
    const APP_PAGE: &str = "crowbar://test/page";
    const FIRST_SITE: &str = "about:blank";
    const SECOND_SITE: &str = "data:text/html,second";
    const BODY: &str = "<input id=field>";
    const BACKSPACE: (&str, u16) = ("\u{7f}", 51);
    const LEFT_ARROW: (&str, u16) = ("\u{f702}", 123);

    enum Gesture {
        Script(&'static str),
        Key((&'static str, u16), NSEventModifierFlags),
    }

    struct Page;

    impl ProtocolHandler for Page {
        fn handle(
            &self,
            _request: ProtocolRequest,
            respond: ProtocolResponder,
        ) {
            respond(ProtocolResponse {
                status: 200,
                headers: vec![("content-type".into(), "text/html".into())],
                body: BODY.as_bytes().to_vec(),
            });
        }
    }

    struct Shown {
        view: Handle,
        loaded: mpsc::Receiver<String>,
    }

    fn until<T>(mut ready: impl FnMut() -> Option<T>) -> Result<T, String> {
        let deadline = NSDate::dateWithTimeIntervalSinceNow(PATIENCE);
        while NSDate::now().compare(&deadline) == NSComparisonResult::Ascending {
            match ready() {
                Some(found) => return Ok(found),
                None => turn(),
            }
        }
        Err("the page never answered".into())
    }

    fn turn() {
        NSRunLoop::currentRunLoop().runUntilDate(&NSDate::dateWithTimeIntervalSinceNow(TURN));
    }

    fn report_loads(sink: mpsc::Sender<String>) -> PageHandler {
        Arc::new(move |event| match event {
            PageEvent::Loaded(url) => sink.send(url).is_ok(),
            _ => true,
        })
    }

    fn wait_for_load(
        shown: &Shown,
        url: &str,
    ) -> Result<(), String> {
        until(|| shown.loaded.try_iter().find(|loaded| loaded == url))
            .map(drop)
            .map_err(|error| format!("loading {url}: {error}"))
    }

    fn ask(
        shown: &Shown,
        script: &str,
    ) -> Result<String, String> {
        let (sink, answers) = mpsc::channel();
        shown
            .view
            .ask(script, move |answer| sink.send(answer).unwrap_or_default())
            .map_err(|error| error.to_string())?;
        until(|| answers.try_recv().ok())
    }

    fn square() -> Bounds {
        Bounds {
            x: 0.0,
            y: 0.0,
            width: SIDE,
            height: SIDE,
        }
    }

    fn show(
        host: &Host,
        window: &NSWindow,
        (kind, page): (Kind, &str),
    ) -> Result<Shown, String> {
        let content = window.contentView().ok_or("the window has no content")?;
        let (sink, loaded) = mpsc::channel();
        let config = Config {
            url: FIRST_SITE.into(),
            bounds: square(),
            kind,
            visibility: Visibility::Shown,
            background: None,
            initialization_script: None,
            on_ipc: Arc::new(|_| {}),
            on_page: Some(report_loads(sink)),
        };
        let parent = ParentWindow::AppKit(Retained::as_ptr(&content).addr());
        let view = host
            .create_in(parent, config)
            .map_err(|error| error.to_string())?;
        let shown = Shown { view, loaded };
        wait_for_load(&shown, FIRST_SITE)?;
        shown
            .view
            .navigate(page)
            .map_err(|error| error.to_string())?;
        wait_for_load(&shown, page)?;
        Ok(shown)
    }

    fn make(
        window: &NSWindow,
        shown: &Shown,
        gesture: &Gesture,
    ) -> Result<(), String> {
        shown.view.focus().map_err(|error| error.to_string())?;
        let ((characters, code), modifiers) = match gesture {
            Gesture::Script(script) => {
                return shown.view.eval(script).map_err(|error| error.to_string());
            },
            Gesture::Key(key, modifiers) => (*key, *modifiers),
        };
        let characters = NSString::from_str(characters);
        let event = NSEvent::keyEventWithType_location_modifierFlags_timestamp_windowNumber_context_characters_charactersIgnoringModifiers_isARepeat_keyCode(
            NSEventType::KeyDown,
            NSPoint::new(0.0, 0.0),
            modifiers,
            0.0,
            window.windowNumber(),
            None,
            &characters,
            &characters,
            false,
            code,
        )
        .ok_or("no key event")?;
        window.sendEvent(&event);
        Ok(())
    }

    fn hidden_window(main_thread: MainThreadMarker) -> Retained<NSWindow> {
        NSApplication::sharedApplication(main_thread)
            .setActivationPolicy(NSApplicationActivationPolicy::Prohibited);
        let content = NSView::new(main_thread);
        content.setFrameSize(NSSize::new(SIDE, SIDE));
        let controller = NSViewController::new(main_thread);
        controller.setView(&content);
        NSWindow::windowWithContentViewController(&controller)
    }

    fn an_app_page_stays_while_a_browser_page_goes_back(
        host: &Host,
        window: &NSWindow,
    ) -> Result<(), String> {
        let cases = [
            ("history.back()", Gesture::Script("history.back()")),
            (
                "Backspace",
                Gesture::Key(BACKSPACE, NSEventModifierFlags::empty()),
            ),
            (
                "Cmd-Left",
                Gesture::Key(
                    LEFT_ARROW,
                    NSEventModifierFlags::Command | NSEventModifierFlags::Function,
                ),
            ),
        ];
        cases
            .iter()
            .try_for_each(|(name, gesture)| walks_back(host, window, (name, gesture)))
    }

    fn walks_back(
        host: &Host,
        window: &NSWindow,
        (name, gesture): (&str, &Gesture),
    ) -> Result<(), String> {
        let app = show(host, window, (Kind::Core, APP_PAGE))?;
        let site = show(host, window, (Kind::Browser, SECOND_SITE))?;
        make(window, &app, gesture)?;
        make(window, &site, gesture)?;
        wait_for_load(&site, FIRST_SITE)
            .map_err(|error| format!("{name} in a browser page: {error}"))?;
        let at = ask(&app, "location.href")?.replace('\\', "");
        if at == format!("\"{APP_PAGE}\"") {
            return Ok(());
        }
        Err(format!("{name} took an app page to {at}"))
    }

    fn backspace_still_deletes_in_a_field(
        host: &Host,
        window: &NSWindow,
    ) -> Result<(), String> {
        let app = show(host, window, (Kind::Core, APP_PAGE))?;
        ask(
            &app,
            "field.value='ab';field.focus();field.setSelectionRange(2,2)",
        )?;
        make(
            window,
            &app,
            &Gesture::Key(BACKSPACE, NSEventModifierFlags::empty()),
        )?;
        let left = ask(&app, "field.value")?;
        if left == "\"a\"" {
            return Ok(());
        }
        Err(format!("Backspace left {left} in the field"))
    }

    pub(crate) fn run() -> Result<(), String> {
        let main_thread =
            MainThreadMarker::new().ok_or("the web view cases must run on the main thread")?;
        let window = hidden_window(main_thread);
        let host = Host::native(HostConfig {
            scheme: "crowbar".into(),
            protocol: Arc::new(Page),
            data_dir: None,
        })
        .map_err(|error| error.to_string())?;
        backspace_still_deletes_in_a_field(&host, &window)?;
        an_app_page_stays_while_a_browser_page_goes_back(&host, &window)
    }
}
