use crate::check::{Outcome, check};
use crate::crowbar::extension::interop::{self, Entry};

pub fn run() -> Outcome {
    check(
        "interop.call",
        interop::call("iface", "fn", "{}"),
        Ok("{\"r\":1}".to_string()),
    )?;
    check("interop.available", interop::available("iface"), true)?;
    check("interop.unavailable", interop::available("none"), false)?;
    let catalogue = vec![
        Entry {
            iface: "iface".into(),
            functions: vec!["a".into(), "b".into()],
            events: vec!["e".into()],
            provider: "p".into(),
            available: true,
        },
        Entry {
            iface: "other".into(),
            functions: Vec::new(),
            events: Vec::new(),
            provider: String::new(),
            available: false,
        },
    ];
    check("interop.catalogue", interop::catalogue(), catalogue)
}
