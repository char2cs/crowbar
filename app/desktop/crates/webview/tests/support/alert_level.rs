use objc2::MainThreadMarker;
use objc2::rc::Retained;
use objc2_app_kit::{
    NSBackingStoreType, NSFloatingWindowLevel, NSNormalWindowLevel, NSPanel, NSWindow,
    NSWindowLevel, NSWindowStyleMask,
};
use objc2_foundation::{NSPoint, NSRect, NSSize};
use webview::{AlertButton, AlertRequest, AlertRole, Host, ParentWindow};

const SIDE: f64 = 300.0;

pub(crate) fn a_question_opens_above_a_floating_window(
    host: &Host,
    main_thread: MainThreadMarker,
) -> Result<(), String> {
    [NSNormalWindowLevel, NSFloatingWindowLevel]
        .into_iter()
        .try_for_each(|level| asks_above(host, main_thread, level))
}

fn question() -> AlertRequest {
    AlertRequest {
        title: None,
        message: "Delete it?".into(),
        buttons: vec![AlertButton {
            label: "Cancel".into(),
            role: AlertRole::Cancel,
        }],
    }
}

fn asks_above(
    host: &Host,
    main_thread: MainThreadMarker,
    level: NSWindowLevel,
) -> Result<(), String> {
    let window = unseen(main_thread, level);
    let content = window.contentView().ok_or("the window has no content")?;
    let parent = ParentWindow::AppKit(Retained::as_ptr(&content).addr());
    let mut asked: Vec<Retained<NSWindow>> = Vec::new();
    for _ in 0..2 {
        host.desktop()
            .ask(parent, question(), Box::new(drop))
            .map_err(|error| error.to_string())?;
        let below = asked.last().map_or_else(|| &**window, |sheet| &**sheet);
        let sheet = below.attachedSheet().ok_or("the question is not up")?;
        sheet.setAlphaValue(0.0);
        asked.push(sheet);
    }
    let levels: Vec<NSWindowLevel> = asked.iter().map(|sheet| sheet.level()).collect();
    dismiss(&asked);
    window.close();
    if levels.iter().all(|&found| found > NSFloatingWindowLevel) {
        return Ok(());
    }
    Err(format!("asked from level {level}, shown at {levels:?}"))
}

fn unseen(
    main_thread: MainThreadMarker,
    level: NSWindowLevel,
) -> Retained<NSPanel> {
    let window = NSPanel::initWithContentRect_styleMask_backing_defer(
        main_thread.alloc(),
        NSRect::new(NSPoint::new(0.0, 0.0), NSSize::new(SIDE, SIDE)),
        NSWindowStyleMask::Titled,
        NSBackingStoreType::Buffered,
        false,
    );
    window.setAlphaValue(0.0);
    window.setLevel(level);
    window.orderFront(None);
    window
}

fn dismiss(asked: &[Retained<NSWindow>]) {
    for sheet in asked.iter().rev() {
        if let Some(below) = sheet.sheetParent() {
            below.endSheet(sheet);
        }
    }
}
