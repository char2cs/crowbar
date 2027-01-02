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
#[path = "support/agent/page.rs"]
mod agent_page;
#[cfg(target_os = "macos")]
#[path = "support/agent/appkit.rs"]
mod agent_page_appkit;
#[cfg(target_os = "macos")]
#[path = "support/real_infra/agent_site.rs"]
mod agent_site;
#[cfg(target_os = "macos")]
#[path = "support/alert_level.rs"]
mod alert_level;

#[cfg(target_os = "macos")]
mod appkit {
    use std::sync::{Arc, mpsc};

    use objc2::MainThreadMarker;
    use objc2::rc::Retained;
    use objc2_app_kit::{
        NSApplication, NSApplicationActivationPolicy, NSBackingStoreType, NSEvent,
        NSEventModifierFlags, NSEventType, NSPanel, NSView, NSViewController, NSWindow,
        NSWindowStyleMask,
    };
    use objc2_foundation::{
        NSComparisonResult, NSDate, NSPoint, NSRect, NSRunLoop, NSSize, NSString,
    };
    use webview::{
        Bounds, ColorScheme, Config, Handle, Host, HostConfig, Kind, PageEvent, PageHandler,
        ParentWindow, ProtocolHandler, ProtocolRequest, ProtocolResponder, ProtocolResponse,
        Snapshot, Visibility,
    };

    const PATIENCE: f64 = 20.0;
    const TURN: f64 = 0.02;
    const SIDE: f64 = 300.0;
    pub(crate) const APP_PAGE: &str = "crowbar://test/page";
    pub(crate) const FIRST_SITE: &str = "about:blank";
    const SECOND_SITE: &str = "data:text/html,second";
    const BODY: &str = "<input id=field>";
    const FROM_A_WORKER: &str = "crowbar://test/from-a-worker";
    const UNANSWERED: &str = "crowbar://test/unanswered";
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
            request: ProtocolRequest,
            respond: ProtocolResponder,
        ) {
            let answer = ProtocolResponse {
                status: 200,
                headers: vec![("content-type".into(), "text/html".into())],
                body: BODY.as_bytes().to_vec(),
            };
            match request.uri.as_str() {
                UNANSWERED => drop(respond),
                FROM_A_WORKER => drop(std::thread::spawn(move || respond(answer))),
                _ => respond(answer),
            }
        }
    }

    pub(crate) struct Shown {
        pub(crate) view: Handle,
        loaded: mpsc::Receiver<String>,
    }

    pub(crate) fn until<T>(mut ready: impl FnMut() -> Option<T>) -> Result<T, String> {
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

    pub(crate) fn ask(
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

    pub(crate) fn square() -> Bounds {
        Bounds {
            x: 0.0,
            y: 0.0,
            width: SIDE,
            height: SIDE,
        }
    }

    pub(crate) fn show(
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

    const RED_CORNER: &str = "document.documentElement.style.background = 'transparent';
document.body.innerHTML = '<div style=\"position:fixed;left:0;top:0;width:100px;height:100px;background:#f00\"></div>';
'drawn'";
    const BYTES_PER_PIXEL: usize = 4;

    fn pixel(
        shot: &Snapshot,
        (x, y): (f64, f64),
        scale: f64,
    ) -> Option<[u8; BYTES_PER_PIXEL]> {
        let across = usize::try_from(shot.width).ok()?;
        let at = |point: f64| format!("{:.0}", point * scale).parse::<usize>().ok();
        let start = (at(y)? * across + at(x)?) * BYTES_PER_PIXEL;
        shot.bgra
            .get(start..start + BYTES_PER_PIXEL)?
            .try_into()
            .ok()
    }

    fn a_see_through_page_is_pictured_whole_with_its_clear_ground(
        host: &Host,
        window: &NSWindow,
    ) -> Result<(), String> {
        let app = show(host, window, (Kind::Core, APP_PAGE))?;
        ask(&app, RED_CORNER)?;
        let (sink, shots) = mpsc::channel();
        app.view
            .capture(move |shot| sink.send(shot).unwrap_or_default())
            .map_err(|error| error.to_string())?;
        let shot = until(|| shots.try_recv().ok())?.ok_or("no picture was drawn")?;
        let scale = window.backingScaleFactor();
        let side = format!("{:.0}", SIDE * scale);
        if (shot.width.to_string(), shot.height.to_string()) != (side.clone(), side) {
            return Err(format!(
                "pictured at {}x{} for scale {scale}",
                shot.width, shot.height
            ));
        }
        let red = pixel(&shot, (10.0, 10.0), scale).ok_or("no corner pixel")?;
        let clear = pixel(&shot, (200.0, 200.0), scale).ok_or("no ground pixel")?;
        let [blue, green, red_channel, alpha] = red;
        let pure_red = alpha == u8::MAX && red_channel > 200 && green < 60 && blue < 60;
        if !pure_red {
            return Err(format!("the corner reads {red:?}"));
        }
        if clear[3] != 0 {
            return Err(format!("the ground reads {clear:?}"));
        }
        Ok(())
    }

    const WEARS_DARK: &str = "matchMedia('(prefers-color-scheme: dark)').matches";

    fn every_page_wears_the_app_s_scheme_whatever_the_system_s_is(
        host: &Host,
        window: &NSWindow,
    ) -> Result<(), String> {
        let open = show(host, window, (Kind::Core, APP_PAGE))?;
        for (scheme, wanted) in [(ColorScheme::Dark, "true"), (ColorScheme::Light, "false")] {
            host.desktop()
                .draw_widgets_in(scheme)
                .map_err(|error| error.to_string())?;
            let made_later = show(host, window, (Kind::Core, APP_PAGE))?;
            wears(&open, wanted).map_err(|_| format!("an open page is not {scheme:?}"))?;
            wears(&made_later, wanted).map_err(|_| format!("a new page is not {scheme:?}"))?;
        }
        Ok(())
    }

    fn wears(
        page: &Shown,
        wanted: &str,
    ) -> Result<(), String> {
        until(|| (ask(page, WEARS_DARK).as_deref() == Ok(wanted)).then_some(()))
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

    fn panel(main_thread: MainThreadMarker) -> Retained<NSPanel> {
        let frame = NSRect::new(NSPoint::new(0.0, 0.0), NSSize::new(SIDE, SIDE));
        NSPanel::initWithContentRect_styleMask_backing_defer(
            main_thread.alloc(),
            frame,
            NSWindowStyleMask::Titled,
            NSBackingStoreType::Buffered,
            false,
        )
    }

    pub(crate) fn parent_of(window: &NSWindow) -> Result<(ParentWindow, Retained<NSView>), String> {
        let content = window.contentView().ok_or("the window has no content")?;
        Ok((
            ParentWindow::AppKit(Retained::as_ptr(&content).addr()),
            content,
        ))
    }

    fn cut_through_at_the_hole_only(
        content: &NSView,
        shown: &Shown,
    ) -> Result<(), String> {
        let hole = Bounds {
            x: 10.0,
            y: 10.0,
            width: 50.0,
            height: 50.0,
        };
        shown
            .view
            .set_cutout(Some(hole))
            .map_err(|error| error.to_string())?;
        let hit = |x: f64, y: f64| content.hitTest(NSPoint::new(x, SIDE - y));
        let is_content = |view: &Retained<NSView>| {
            std::ptr::eq(Retained::as_ptr(view), std::ptr::from_ref(content))
        };
        let in_hole = hit(35.0, 35.0).is_some_and(|view| is_content(&view));
        let on_page = hit(200.0, 200.0)
            .is_some_and(|view| !is_content(&view) && view.isDescendantOf(content));
        match (in_hole, on_page) {
            (true, true) => Ok(()),
            found => Err(format!("(hole passes, page takes) the pointer: {found:?}")),
        }
    }

    fn a_page_moved_to_another_window_lives_on_there(
        host: &Host,
        main_thread: MainThreadMarker,
    ) -> Result<(), String> {
        let old = panel(main_thread);
        let app = show(host, &old, (Kind::Core, APP_PAGE))?;
        ask(&app, "window.kept = 41")?;
        let new = panel(main_thread);
        let (parent, content) = parent_of(&new)?;
        app.view
            .move_to(parent)
            .map_err(|error| error.to_string())?;
        old.close();
        drop(old);
        let kept = ask(&app, "window.kept + 1")?;
        if kept != "42" {
            return Err(format!("the moved page kept {kept}"));
        }
        ask(
            &app,
            "field.value='ab';field.focus();field.setSelectionRange(2,2)",
        )?;
        make(
            &new,
            &app,
            &Gesture::Key(BACKSPACE, NSEventModifierFlags::empty()),
        )?;
        let left = ask(&app, "field.value")?;
        if left != "\"a\"" {
            return Err(format!("Backspace in the new window left {left}"));
        }
        cut_through_at_the_hole_only(&content, &app)?;
        if let Some(loaded) = app.loaded.try_iter().next() {
            return Err(format!("the move loaded {loaded} again"));
        }
        app.view.destroy().map_err(|error| error.to_string())
    }

    fn status_of(
        app: &Shown,
        url: &str,
    ) -> Result<String, String> {
        ask(
            app,
            &format!("window.got = 0; fetch('{url}').then(r => window.got = r.status); 0"),
        )?;
        until(|| ask(app, "window.got").ok().filter(|got| got != "0"))
    }

    fn a_page_gets_the_answer_a_worker_thread_gives(
        host: &Host,
        window: &NSWindow,
    ) -> Result<(), String> {
        let app = show(host, window, (Kind::Core, APP_PAGE))?;
        let got = status_of(&app, FROM_A_WORKER)
            .map_err(|error| format!("a worker's answer: {error}"))?;
        if got == "200" {
            return Ok(());
        }
        Err(format!("a worker's answer arrived as {got}"))
    }

    fn a_request_nobody_answers_fails_instead_of_hanging(
        host: &Host,
        window: &NSWindow,
    ) -> Result<(), String> {
        let app = show(host, window, (Kind::Core, APP_PAGE))?;
        let got = status_of(&app, UNANSWERED)
            .map_err(|error| format!("an unanswered request: {error}"))?;
        if got == "500" {
            return Ok(());
        }
        Err(format!("an unanswered request got {got}"))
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
        crate::alert_level::a_question_opens_above_a_floating_window(&host, main_thread)?;
        crate::alert_level::a_closed_window_cancels_its_questions(&host, main_thread)?;
        a_page_gets_the_answer_a_worker_thread_gives(&host, &window)?;
        a_request_nobody_answers_fails_instead_of_hanging(&host, &window)?;
        a_see_through_page_is_pictured_whole_with_its_clear_ground(&host, &window)?;
        backspace_still_deletes_in_a_field(&host, &window)?;
        crate::agent_page_appkit::an_agent_s_page_never_takes_the_keyboard(&host, &window)?;
        a_page_moved_to_another_window_lives_on_there(&host, main_thread)?;
        every_page_wears_the_app_s_scheme_whatever_the_system_s_is(&host, &window)?;
        an_app_page_stays_while_a_browser_page_goes_back(&host, &window)
    }
}
