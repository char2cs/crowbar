use std::ptr::NonNull;

use objc2::MainThreadMarker;
use objc2::rc::Retained;
use objc2_app_kit::{
    NSBackingStoreType, NSEvent, NSEventModifierFlags, NSEventType, NSPanel, NSView,
    NSViewController, NSWindow, NSWindowButton, NSWindowCollectionBehavior, NSWindowStyleMask,
};
use objc2_foundation::{NSPoint, NSRect, NSSize};
use platform::{Card, FloatPlacer};
use raw_window_handle::{AppKitWindowHandle, RawWindowHandle};

use crate::appkit::delivered;

const CARD: Card = Card {
    x: 40,
    y: 20,
    width: 100,
    height: 60,
    radius: 0,
};

pub(crate) fn a_float_panel_rides_its_owner_and_takes_the_pointer_only_on_its_cards(
    main_thread: MainThreadMarker
) -> Result<(), String> {
    let (owner, under) = owner(main_thread);
    let (panel, drawn) = float(main_thread)?;
    let placer = FloatPlacer::connect().map_err(|error| error.to_string())?;
    let (float_handle, owner_handle) = (handle(&drawn), handle(&under));
    placer
        .cover(float_handle, owner_handle)
        .map_err(|error| error.to_string())?;
    rides(
        &panel,
        (&owner, &under),
        NSWindowCollectionBehavior::Default,
    )?;
    let shape = |seen: &[Card], hit: &[Card]| {
        placer
            .shape(float_handle, seen, hit)
            .map_err(|error| error.to_string())
    };
    shape(&[CARD], &[])?;
    passes(&panel, "a card only seen")?;
    shape(&[CARD], &[CARD])?;
    moved(main_thread, on(&panel, (60.0, 40.0)))?;
    takes(&panel, "the pointer over a card it takes")?;
    moved(main_thread, on(&panel, (10.0, 10.0)))?;
    passes(&panel, "the pointer beside the card")?;
    moved(main_thread, on(&panel, (60.0, 40.0)))?;
    shape(&[], &[])?;
    passes(&panel, "the card gone from under the pointer")?;
    placer
        .wake(float_handle)
        .map_err(|error| error.to_string())?;
    drawn
        .layer()
        .is_some_and(|layer| layer.needsDisplay())
        .then_some(())
        .ok_or_else(|| "a woken float is not redrawn".into())
}

fn rides(
    panel: &NSPanel,
    (owner, under): (&NSWindow, &NSView),
    joins: NSWindowCollectionBehavior,
) -> Result<(), String> {
    let parent = panel.parentWindow();
    let child = parent
        .is_some_and(|parent| std::ptr::eq(Retained::as_ptr(&parent), std::ptr::from_ref(owner)));
    let frame = owner.convertRectToScreen(under.convertRect_toView(under.bounds(), None));
    let behavior = panel.collectionBehavior();
    let found = (
        child,
        panel.frame() == frame,
        panel.level() == owner.level(),
        panel.styleMask(),
        (panel.hasShadow(), panel.hidesOnDeactivate()),
        panel.becomesKeyOnlyIfNeeded(),
        (
            behavior.contains(NSWindowCollectionBehavior::FullScreenAuxiliary),
            behavior & NSWindowCollectionBehavior::CanJoinAllSpaces,
        ),
    );
    let want = (
        true,
        true,
        true,
        NSWindowStyleMask::Borderless | NSWindowStyleMask::NonactivatingPanel,
        (false, false),
        true,
        (true, joins),
    );
    if found == want {
        return Ok(());
    }
    Err(format!("the float rides its owner as {found:?}"))
}

fn passes(
    panel: &NSPanel,
    what: &str,
) -> Result<(), String> {
    if panel.ignoresMouseEvents() {
        return Ok(());
    }
    Err(format!("{what}: the float takes the pointer"))
}

fn takes(
    panel: &NSPanel,
    what: &str,
) -> Result<(), String> {
    if panel.ignoresMouseEvents() {
        return Err(format!("{what}: the pointer passes through the float"));
    }
    Ok(())
}

fn on(
    panel: &NSPanel,
    (x, y): (f64, f64),
) -> NSPoint {
    let scale = panel.backingScaleFactor();
    let frame = panel.frame();
    NSPoint::new(
        frame.origin.x + x / scale,
        frame.origin.y + frame.size.height - y / scale,
    )
}

fn moved(
    main_thread: MainThreadMarker,
    to: NSPoint,
) -> Result<(), String> {
    let event = NSEvent::mouseEventWithType_location_modifierFlags_timestamp_windowNumber_context_eventNumber_clickCount_pressure(
        NSEventType::MouseMoved,
        to,
        NSEventModifierFlags::empty(),
        0.0,
        0,
        None,
        0,
        0,
        0.0,
    )
    .ok_or("no mouse event")?;
    delivered(main_thread, &[event])
}

fn owner(main_thread: MainThreadMarker) -> (Retained<NSWindow>, Retained<NSView>) {
    let frame = NSRect::new(NSPoint::new(0.0, 0.0), NSSize::new(300.0, 200.0));
    let content = NSView::initWithFrame(main_thread.alloc(), frame);
    let under = NSView::initWithFrame(main_thread.alloc(), frame);
    content.addSubview(&under);
    let controller = NSViewController::new(main_thread);
    controller.setView(&content);
    (
        NSWindow::windowWithContentViewController(&controller),
        under,
    )
}

type Float = (Retained<NSPanel>, Retained<NSView>);

fn float(main_thread: MainThreadMarker) -> Result<Float, String> {
    let frame = NSRect::new(NSPoint::new(0.0, 0.0), NSSize::new(10.0, 10.0));
    let style = NSWindowStyleMask::Titled | NSWindowStyleMask::NonactivatingPanel;
    let panel = NSPanel::initWithContentRect_styleMask_backing_defer(
        main_thread.alloc(),
        frame,
        style,
        NSBackingStoreType::Buffered,
        false,
    );
    panel.setHidesOnDeactivate(true);
    let drawn = NSView::initWithFrame(main_thread.alloc(), frame);
    drawn.setWantsLayer(true);
    panel
        .contentView()
        .ok_or("the panel has no content view")?
        .addSubview(&drawn);
    Ok((panel, drawn))
}

fn handle(view: &NSView) -> RawWindowHandle {
    RawWindowHandle::AppKit(AppKitWindowHandle::new(NonNull::from(view).cast()))
}

pub(crate) fn a_pip_window_shows_on_every_space_after_the_app_is_left_and_so_do_its_floats(
    main_thread: MainThreadMarker
) -> Result<(), String> {
    let (pip, content) = pip_panel(main_thread)?;
    let created = pip.styleMask();
    platform::picture_in_picture(handle(&content), (0, 0)).map_err(|error| error.to_string())?;
    let behavior = pip.collectionBehavior();
    let shown = |button| {
        pip.standardWindowButton(button)
            .map(|button| !button.isHidden())
    };
    let found = (
        behavior.contains(
            NSWindowCollectionBehavior::CanJoinAllSpaces
                | NSWindowCollectionBehavior::FullScreenAuxiliary,
        ),
        pip.hidesOnDeactivate(),
        pip.styleMask(),
        [
            NSWindowButton::MiniaturizeButton,
            NSWindowButton::ZoomButton,
            NSWindowButton::CloseButton,
        ]
        .map(shown),
    );
    let want = (
        true,
        false,
        created | NSWindowStyleMask::NonactivatingPanel,
        [Some(false), Some(false), Some(true)],
    );
    if found != want {
        return Err(format!("the pip window is {found:?}"));
    }
    its_float_joins_every_space(main_thread, (&pip, &content))
}

fn its_float_joins_every_space(
    main_thread: MainThreadMarker,
    (pip, content): (&NSWindow, &NSView),
) -> Result<(), String> {
    let (panel, drawn) = float(main_thread)?;
    let placer = FloatPlacer::connect().map_err(|error| error.to_string())?;
    placer
        .cover(handle(&drawn), handle(content))
        .map_err(|error| error.to_string())?;
    rides(
        &panel,
        (pip, content),
        NSWindowCollectionBehavior::CanJoinAllSpaces,
    )
}

fn pip_panel(main_thread: MainThreadMarker) -> Result<Float, String> {
    let frame = NSRect::new(NSPoint::new(0.0, 0.0), NSSize::new(300.0, 200.0));
    let style = NSWindowStyleMask::Titled
        | NSWindowStyleMask::Closable
        | NSWindowStyleMask::Miniaturizable
        | NSWindowStyleMask::Resizable;
    let panel = NSPanel::initWithContentRect_styleMask_backing_defer(
        main_thread.alloc(),
        frame,
        style,
        NSBackingStoreType::Buffered,
        false,
    );
    let content = panel.contentView().ok_or("the panel has no content view")?;
    Ok((panel, content))
}
