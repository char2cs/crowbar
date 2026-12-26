use objc2::MainThreadMarker;
use std::sync::mpsc;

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

pub(crate) fn a_closed_window_cancels_its_questions(
    host: &Host,
    main_thread: MainThreadMarker,
) -> Result<(), String> {
    let window = unseen(main_thread, NSNormalWindowLevel);
    let content = window.contentView().ok_or("the window has no content")?;
    let parent = ParentWindow::AppKit(Retained::as_ptr(&content).addr());
    let (answered, answers) = mpsc::channel();
    for _ in 0..2 {
        let answered = answered.clone();
        let answer = Box::new(move |button| answered.send(button).unwrap_or_default());
        host.desktop()
            .ask(parent, question(), answer)
            .map_err(|error| error.to_string())?;
    }
    window.close();
    for question in ["first", "second"] {
        cancelled(question, &answers)?;
    }
    match answers.try_recv() {
        Err(mpsc::TryRecvError::Empty) => Ok(()),
        again => Err(format!("a question was answered again: {again:?}")),
    }
}

fn cancelled(
    question: &str,
    answers: &mpsc::Receiver<Option<usize>>,
) -> Result<(), String> {
    let button = crate::appkit::until(|| answers.try_recv().ok())
        .map_err(|error| format!("the {question} question of a closed window: {error}"))?;
    if button.is_some() {
        return Err(format!("the {question} question was answered {button:?}"));
    }
    Ok(())
}

fn question() -> AlertRequest {
    let cancel = AlertButton {
        label: "Cancel".into(),
        role: AlertRole::Cancel,
    };
    AlertRequest {
        title: None,
        message: "Delete it?".into(),
        buttons: vec![cancel],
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
        ended(sheet);
    }
}

fn ended(sheet: &NSWindow) {
    if let Some(below) = sheet.sheetParent() {
        below.endSheet(sheet);
    }
}
