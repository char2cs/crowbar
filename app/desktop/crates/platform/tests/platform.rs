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
    use std::cell::{Cell, RefCell};
    use std::rc::Rc;

    use objc2::rc::Retained;
    use objc2::{DefinedClass as _, MainThreadMarker, MainThreadOnly, define_class, msg_send};
    use objc2_app_kit::{
        NSAppearanceCustomization as _, NSApplication, NSEvent, NSEventMask, NSEventModifierFlags,
        NSEventType, NSMenu, NSView, NSViewController, NSWindow,
    };
    use objc2_core_graphics::{CGEvent, CGEventField, CGScrollEventUnit};
    use objc2_foundation::{NSDate, NSPoint, NSRect, NSSize, ns_string};
    use platform::{
        AppkitParent, ClipShape, ContextMenu, Frost, MenuRow, PageClip, ScrollMonitor, ScrollPhase,
        ScrollSample, ScrollVerdict,
    };
    use raw_window_handle::{HasWindowHandle, RawWindowHandle};

    pub(crate) fn run() -> Result<(), String> {
        let main_thread =
            MainThreadMarker::new().ok_or("the AppKit cases must run on the main thread")?;
        a_focused_page_keeps_all_but_chords_from_the_view_holding_it(main_thread)?;
        finds_a_nested_view_of_an_open_window_and_presents_it(main_thread)?;
        a_view_no_open_window_shows_is_not_found(main_thread)?;
        frosting_puts_one_blur_view_under_the_window_s_content(main_thread)?;
        a_page_clip_takes_the_pointer_only_where_its_page_shows(main_thread)?;
        a_page_clip_wears_a_mask_that_counts_from_its_top(main_thread)?;
        a_clip_clips_its_page(main_thread)?;
        a_page_clip_fades_to_the_opacity_it_is_given(main_thread)?;
        a_context_menu_draws_its_rows_and_names_the_one_picked(main_thread)?;
        a_context_menu_and_its_submenus_wear_the_tone_given(main_thread)?;
        a_scroll_s_window_view_is_found_from_any_view_of_it(main_thread)?;
        the_monitor_reports_scroll_and_momentum_phases(main_thread)?;
        a_swallowed_scroll_goes_no_further(main_thread)?;
        a_mouse_wheel_is_not_reported(main_thread)?;
        a_dropped_monitor_hears_nothing(main_thread)
    }

    #[derive(Default)]
    struct Taken {
        equivalents: Cell<u32>,
        presses: Cell<u32>,
    }

    define_class!(
        #[unsafe(super(NSView))]
        #[thread_kind = MainThreadOnly]
        #[ivars = Taken]
        struct Holder;

        impl Holder {
            #[unsafe(method(performKeyEquivalent:))]
            fn equivalent(&self, _event: &NSEvent) -> bool {
                self.ivars().equivalents.set(self.ivars().equivalents.get() + 1);
                false
            }

            #[unsafe(method(keyDown:))]
            fn press(&self, _event: &NSEvent) {
                self.ivars().presses.set(self.ivars().presses.get() + 1);
            }
        }
    );

    define_class!(
        #[unsafe(super(NSView))]
        #[thread_kind = MainThreadOnly]
        struct Typist;

        impl Typist {
            #[unsafe(method(acceptsFirstResponder))]
            fn accepts(&self) -> bool {
                true
            }
        }
    );

    fn key(flags: NSEventModifierFlags) -> Result<Retained<NSEvent>, String> {
        let characters = ns_string!("x");
        NSEvent::keyEventWithType_location_modifierFlags_timestamp_windowNumber_context_characters_charactersIgnoringModifiers_isARepeat_keyCode(
            NSEventType::KeyDown,
            NSPoint::new(0.0, 0.0),
            flags,
            0.0,
            0,
            None,
            characters,
            characters,
            false,
            0,
        )
        .ok_or("no key event".into())
    }

    struct Held {
        window: Retained<NSWindow>,
        holder: Retained<Holder>,
        page: Retained<Typist>,
        _clip: PageClip,
    }

    #[expect(unsafe_code, reason = "calls NSView's initializer")]
    fn holder_view(main_thread: MainThreadMarker) -> Retained<Holder> {
        let holder = Holder::alloc(main_thread).set_ivars(Taken::default());
        // SAFETY: `init` is NSView's initializer.
        unsafe { msg_send![super(holder), init] }
    }

    #[expect(unsafe_code, reason = "calls NSView's initializer")]
    fn typist_view(main_thread: MainThreadMarker) -> Retained<Typist> {
        let page = Typist::alloc(main_thread);
        // SAFETY: `init` is NSView's initializer.
        unsafe { msg_send![page, init] }
    }

    fn held_page(main_thread: MainThreadMarker) -> Result<Held, String> {
        let holder = holder_view(main_thread);
        let controller = NSViewController::new(main_thread);
        controller.setView(&holder);
        let window = NSWindow::windowWithContentViewController(&controller);
        let parent =
            AppkitParent::find(Retained::as_ptr(&holder).addr(), main_thread).ok_or("no parent")?;
        let clip = PageClip::within(&parent).map_err(|error| error.to_string())?;
        let page = typist_view(main_thread);
        view_of_clip(&holder)?.addSubview(&page);
        Ok(Held {
            window,
            holder,
            page,
            _clip: clip,
        })
    }

    #[expect(unsafe_code, reason = "calls NSView's key methods")]
    fn offer(
        holder: &NSView,
        focused: &NSView,
        event: &NSEvent,
    ) {
        // SAFETY: the selector takes the event; the view is live on the main thread.
        let _: bool = unsafe { msg_send![holder, performKeyEquivalent: event] };
        // SAFETY: as above.
        let (): () = unsafe { msg_send![focused, keyDown: event] };
    }

    fn reached(
        held: &Held,
        focused: &NSView,
        flags: NSEventModifierFlags,
    ) -> Result<(u32, u32), String> {
        let taken = held.holder.ivars();
        taken.equivalents.set(0);
        taken.presses.set(0);
        held.window.makeFirstResponder(Some(focused));
        offer(&held.holder, focused, &*key(flags)?);
        Ok((taken.equivalents.get(), taken.presses.get()))
    }

    fn expect_reached(
        held: &Held,
        (name, focused, flags): (&str, &NSView, NSEventModifierFlags),
        want: (u32, u32),
    ) -> Result<(), String> {
        let got = reached(held, focused, flags)?;
        if got == want {
            return Ok(());
        }
        Err(format!("{name} reached the holder {got:?}, not {want:?}"))
    }

    fn a_focused_page_keeps_all_but_chords_from_the_view_holding_it(
        main_thread: MainThreadMarker
    ) -> Result<(), String> {
        let held = held_page(main_thread)?;
        let arrow = NSEventModifierFlags::Function | NSEventModifierFlags::NumericPad;
        let kept = [
            ("an arrow", arrow),
            ("a selecting arrow", arrow | NSEventModifierFlags::Shift),
            ("a word arrow", arrow | NSEventModifierFlags::Option),
            ("an unused plain key", NSEventModifierFlags::empty()),
        ];
        for (name, flags) in kept {
            expect_reached(&held, (name, &held.page, flags), (0, 0))?;
        }
        let command = (
            "a command chord",
            &**held.page,
            NSEventModifierFlags::Command,
        );
        expect_reached(&held, command, (1, 1))?;
        let control = (
            "a control chord",
            &**held.page,
            NSEventModifierFlags::Control,
        );
        expect_reached(&held, control, (1, 1))?;
        expect_reached(
            &held,
            ("the holder's own arrow", &held.holder, arrow),
            (1, 1),
        )
    }

    fn a_scroll_s_window_view_is_found_from_any_view_of_it(
        main_thread: MainThreadMarker
    ) -> Result<(), String> {
        let content = NSView::new(main_thread);
        let drawn = NSView::new(main_thread);
        content.addSubview(&drawn);
        let controller = NSViewController::new(main_thread);
        controller.setView(&content);
        let _window = NSWindow::windowWithContentViewController(&controller);
        let want = Some(Retained::as_ptr(&content).addr());
        let found = ScrollMonitor::window_view_of(Retained::as_ptr(&drawn).addr());
        if found == want {
            return Ok(());
        }
        Err(format!("the window view of a nested view is {found:?}"))
    }

    const PATIENCE: f64 = 5.0;

    type Heard = Rc<RefCell<Vec<ScrollSample>>>;

    fn listening(answer: ScrollVerdict) -> Result<(Heard, ScrollMonitor), String> {
        let heard = Heard::default();
        let log = Rc::clone(&heard);
        let monitor = ScrollMonitor::watch(Box::new(move |sample| {
            log.borrow_mut().push(sample);
            answer
        }));
        Ok((heard, monitor.map_err(|error| error.to_string())?))
    }

    fn scroll(
        (touch, momentum): (i64, i64),
        (units, down): (CGScrollEventUnit, i32),
    ) -> Result<Retained<NSEvent>, String> {
        let event = CGEvent::new_scroll_wheel_event2(None, units, 2, down, 0, 0)
            .ok_or("no scroll event")?;
        let continuous = i64::from(units == CGScrollEventUnit::Pixel);
        let fields = [
            (CGEventField::ScrollWheelEventIsContinuous, continuous),
            (CGEventField::ScrollWheelEventScrollPhase, touch),
            (CGEventField::ScrollWheelEventMomentumPhase, momentum),
        ];
        for (field, value) in fields {
            CGEvent::set_integer_value_field(Some(&event), field, value);
        }
        NSEvent::eventWithCGEvent(&event).ok_or("no AppKit event".into())
    }

    fn swipe(phases: &[(i64, i64)]) -> Result<Vec<Retained<NSEvent>>, String> {
        let pixels = (CGScrollEventUnit::Pixel, -10);
        phases.iter().map(|phase| scroll(*phase, pixels)).collect()
    }

    fn end_marker() -> Result<Retained<NSEvent>, String> {
        NSEvent::otherEventWithType_location_modifierFlags_timestamp_windowNumber_context_subtype_data1_data2(
            NSEventType::ApplicationDefined,
            NSPoint::ZERO,
            NSEventModifierFlags::empty(),
            0.0,
            0,
            None,
            0,
            0,
            0,
        )
        .ok_or("no end marker".into())
    }

    fn delivered(
        main_thread: MainThreadMarker,
        events: &[Retained<NSEvent>],
    ) -> Result<(), String> {
        let app = NSApplication::sharedApplication(main_thread);
        for event in events {
            app.postEvent_atStart(event, false);
        }
        app.postEvent_atStart(&*end_marker()?, false);
        let deadline = NSDate::dateWithTimeIntervalSinceNow(PATIENCE);
        let mode = ns_string!("kCFRunLoopDefaultMode");
        let next = || {
            app.nextEventMatchingMask_untilDate_inMode_dequeue(
                NSEventMask::Any,
                Some(&deadline),
                mode,
                true,
            )
            .ok_or("the posted events never arrived")
        };
        let mut event = next()?;
        while event.r#type() != NSEventType::ApplicationDefined {
            app.sendEvent(&event);
            event = next()?;
        }
        Ok(())
    }

    const MAY_BEGIN: (i64, i64) = (128, 0);
    const BEGAN: (i64, i64) = (1, 0);
    const CHANGED: (i64, i64) = (2, 0);
    const ENDED: (i64, i64) = (4, 0);
    const CANCELLED: (i64, i64) = (8, 0);
    const COASTING: [(i64, i64); 3] = [(0, 1), (0, 2), (0, 3)];

    fn the_monitor_reports_scroll_and_momentum_phases(
        main_thread: MainThreadMarker
    ) -> Result<(), String> {
        let (heard, _monitor) = listening(ScrollVerdict::Pass)?;
        let [begins, coasts, stops] = COASTING;
        let phases = [
            MAY_BEGIN, BEGAN, CHANGED, ENDED, begins, coasts, stops, CANCELLED,
        ];
        delivered(main_thread, &swipe(&phases)?)?;
        let seen: Vec<ScrollPhase> = heard.borrow().iter().map(|sample| sample.phase).collect();
        let want = [
            ScrollPhase::MayBegin,
            ScrollPhase::Began,
            ScrollPhase::Changed,
            ScrollPhase::Ended,
            ScrollPhase::Momentum,
            ScrollPhase::Momentum,
            ScrollPhase::Momentum,
            ScrollPhase::Cancelled,
        ];
        let moved = heard
            .borrow()
            .iter()
            .all(|sample| sample.dy < 0.0 && sample.dx.abs() < f64::EPSILON && !sample.ctrl);
        match (seen == want, moved) {
            (true, true) => Ok(()),
            _ => Err(format!("the monitor heard {:?}", heard.borrow())),
        }
    }

    fn heard_by_two(
        main_thread: MainThreadMarker,
        verdict: ScrollVerdict,
    ) -> Result<usize, String> {
        let (one, _first) = listening(verdict)?;
        let (other, _second) = listening(verdict)?;
        delivered(main_thread, &swipe(&[BEGAN, CHANGED, ENDED])?)?;
        let count = one.borrow().len() + other.borrow().len();
        Ok(count)
    }

    fn a_swallowed_scroll_goes_no_further(main_thread: MainThreadMarker) -> Result<(), String> {
        let passed = heard_by_two(main_thread, ScrollVerdict::Pass)?;
        let swallowed = heard_by_two(main_thread, ScrollVerdict::Swallow)?;
        match (passed, swallowed) {
            (6, 3) => Ok(()),
            other => Err(format!("two monitors heard (passed, swallowed) {other:?}")),
        }
    }

    fn a_mouse_wheel_is_not_reported(main_thread: MainThreadMarker) -> Result<(), String> {
        let (heard, _monitor) = listening(ScrollVerdict::Swallow)?;
        let (further, _witness) = listening(ScrollVerdict::Pass)?;
        let wheel = scroll((0, 0), (CGScrollEventUnit::Line, -1))?;
        delivered(main_thread, &[wheel])?;
        match (heard.borrow().len(), further.borrow().len()) {
            (0, 0) => Ok(()),
            other => Err(format!("a wheel was heard (first, further) {other:?}")),
        }
    }

    fn a_dropped_monitor_hears_nothing(main_thread: MainThreadMarker) -> Result<(), String> {
        let (heard, monitor) = listening(ScrollVerdict::Swallow)?;
        drop(monitor);
        let (further, _witness) = listening(ScrollVerdict::Pass)?;
        delivered(main_thread, &swipe(&[BEGAN, ENDED])?)?;
        match (heard.borrow().len(), further.borrow().len()) {
            (0, 2) => Ok(()),
            other => Err(format!("after the drop (dropped, further) heard {other:?}")),
        }
    }

    fn row(label: &str) -> MenuRow {
        MenuRow::Item {
            label: label.into(),
            enabled: true,
            checked: false,
        }
    }

    fn a_context_menu_draws_its_rows_and_names_the_one_picked(
        main_thread: MainThreadMarker
    ) -> Result<(), String> {
        let nested = MenuRow::Submenu {
            label: "Move to".into(),
            enabled: true,
            rows: vec![row("main")],
        };
        let rows = [
            MenuRow::Item {
                label: "Cut & Paste".into(),
                enabled: false,
                checked: false,
            },
            MenuRow::Separator,
            MenuRow::Item {
                label: "Wrap".into(),
                enabled: true,
                checked: true,
            },
            nested,
        ];
        let menu = ContextMenu::new(&rows, main_thread);
        let want = [
            ("Cut & Paste".to_owned(), false, 0),
            (String::new(), false, 0),
            ("Wrap".to_owned(), true, 1),
            ("Move to".to_owned(), true, 0),
        ];
        if drawn(&menu) != want || menu.picked().is_some() {
            return Err(format!("the menu was drawn as {:?}", drawn(&menu)));
        }
        picks_in_the_submenu(&menu)
    }

    fn a_context_menu_and_its_submenus_wear_the_tone_given(
        main_thread: MainThreadMarker
    ) -> Result<(), String> {
        let nested = MenuRow::Submenu {
            label: "Move to".into(),
            enabled: true,
            rows: vec![row("main")],
        };
        let menu = ContextMenu::new(&[nested], main_thread);
        let under = menu.menu().itemAtIndex(0).and_then(|item| item.submenu());
        let under = under.ok_or("no submenu")?;
        wears(&menu, &under, (Frost::Dark, "DarkAqua"))?;
        wears(&menu, &under, (Frost::Light, "Aqua"))
    }

    fn wears(
        menu: &ContextMenu,
        under: &NSMenu,
        (tone, name): (Frost, &str),
    ) -> Result<(), String> {
        menu.wear(tone);
        let want = format!("NSAppearanceName{name}");
        let found = [menu.menu(), under].map(worn);
        if found == [Some(want.clone()), Some(want)] {
            return Ok(());
        }
        Err(format!("{tone:?} left the menus in {found:?}"))
    }

    fn worn(menu: &NSMenu) -> Option<String> {
        menu.appearance().map(|worn| worn.name().to_string())
    }

    fn drawn(menu: &ContextMenu) -> Vec<(String, bool, isize)> {
        menu.menu()
            .itemArray()
            .to_vec()
            .iter()
            .map(|item| (item.title().to_string(), item.isEnabled(), item.state()))
            .collect()
    }

    fn picks_in_the_submenu(menu: &ContextMenu) -> Result<(), String> {
        let under = menu
            .menu()
            .itemAtIndex(3)
            .and_then(|item| item.submenu())
            .ok_or("no submenu")?;
        under.performActionForItemAtIndex(0);
        match menu.picked() {
            Some(path) if path == [3, 0] => Ok(()),
            other => Err(format!("picked {other:?}")),
        }
    }

    const HOLE: [f64; 4] = [60.0, 0.0, 69.0, 20.0];

    type Clipped = (Retained<NSWindow>, Retained<NSView>, PageClip);

    fn clipped(main_thread: MainThreadMarker) -> Result<Clipped, String> {
        let frame = NSRect::new(NSPoint::new(0.0, 0.0), NSSize::new(300.0, 200.0));
        let content = NSView::initWithFrame(main_thread.alloc(), frame);
        let controller = NSViewController::new(main_thread);
        controller.setView(&content);
        let window = NSWindow::windowWithContentViewController(&controller);
        let parent = AppkitParent::find(Retained::as_ptr(&content).addr(), main_thread)
            .ok_or("the content view was not found")?;
        let clip = PageClip::within(&parent).map_err(|error| error.to_string())?;
        clip.set_frame([0.0, 0.0, 200.0, 100.0]);
        clip.set_shape(ClipShape {
            corners: [9.0, 0.0, 0.0, 9.0],
            hole: Some(HOLE),
        });
        Ok((window, content, clip))
    }

    fn view_of_clip(content: &NSView) -> Result<Retained<NSView>, String> {
        content
            .subviews()
            .to_vec()
            .pop()
            .ok_or("no clip view".into())
    }

    fn is(
        found: Option<Retained<NSView>>,
        want: &NSView,
    ) -> bool {
        let want = std::ptr::from_ref(want);
        found.is_some_and(|found| std::ptr::eq(Retained::as_ptr(&found), want))
    }

    fn a_page_clip_takes_the_pointer_only_where_its_page_shows(
        main_thread: MainThreadMarker
    ) -> Result<(), String> {
        let (_window, content, _clip) = clipped(main_thread)?;
        let view = view_of_clip(&content)?;
        let page = NSView::initWithFrame(
            main_thread.alloc(),
            NSRect::new(NSPoint::new(0.0, 0.0), NSSize::new(200.0, 50.0)),
        );
        view.addSubview(&page);
        let hit = |x: f64, y: f64| content.hitTest(NSPoint::new(x, 200.0 - y));
        if !is(hit(20.0, 30.0), &page) {
            return Err("the page does not take the pointer".into());
        }
        if !is(hit(90.0, 5.0), &content) {
            return Err("the hole does not pass the pointer through".into());
        }
        if !is(hit(20.0, 80.0), &content) {
            return Err("the bare clip takes the pointer".into());
        }
        Ok(())
    }

    fn a_clip_clips_its_page(main_thread: MainThreadMarker) -> Result<(), String> {
        let (_window, content, _clip) = clipped(main_thread)?;
        if view_of_clip(&content)?.clipsToBounds() {
            return Ok(());
        }
        Err("a page larger than its clip would draw outside it".into())
    }

    fn a_page_clip_fades_to_the_opacity_it_is_given(
        main_thread: MainThreadMarker
    ) -> Result<(), String> {
        let (_window, content, clip) = clipped(main_thread)?;
        clip.set_opacity(0.25);
        let alpha = view_of_clip(&content)?.alphaValue();
        if (alpha - 0.25).abs() < 1e-6 {
            return Ok(());
        }
        Err(format!("the clip shows at {alpha}"))
    }

    fn a_page_clip_wears_a_mask_that_counts_from_its_top(
        main_thread: MainThreadMarker
    ) -> Result<(), String> {
        let (_window, content, _clip) = clipped(main_thread)?;
        let view = view_of_clip(&content)?;
        let masked = view
            .layer()
            .is_some_and(|layer| layer.mask().is_some() && layer.contentsAreFlipped());
        match (masked, view.isFlipped()) {
            (true, true) => Ok(()),
            _ => Err("the clip is not masked from its top".into()),
        }
    }

    fn frosting_puts_one_blur_view_under_the_window_s_content(
        main_thread: MainThreadMarker
    ) -> Result<(), String> {
        let content = NSView::new(main_thread);
        let drawn = NSView::new(main_thread);
        content.addSubview(&drawn);
        let controller = NSViewController::new(main_thread);
        controller.setView(&content);
        let _window = NSWindow::windowWithContentViewController(&controller);
        let address = Retained::as_ptr(&drawn).addr();
        for frost in [Frost::Dark, Frost::Light] {
            platform::frost_window(address, frost).map_err(|error| error.to_string())?;
        }
        let under = content.subviews().to_vec();
        match under.as_slice() {
            [_, above] if Retained::as_ptr(above).addr() == address => Ok(()),
            other => Err(format!(
                "expected one blur view below the drawn view, got {other:?}"
            )),
        }
    }

    fn finds_a_nested_view_of_an_open_window_and_presents_it(
        main_thread: MainThreadMarker
    ) -> Result<(), String> {
        let _app = NSApplication::sharedApplication(main_thread);
        let content = NSView::new(main_thread);
        let nested = NSView::new(main_thread);
        content.addSubview(&nested);
        let controller = NSViewController::new(main_thread);
        controller.setView(&content);
        let _window = NSWindow::windowWithContentViewController(&controller);
        let address = Retained::as_ptr(&nested).addr();

        let parent = AppkitParent::find(address, main_thread)
            .ok_or("the nested view of an open window was not found")?;
        let handle = parent
            .window_handle()
            .map_err(|error| format!("the parent has no window handle: {error}"))?
            .as_raw();
        match handle {
            RawWindowHandle::AppKit(appkit) if appkit.ns_view.as_ptr().addr() == address => Ok(()),
            other => Err(format!(
                "expected the nested view as an AppKit handle, got {other:?}"
            )),
        }
    }

    fn a_view_no_open_window_shows_is_not_found(
        main_thread: MainThreadMarker
    ) -> Result<(), String> {
        let loose = NSView::new(main_thread);
        let address = Retained::as_ptr(&loose).addr();
        match AppkitParent::find(address, main_thread) {
            None => Ok(()),
            Some(parent) => Err(format!("a view outside every window was found: {parent:?}")),
        }
    }
}
