use browser::{agent_script, eval_script};
use serde_json::{Value, json};

const TAKE_ALL: &str = "window.focus(); first.focus(); first.select(); choose(); print(); return 1";

type Work = (&'static str, &'static str, Value);

fn work() -> [Work; 16] {
    [
        ("reads the page", "snapshot", json!({})),
        ("clicks a field", "click", json!({"ref": "e1"})),
        (
            "types in a field",
            "type",
            json!({"ref": "e2", "text": "a"}),
        ),
        ("presses Tab", "press_key", json!({"key": "Tab"})),
        ("presses Enter", "press_key", json!({"key": "Enter"})),
        ("follows a link", "click", json!({"ref": "e3"})),
        ("presses a button", "click", json!({"ref": "e4"})),
        ("clicks a file field", "click", json!({"ref": "e5"})),
        ("clicks a list", "click", json!({"ref": "e6"})),
        ("clicks a field with a list", "click", json!({"ref": "e7"})),
        ("asks for a file unseen", "click", json!({"ref": "e8"})),
        ("asks for a file later", "click", json!({"ref": "e9"})),
        (
            "waits for that",
            "wait",
            json!({"condition": "text", "value": "late"}),
        ),
        ("prints", "click", json!({"ref": "e10"})),
        ("scrolls", "scroll", json!({"direction": "bottom"})),
        ("waits", "wait", json!({"condition": "load"})),
    ]
}

pub(crate) fn scripts() -> Vec<(&'static str, String)> {
    let worked = work().map(|(name, op, args)| (name, agent_script(name, op, &args)));
    let forced = ("asks for the keyboard", eval_script("forced", TAKE_ALL));
    worked.into_iter().chain([forced]).collect()
}

pub(crate) fn refused(answer: &str) -> bool {
    answer.contains("\"error\"")
}
