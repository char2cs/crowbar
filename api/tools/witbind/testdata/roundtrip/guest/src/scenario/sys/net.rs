use crate::check::{Outcome, check};
use crate::crowbar::extension::net::{self, Request, Response};

pub fn run() -> Outcome {
    let full = Request {
        method: "POST".into(),
        url: "https://example.test/x".into(),
        headers: vec![("h".into(), "v".into())],
        body: Some(vec![1]),
        timeout_ms: Some(5),
    };
    let created = Response {
        status: 201,
        headers: vec![("h".into(), "v".into())],
        body: vec![2, 3],
    };
    check("net.fetch-full", net::fetch(&full), Ok(created))?;
    let bare = Request {
        method: "GET".into(),
        url: "https://example.test/y".into(),
        headers: Vec::new(),
        body: None,
        timeout_ms: None,
    };
    let empty = Response {
        status: u16::MAX,
        headers: Vec::new(),
        body: Vec::new(),
    };
    check("net.fetch-bare", net::fetch(&bare), Ok(empty))
}
