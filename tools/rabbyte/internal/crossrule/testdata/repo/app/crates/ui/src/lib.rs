#[path = "../../../../api/mod.rs"]
mod foreign;

#[path = "inner.rs"]
mod inner;

fn hosts() -> &'static str {
    let path = "/etc/hosts";
    path
}

const INNER: &str = include_str!("inner.txt");
const FOREIGN: &[u8] = include_bytes!("../../../../api/blob.bin");
include!("../../../../api/gen.rs");

fn reads() {
    let foreign = std::fs::read_to_string("../../../../api/data.json");
    let own = std::fs::read_to_string("../shared/data.json");
}
