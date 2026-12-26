wit_bindgen::generate!({
    path: "../../../../../../../wit/crowbar-extension@1",
    world: "extension",
    generate_all,
});

use crowbar::extension::types::{ActionResult, Context, Error, Target, ToolOutcome, ToolResult};
use crowbar::extension::{
    calls, constraints, decorations, events, folders, fs, interop, log, migration, net, operations,
    process, secret, settings, spaces, storage, threads,
};
use exports::crowbar::extension::guest::{Guest, SlotItem};

const MODE_PARAM: &str = "mode";
const MODE_STACK_OVERFLOW: &str = "stack-overflow";
const GROW_CHUNK: usize = 1 << 20;
const FRAME_WORDS: usize = 64;
const PANIC_TRIGGER_KEY: &str = "panic-trigger";
const PROBE_PATH: &str = "/probe";
const BLOCKING_TEMPLATE: &str = "block";
const TOUCH_KEY: &str = "touch";
const EMPTY_JSON: &str = "null";

struct Component;

fn spin() -> ! {
    let mut counter: u64 = 0;
    loop {
        counter = std::hint::black_box(counter.wrapping_add(1));
    }
}

fn grow() -> ! {
    loop {
        let chunk = vec![1u8; GROW_CHUNK].into_boxed_slice();
        std::hint::black_box(Box::leak(chunk));
    }
}

fn descend(depth: u64) -> u64 {
    if std::hint::black_box(depth) == u64::MAX {
        return 0;
    }
    let frame = [depth; FRAME_WORDS];
    std::hint::black_box(&frame);
    descend(depth + 1) + frame[0]
}

fn block_on_child() -> Result<String, Error> {
    let command = process::Command {
        template: BLOCKING_TEMPLATE.to_string(),
        args: Vec::new(),
        cwd: String::new(),
        env: Vec::new(),
        stdin: None,
        timeout_ms: None,
    };
    let child = process::run(&command)?;
    while child.read()?.is_some() {}
    Ok(EMPTY_JSON.to_string())
}

fn trigger_import_panic() -> Result<String, Error> {
    storage::get(PANIC_TRIGGER_KEY)?;
    Ok(EMPTY_JSON.to_string())
}

fn probe_permission() -> Result<String, Error> {
    fs::read(PROBE_PATH, 0, 1)?;
    Ok(EMPTY_JSON.to_string())
}

fn allocate(ctx: &Context, hint: &str) -> Result<String, Error> {
    folders::allocate_path(&ctx.space_id, hint)
}

fn touch_world(ctx: &Context) -> Result<String, Error> {
    let target = Target::Space(ctx.space_id.clone());
    spaces::list();
    folders::list(&ctx.space_id)?;
    decorations::get(&target, "touch");
    constraints::clear(&target)?;
    threads::list(TOUCH_KEY)?;
    storage::list(TOUCH_KEY)?;
    settings::get(TOUCH_KEY);
    events::emit(TOUCH_KEY, EMPTY_JSON)?;
    calls::list(TOUCH_KEY);
    operations::start(TOUCH_KEY, TOUCH_KEY, None, None)?;
    secret::get(TOUCH_KEY)?;
    interop::available(TOUCH_KEY);
    log::write(log::Level::Info, TOUCH_KEY);
    migration::handoff()?;
    net::fetch(&net::Request {
        method: "GET".to_string(),
        url: TOUCH_KEY.to_string(),
        headers: Vec::new(),
        body: None,
        timeout_ms: None,
    })?;
    Ok(EMPTY_JSON.to_string())
}

fn stack_overflow_requested(ctx: &Context) -> bool {
    ctx.params
        .iter()
        .any(|(key, value)| key == MODE_PARAM && value == MODE_STACK_OVERFLOW)
}

impl Guest for Component {
    fn activate(ctx: Context) -> Result<(), String> {
        if stack_overflow_requested(&ctx) {
            descend(0);
        }
        Ok(())
    }

    fn deactivate() {}

    fn migrate(_from_version: u32) -> Result<(), String> {
        Ok(())
    }

    fn on_event(_id: String, _name: String, _payload: String, _ctx: Context) -> Result<(), Error> {
        Ok(())
    }

    fn slot(_surface: String, ctxs: Vec<Context>) -> Vec<Vec<SlotItem>> {
        ctxs.iter().map(|_| Vec::new()).collect()
    }

    fn action(id: String, ctx: Context, values: String) -> Result<ActionResult, Error> {
        let value = match id.as_str() {
            "spin" => spin(),
            "grow" => grow(),
            "overflow" => descend(0).to_string(),
            "block-read" => block_on_child()?,
            "panic-import" => trigger_import_panic()?,
            "denied" => probe_permission()?,
            "touch-world" => touch_world(&ctx)?,
            "allocate" => allocate(&ctx, &values)?,
            _ => id,
        };
        Ok(ActionResult { value, then: None })
    }

    fn mcp_call(name: String, _args: String, _ctx: Context) -> Result<ToolOutcome, Error> {
        Ok(ToolOutcome::Done(ToolResult {
            text: name,
            images: Vec::new(),
            is_error: false,
        }))
    }

    fn serve(
        _iface: String,
        _function: String,
        _args: String,
        _ctx: Context,
    ) -> Result<String, Error> {
        Ok(EMPTY_JSON.to_string())
    }
}

export!(Component);
