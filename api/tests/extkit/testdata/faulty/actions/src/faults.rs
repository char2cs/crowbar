use crate::crowbar::extension::types::{Context, Decoration, Error, Notice, Target, Tone};
use crate::crowbar::extension::{decorations, events};
use std::hint::black_box;

const ACTION_TRAP: &str = "faulty.trap";
const ACTION_LOOP: &str = "faulty.loop";
const ACTION_MEMORY: &str = "faulty.memory";
const ACTION_FLOOD: &str = "faulty.flood";
const ACTION_GARBAGE_JSON: &str = "faulty.garbage-json";
const ACTION_GARBAGE_OVERSIZE: &str = "faulty.garbage-oversize";
const ACTION_GARBAGE_IDS: &str = "faulty.garbage-ids";
const SURFACE_NOTICES: &str = "thread.notices";
const EVENT_FLOOD: &str = "faulty.flood";
const EVENT_GARBAGE: &str = "faulty.garbage";
const INVALID_JSON: &str = "{not json";
const FLOOD_EMITS: u32 = 1_000;
const MEBIBYTE: usize = 1 << 20;
const OVERSIZE_TEXT: usize = 4 * MEBIBYTE;
const BAD_THREAD_ID: &str = "../../not a thread id\u{0}";
const NO_PAYLOAD: &str = "null";
const NOTICE_TEXT: &str = "garbage";

pub fn run(id: &str, ctx: &Context) -> Result<(), Error> {
    match id {
        ACTION_TRAP => trap(),
        ACTION_LOOP => spin(),
        ACTION_MEMORY => grow(),
        ACTION_FLOOD => flood(),
        ACTION_GARBAGE_JSON => events::emit(EVENT_GARBAGE, INVALID_JSON),
        ACTION_GARBAGE_OVERSIZE => oversize(ctx),
        ACTION_GARBAGE_IDS => bad_ids(),
        unknown => Err(Error::NotFound(unknown.to_string())),
    }
}

fn trap() -> ! {
    std::process::abort()
}

fn spin() -> ! {
    let mut counter: u64 = 0;
    loop {
        counter = black_box(counter.wrapping_add(1));
    }
}

fn grow() -> ! {
    let mut held: Vec<Vec<u8>> = Vec::new();
    loop {
        held.push(black_box(vec![1u8; MEBIBYTE]));
    }
}

fn flood() -> Result<(), Error> {
    for _ in 0..FLOOD_EMITS {
        events::emit(EVENT_FLOOD, NO_PAYLOAD)?;
    }
    Ok(())
}

fn notice(text: String) -> Vec<Decoration> {
    vec![Decoration::Notice(Notice {
        text,
        tone: Tone::Neutral,
        action: None,
        turn_id: None,
        params: Vec::new(),
    })]
}

fn oversize(ctx: &Context) -> Result<(), Error> {
    let thread = ctx.thread_id.clone().unwrap_or_default();
    decorations::set(
        &Target::Thread(thread),
        SURFACE_NOTICES,
        &notice("x".repeat(OVERSIZE_TEXT)),
    )
}

fn bad_ids() -> Result<(), Error> {
    decorations::set(
        &Target::Thread(BAD_THREAD_ID.to_string()),
        SURFACE_NOTICES,
        &notice(NOTICE_TEXT.to_string()),
    )
}
