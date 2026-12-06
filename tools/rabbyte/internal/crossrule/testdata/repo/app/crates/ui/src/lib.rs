#[path = "../../../../api/mod.rs"]
mod foreign;

#[path = "inner.rs"]
mod inner;

fn hosts() -> &'static str {
    let path = "/etc/hosts";
    path
}
