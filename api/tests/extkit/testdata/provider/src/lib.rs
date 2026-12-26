wit_bindgen::generate!({
    path: "../../../../wit/crowbar-extension@1",
    world: "extension",
    generate_all,
});

use crowbar::extension::events;
use crowbar::extension::types::{ActionResult, Context, Error, ToolOutcome};
use exports::crowbar::extension::guest::{Guest, SlotItem};

const CHANGE_ACTION: &str = "forge.change-pr";
const PR_CHANGED_EVENT: &str = "forge.pr-changed";
const PULL_REQUEST_FOR: &str = "pull-request-for";
const PROTECTED_BRANCHES: &str = "protected-branches";
const PULL_REQUEST: &str = r#"{"number":7,"title":"Add forge sample","url":"https://forge.test/pull/7","status":"open","head":"feature","base":"main"}"#;
const BRANCHES: &str = r#"["main","release"]"#;
const NO_PAYLOAD: &str = "null";

struct Component;

fn serve_function(function: &str) -> Result<String, Error> {
    match function {
        PULL_REQUEST_FOR => Ok(format!("{{\"some\":{PULL_REQUEST}}}")),
        PROTECTED_BRANCHES => Ok(BRANCHES.to_string()),
        unknown => Err(Error::NotFound(unknown.to_string())),
    }
}

fn change_pr(repo: &str) -> Result<String, Error> {
    let payload = format!("{{\"repo\":{repo},\"pr\":{PULL_REQUEST}}}");
    events::emit(PR_CHANGED_EVENT, &payload)?;
    Ok(payload)
}

impl Guest for Component {
    fn activate(_ctx: Context) -> Result<(), String> {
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

    fn action(id: String, _ctx: Context, values: String) -> Result<ActionResult, Error> {
        let value = match id.as_str() {
            CHANGE_ACTION => change_pr(&values)?,
            _ => NO_PAYLOAD.to_string(),
        };
        Ok(ActionResult { value, then: None })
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
        serve_function(&function)
    }
}

export!(Component);
