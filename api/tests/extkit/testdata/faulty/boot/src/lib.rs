wit_bindgen::generate!({
    path: "../../../../../wit/crowbar-extension@1",
    world: "extension",
    generate_all,
});

use crowbar::extension::types::{ActionResult, Context, Error, ToolOutcome};
use exports::crowbar::extension::guest::{Guest, SlotItem};

struct Component;

fn descend(depth: u64) -> u64 {
    if depth == u64::MAX {
        return depth;
    }
    std::hint::black_box(descend(depth + 1)) + depth
}

impl Guest for Component {
    fn activate(_ctx: Context) -> Result<(), String> {
        Err(descend(0).to_string())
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

    fn action(id: String, _ctx: Context, _values: String) -> Result<ActionResult, Error> {
        Err(Error::NotFound(id))
    }

    fn mcp_call(name: String, _args: String, _ctx: Context) -> Result<ToolOutcome, Error> {
        Err(Error::NotFound(name))
    }

    fn serve(
        _iface: String,
        function: String,
        _args: String,
        _ctx: Context,
    ) -> Result<String, Error> {
        Err(Error::NotFound(function))
    }
}

export!(Component);
